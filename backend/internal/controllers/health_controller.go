package controllers

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
)

// DefaultHealthTimeout é o tempo máximo de cada check (contrato: 2s).
const DefaultHealthTimeout = 2 * time.Second

const (
	checkOK   = "ok"
	checkDown = "down"
)

// Pinger é qualquer dependência que sabe responder se está no ar.
type Pinger interface {
	Ping(ctx context.Context) error
}

// PingerFunc adapta uma função comum para Pinger.
type PingerFunc func(ctx context.Context) error

func (f PingerFunc) Ping(ctx context.Context) error { return f(ctx) }

type HealthController struct {
	DB      Pinger
	Redis   Pinger
	Timeout time.Duration // zero usa DefaultHealthTimeout
}

type healthChecks struct {
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

type healthResponse struct {
	Status string       `json:"status"`
	Checks healthChecks `json:"checks"`
}

// Show responde GET /api/health. Os checks rodam em paralelo, cada um com seu timeout.
func (h *HealthController) Show(c fiber.Ctx) error {
	var checks healthChecks
	var wg sync.WaitGroup
	wg.Go(func() { checks.Database = h.check(c.Context(), h.DB) })
	wg.Go(func() { checks.Redis = h.check(c.Context(), h.Redis) })
	wg.Wait()

	resp := healthResponse{Status: "ok", Checks: checks}
	status := http.StatusOK
	if checks.Database != checkOK || checks.Redis != checkOK {
		resp.Status = "degraded"
		status = http.StatusServiceUnavailable
	}
	return c.Status(status).JSON(resp)
}

// check devolve só "ok" ou "down": o erro real nunca vai para a resposta.
// O select garante o timeout mesmo se o Pinger ignorar o contexto.
func (h *HealthController) check(parent context.Context, p Pinger) string {
	if p == nil {
		return checkDown
	}
	timeout := h.Timeout
	if timeout <= 0 {
		timeout = DefaultHealthTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	result := make(chan error, 1) // buffer: a goroutine não trava se ninguém ler
	go func() { result <- p.Ping(ctx) }()

	select {
	case err := <-result:
		if err != nil {
			return checkDown
		}
		return checkOK
	case <-ctx.Done():
		return checkDown
	}
}
