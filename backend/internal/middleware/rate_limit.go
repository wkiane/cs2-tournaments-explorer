package middleware

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/redis/go-redis/v9"
)

const (
	rateLimitTimeout = time.Second
	ttlMargin        = time.Minute
)

// checkScript é atômico: só incrementa (e aplica o TTL) se nenhuma janela estiver no limite,
// então requisições bloqueadas não gastam cota. Devolve 1 para cada janela que bloqueou.
var checkScript = redis.NewScript(`
local blocked, any = {}, false
for i = 1, 3 do
  local n = tonumber(redis.call('GET', KEYS[i]) or '0')
  if n >= tonumber(ARGV[i]) then blocked[i] = 1; any = true else blocked[i] = 0 end
end
if not any then
  for i = 1, 3 do
    redis.call('INCR', KEYS[i])
    redis.call('EXPIRE', KEYS[i], ARGV[3 + i])
  end
end
return blocked
`)

// rateLimitIP agrupa IPv6 por /64 (um cliente costuma ter o bloco inteiro).
func rateLimitIP(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil || a.Is4() || a.Is4In6() {
		return ip
	}
	p, _ := a.Prefix(64)
	return p.String()
}

type RateLimitConfig struct {
	Redis                           *redis.Client
	Prefix                          string
	PerMinute, PerDay, GlobalPerDay int
	Now                             func() time.Time // nil = time.Now (injetável nos testes)
}

func rateLimitError(c fiber.Ctx, status int, code, msg string) error {
	return c.Status(status).JSON(errorResponse{Error: errorBody{Code: code, Message: msg}})
}

// RateLimitUnavailable bloqueia tudo com 503: usado quando não há Redis (fail-closed).
func RateLimitUnavailable() fiber.Handler {
	return func(c fiber.Ctx) error {
		return rateLimitError(c, http.StatusServiceUnavailable, "RATE_LIMIT_UNAVAILABLE", "limite de perguntas indisponível, tente mais tarde")
	}
}

// RateLimit aplica janelas fixas em UTC (IP/minuto, IP/dia, global/dia). Toda requisição conta.
// Redis com erro ou lento (1s) responde 503 sem chamar o próximo handler.
// O IP vem de c.IP(): atrás de proxy/CDN é preciso configurar TrustProxy no fiber.Config,
// senão todos os clientes parecem ter o IP do proxy.
func RateLimit(cfg RateLimitConfig) fiber.Handler {
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return func(c fiber.Ctx) error {
		now := nowFn().UTC()
		day := now.Format("2006-01-02")
		endMin := now.Truncate(time.Minute).Add(time.Minute)
		endDay := now.Truncate(24 * time.Hour).Add(24 * time.Hour)
		if cfg.Redis == nil {
			return RateLimitUnavailable()(c)
		}
		ip := rateLimitIP(c.IP())
		type window struct {
			key, name string
			limit     int
			end       time.Time
		}
		ws := []window{
			{fmt.Sprintf("%s:ratelimit:ip:%s:min:%d", cfg.Prefix, ip, now.Unix()/60), "por minuto", cfg.PerMinute, endMin},
			{fmt.Sprintf("%s:ratelimit:ip:%s:day:%s", cfg.Prefix, ip, day), "por dia", cfg.PerDay, endDay},
			{fmt.Sprintf("%s:ratelimit:global:day:%s", cfg.Prefix, day), "global por dia", cfg.GlobalPerDay, endDay},
		}

		ctx, cancel := context.WithTimeout(c.Context(), rateLimitTimeout)
		defer cancel()
		keys := make([]string, len(ws))
		args := make([]any, 0, 2*len(ws))
		for i, w := range ws {
			keys[i] = w.key
			args = append(args, w.limit)
		}
		for _, w := range ws {
			args = append(args, int((w.end.Sub(now) + ttlMargin).Seconds()))
		}
		blocked, err := checkScript.Run(ctx, cfg.Redis, keys, args...).Int64Slice()
		if err != nil || len(blocked) != len(ws) {
			log.Errorf("rate limit: %v", err)
			return RateLimitUnavailable()(c)
		}

		var retry time.Duration
		msg := ""
		for i, w := range ws {
			if blocked[i] == 1 && w.end.Sub(now) > retry {
				retry = w.end.Sub(now)
				msg = "limite de perguntas " + w.name + " atingido"
			}
		}
		if msg == "" {
			return c.Next()
		}
		secs := max(int(math.Ceil(retry.Seconds())), 1)
		c.Set(fiber.HeaderRetryAfter, strconv.Itoa(secs))
		return rateLimitError(c, http.StatusTooManyRequests, "RATE_LIMITED", msg)
	}
}
