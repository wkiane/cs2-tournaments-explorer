package middleware_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/database"
	"github.com/willa/claude_tempplate/backend/internal/middleware"
)

type rlEnv struct {
	prefix string
	rdb    *redis.Client
	now    time.Time
	app    *fiber.App
	called int
}

// newRL monta um app com o limiter, prefixo exclusivo no Redis real e relógio fixo.
func newRL(t *testing.T, perMin, perDay, global int, rdb *redis.Client) *rlEnv {
	t.Helper()
	if rdb == nil {
		addr := os.Getenv("REDIS_ADDR")
		require.NotEmpty(t, addr, "REDIS_ADDR vazio: rode via `make test`")
		rdb = database.ConnectRedis(addr)
		t.Cleanup(func() { rdb.Close() })
	}
	prefix := "test_rl_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	t.Cleanup(func() {
		c := database.ConnectRedis(os.Getenv("REDIS_ADDR"))
		defer c.Close()
		ctx := context.Background() // t.Context() já está cancelado dentro do Cleanup
		keys, _ := c.Keys(ctx, prefix+":*").Result()
		if len(keys) > 0 {
			c.Del(ctx, keys...)
		}
	})
	e := &rlEnv{prefix: prefix, rdb: rdb, now: time.Date(2026, 3, 10, 12, 0, 20, 0, time.UTC)}
	e.app = fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler,
		ProxyHeader: "X-Test-IP", TrustProxy: true, TrustProxyConfig: fiber.TrustProxyConfig{Loopback: true, Private: true, Proxies: []string{"0.0.0.0"}}}) // só para simular IPs
	e.app.Post("/x", middleware.RateLimit(middleware.RateLimitConfig{
		Redis: rdb, Prefix: prefix, PerMinute: perMin, PerDay: perDay, GlobalPerDay: global,
		Now: func() time.Time { return e.now },
	}), func(c fiber.Ctx) error { e.called++; return c.SendStatus(http.StatusOK) })
	return e
}

