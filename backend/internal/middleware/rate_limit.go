package middleware

import (
	"context"
	"fmt"
	"net/http"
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
		ip := c.IP()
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
		pipe := cfg.Redis.Pipeline()
		incrs := make([]*redis.IntCmd, len(ws))
		for i, w := range ws {
			incrs[i] = pipe.Incr(ctx, w.key)
			pipe.Expire(ctx, w.key, w.end.Sub(now)+ttlMargin)
		}
		if _, err := pipe.Exec(ctx); err != nil {
			log.Errorf("rate limit: %v", err)
			return RateLimitUnavailable()(c)
		}

		var retry time.Duration
		msg := ""
		for i, w := range ws {
			if incrs[i].Val() > int64(w.limit) {
				if msg == "" {
					msg = "limite de perguntas " + w.name + " atingido"
				}
				retry = max(retry, w.end.Sub(now))
			}
		}
		if msg == "" {
			return c.Next()
		}
		secs := max(int(retry.Seconds()+0.999999), 1)
		c.Set(fiber.HeaderRetryAfter, strconv.Itoa(secs))
		return rateLimitError(c, http.StatusTooManyRequests, "RATE_LIMITED", msg)
	}
}
