package routes_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/controllers"
	"github.com/willa/claude_tempplate/backend/internal/database"
	"github.com/willa/claude_tempplate/backend/internal/middleware"
	"github.com/willa/claude_tempplate/backend/internal/routes"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

const frontOrigin = "http://localhost:5173"

func newApp() *fiber.App {
	up := controllers.PingerFunc(func(context.Context) error { return nil })
	return routes.New(routes.Deps{DB: up, Redis: up, CORSOrigins: []string{frontOrigin}})
}

func do(t *testing.T, app *fiber.App, req *http.Request) (*http.Response, string) {
	t.Helper()
	resp, err := app.Test(req)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, string(body)
}

func TestRoutes_HealthSobPrefixoAPI(t *testing.T) {
	resp, body := do(t, newApp(), httptest.NewRequest(http.MethodGet, "/api/health", nil))

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.JSONEq(t, `{"status":"ok","checks":{"database":"ok","redis":"ok"}}`, body)
}

func TestRoutes_RotaInexistenteUsaFormatoDeErro(t *testing.T) {
	for _, path := range []string{"/api/nao-existe", "/health"} {
		t.Run(path, func(t *testing.T) {
			resp, body := do(t, newApp(), httptest.NewRequest(http.MethodGet, path, nil))

			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
			assert.JSONEq(t, `{"error":{"code":"NOT_FOUND","message":"Not Found"}}`, body)
		})
	}
}

func TestRoutes_CORSLiberaFrontendDeDev(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	req.Header.Set("Origin", frontOrigin)
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)

	resp, _ := do(t, newApp(), req)

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	assert.Equal(t, frontOrigin, resp.Header.Get("Access-Control-Allow-Origin"))
}

func TestRoutes_CORSBloqueiaOutraOrigem(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set("Origin", "http://evil.test")

	resp, _ := do(t, newApp(), req)

	assert.Empty(t, resp.Header.Get("Access-Control-Allow-Origin"))
}

func TestRoutes_HealthDegradadoMantemCORS(t *testing.T) {
	up := controllers.PingerFunc(func(context.Context) error { return nil })
	down := controllers.PingerFunc(func(context.Context) error { return errors.New("redis fora") })
	app := routes.New(routes.Deps{DB: up, Redis: down, CORSOrigins: []string{frontOrigin}})
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set("Origin", frontOrigin)

	resp, body := do(t, app, req)

	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
	assert.Equal(t, frontOrigin, resp.Header.Get("Access-Control-Allow-Origin"))
	assert.JSONEq(t, `{"status":"degraded","checks":{"database":"ok","redis":"down"}}`, body)
}

func TestRoutes_ConversasSemChaveDoLLM(t *testing.T) {
	up := controllers.PingerFunc(func(context.Context) error { return nil })
	app := routes.New(routes.Deps{DB: up, Redis: up, GORM: testutil.DB(t), RateLimit: realLimiter(t, 10)})

	resp, body := do(t, app, httptest.NewRequest(http.MethodPost, "/api/conversations", nil))
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var c struct{ ID string }
	require.NoError(t, json.Unmarshal([]byte(body), &c))

	req := httptest.NewRequest(http.MethodPost, "/api/conversations/"+c.ID+"/messages", strings.NewReader(`{"content":"oi"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = do(t, app, req)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	resp, _ = do(t, app, httptest.NewRequest(http.MethodPost, "/api/chat", nil))
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func realLimiter(t *testing.T, perMin int) fiber.Handler {
	t.Helper()
	rdb := database.ConnectRedis(os.Getenv("REDIS_ADDR"))
	prefix := "test_rl_routes_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	t.Cleanup(func() {
		ctx := context.Background() // t.Context() já está cancelado dentro do Cleanup
		keys, _ := rdb.Keys(ctx, prefix+":*").Result()
		if len(keys) > 0 {
			rdb.Del(ctx, keys...)
		}
		rdb.Close()
	})
	return middleware.RateLimit(middleware.RateLimitConfig{
		Redis: rdb, Prefix: prefix, PerMinute: perMin, PerDay: 100, GlobalPerDay: 100,
		Now: func() time.Time { return time.Date(2026, 3, 10, 12, 0, 20, 0, time.UTC) },
	})
}

type countingRunner struct{ calls int }

func (r *countingRunner) Run(context.Context, string, []agent.Message, agent.Emit) (*agent.Result, error) {
	r.calls++
	return &agent.Result{Reply: "ok"}, nil
}

func TestRoutes_MensagensEstouradoDa429AntesDoLLMEDo404(t *testing.T) {
	up := controllers.PingerFunc(func(context.Context) error { return nil })
	runner := &countingRunner{}
	app := routes.New(routes.Deps{DB: up, Redis: up, GORM: testutil.DB(t), Chat: runner,
		RateLimit: realLimiter(t, 1), CORSOrigins: []string{frontOrigin}})
	send := func(id string) (*http.Response, string) {
		req := httptest.NewRequest(http.MethodPost, "/api/conversations/"+id+"/messages", strings.NewReader(`{"content":"oi"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", frontOrigin)
		return do(t, app, req)
	}
	// a primeira conta mesmo sendo 404
	resp, _ := send("00000000-0000-4000-8000-000000000000")
	require.Equal(t, http.StatusNotFound, resp.StatusCode)

	resp, body := send("00000000-0000-4000-8000-000000000000")

	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Contains(t, body, "RATE_LIMITED")
	assert.NotEmpty(t, resp.Header.Get("Retry-After"))
	assert.Contains(t, resp.Header.Get("Access-Control-Expose-Headers"), "Retry-After")
	assert.Zero(t, runner.calls)
}

func TestRoutes_MensagensSemRedisFalhaFechado(t *testing.T) {
	up := controllers.PingerFunc(func(context.Context) error { return nil })
	app := routes.New(routes.Deps{DB: up, Redis: up, GORM: testutil.DB(t), Chat: &countingRunner{}})

	resp, body := do(t, app, httptest.NewRequest(http.MethodPost, "/api/conversations/x/messages", strings.NewReader(`{"content":"oi"}`)))

	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
	assert.Contains(t, body, "RATE_LIMIT_UNAVAILABLE")
}

func TestRoutes_MensagensEmStreamMantemCORS(t *testing.T) {
	up := controllers.PingerFunc(func(context.Context) error { return nil })
	app := routes.New(routes.Deps{DB: up, Redis: up, GORM: testutil.DB(t), Chat: &countingRunner{},
		RateLimit: realLimiter(t, 10), CORSOrigins: []string{frontOrigin}})
	_, body := do(t, app, httptest.NewRequest(http.MethodPost, "/api/conversations", nil))
	var c struct{ ID string }
	require.NoError(t, json.Unmarshal([]byte(body), &c))
	req := httptest.NewRequest(http.MethodPost, "/api/conversations/"+c.ID+"/messages", strings.NewReader(`{"content":"oi"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", frontOrigin)

	resp, body := do(t, app, req)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))
	assert.Equal(t, frontOrigin, resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Contains(t, body, "event: done\n")
}