func (e *rlEnv) post(t *testing.T, ip string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req.Header.Set("X-Test-IP", ip)
	resp, err := e.app.Test(req)
	require.NoError(t, err)
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestRateLimit_BloqueiaAposLimitePorMinuto(t *testing.T) {
	e := newRL(t, 2, 100, 100, nil)
	for range 2 {
		resp, _ := e.post(t, "1.1.1.1")
		assert.Equal(t, 200, resp.StatusCode)
	}

	resp, body := e.post(t, "1.1.1.1")

	assert.Equal(t, 429, resp.StatusCode)
	assert.Equal(t, "40", resp.Header.Get("Retry-After")) // 12:00:20 -> 12:01:00
	assert.JSONEq(t, `{"error":{"code":"RATE_LIMITED","message":"limite de perguntas por minuto atingido"}}`, body)
	assert.Equal(t, 2, e.called)
}

func TestRateLimit_VirarOMinutoLibera(t *testing.T) {
	e := newRL(t, 1, 100, 100, nil)
	e.post(t, "1.1.1.1")
	resp, _ := e.post(t, "1.1.1.1")
	require.Equal(t, 429, resp.StatusCode)

	e.now = e.now.Add(40 * time.Second)
	resp, _ = e.post(t, "1.1.1.1")

	assert.Equal(t, 200, resp.StatusCode)
}

func TestRateLimit_LimitePorDiaRetryAfterAteFimDoDia(t *testing.T) {
	e := newRL(t, 100, 1, 100, nil)
	e.post(t, "1.1.1.1")

	resp, body := e.post(t, "1.1.1.1")

	assert.Equal(t, 429, resp.StatusCode)
	assert.Equal(t, strconv.Itoa(12*3600-20), resp.Header.Get("Retry-After")) // até 00:00 UTC
	assert.Contains(t, body, "por dia")
	assert.NotContains(t, body, "1.1.1.1")
}

func TestRateLimit_LimiteGlobalValeParaTodosOsIPs(t *testing.T) {
	e := newRL(t, 100, 100, 2, nil)
	e.post(t, "1.1.1.1")
	e.post(t, "2.2.2.2")

	resp, body := e.post(t, "3.3.3.3")

	assert.Equal(t, 429, resp.StatusCode)
	assert.Contains(t, body, "global")
	assert.Equal(t, 2, e.called)
}

func TestRateLimit_MaiorRetryAfterQuandoVariasEstouram(t *testing.T) {
	e := newRL(t, 1, 1, 100, nil)
	e.post(t, "1.1.1.1")

	resp, _ := e.post(t, "1.1.1.1")

	assert.Equal(t, strconv.Itoa(12*3600-20), resp.Header.Get("Retry-After"))
}

func TestRateLimit_IPsDiferentesSaoIsolados(t *testing.T) {
	e := newRL(t, 1, 100, 100, nil)
	e.post(t, "1.1.1.1")

	resp, _ := e.post(t, "2.2.2.2")

	assert.Equal(t, 200, resp.StatusCode)
}

func TestRateLimit_RetryAfterMinimoUm(t *testing.T) {
	e := newRL(t, 1, 100, 100, nil)
	e.now = time.Date(2026, 3, 10, 12, 0, 59, 900_000_000, time.UTC)
	e.post(t, "1.1.1.1")

	resp, _ := e.post(t, "1.1.1.1")

	assert.Equal(t, "1", resp.Header.Get("Retry-After"))
}

func TestRateLimit_RedisIndisponivelResponde503(t *testing.T) {
	bad := database.ConnectRedis("127.0.0.1:1")
	e := newRL(t, 10, 10, 10, bad)

	resp, body := e.post(t, "1.1.1.1")

	assert.Equal(t, 503, resp.StatusCode)
	assert.JSONEq(t, `{"error":{"code":"RATE_LIMIT_UNAVAILABLE","message":"limite de perguntas indisponível, tente mais tarde"}}`, body)
	assert.Equal(t, 0, e.called)
}

func TestRateLimitUnavailable_Responde503(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/x", middleware.RateLimitUnavailable())

	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/x", nil))

	require.NoError(t, err)
	assert.Equal(t, 503, resp.StatusCode)
}

func (e *rlEnv) counters(t *testing.T) map[string]string {
	t.Helper()
	ctx := context.Background()
	keys, err := e.rdb.Keys(ctx, e.prefix+":*").Result()
	require.NoError(t, err)
	out := map[string]string{}
	for _, k := range keys {
		out[k] = e.rdb.Get(ctx, k).Val()
	}
	return out
}

func TestRateLimit_BloqueadasNaoIncrementamContadores(t *testing.T) {
	e := newRL(t, 1, 100, 100, nil)
	e.post(t, "1.1.1.1")
	before := e.counters(t)
	require.Len(t, before, 3)

	for range 5 {
		resp, _ := e.post(t, "1.1.1.1")
		require.Equal(t, 429, resp.StatusCode)
	}

	assert.Equal(t, before, e.counters(t))
}

func TestRateLimit_IPEstouradoNaoConsomeOGlobal(t *testing.T) {
	e := newRL(t, 1, 100, 3, nil)
	e.post(t, "1.1.1.1")
	for range 10 {
		e.post(t, "1.1.1.1") // bloqueadas
	}

	for _, ip := range []string{"2.2.2.2", "3.3.3.3"} {
		resp, _ := e.post(t, ip)
		assert.Equal(t, 200, resp.StatusCode, ip)
	}
	resp, _ := e.post(t, "4.4.4.4")
	assert.Equal(t, 429, resp.StatusCode)
}

func TestRateLimit_MensagemNomeiaJanelaDoMaiorRetryAfter(t *testing.T) {
	e := newRL(t, 1, 1, 100, nil)
	e.post(t, "1.1.1.1")

	_, body := e.post(t, "1.1.1.1") // minuto e dia estouram; o dia dura mais

	assert.Contains(t, body, "por dia")
}

func TestRateLimit_IPv6AgrupadoPorSlash64(t *testing.T) {
	e := newRL(t, 1, 100, 100, nil)
	resp, _ := e.post(t, "2001:db8:1:2::1")
	require.Equal(t, 200, resp.StatusCode)

	resp, _ = e.post(t, "2001:db8:1:2:ffff::9")
	assert.Equal(t, 429, resp.StatusCode)

	resp, _ = e.post(t, "2001:db8:1:3::1")
	assert.Equal(t, 200, resp.StatusCode)
}

func TestRateLimit_RedisNilResponde503(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/x", middleware.RateLimit(middleware.RateLimitConfig{PerMinute: 1, PerDay: 1, GlobalPerDay: 1}))

	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/x", nil))

	require.NoError(t, err)
	assert.Equal(t, 503, resp.StatusCode)
}
