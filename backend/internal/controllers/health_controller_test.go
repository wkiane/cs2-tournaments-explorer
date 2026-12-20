package controllers_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/controllers"
)

var (
	up   = controllers.PingerFunc(func(context.Context) error { return nil })
	down = controllers.PingerFunc(func(context.Context) error {
		return errors.New("dial tcp 10.0.0.1:5432: senha=segredo connection refused")
	})
	// hang só retorna quando o contexto expira.
	hang = controllers.PingerFunc(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
)

func getHealth(t *testing.T, ctrl *controllers.HealthController) (int, string) {
	t.Helper()
	app := fiber.New()
	app.Get("/api/health", ctrl.Show)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/health", nil))
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
	return resp.StatusCode, string(body)
}

func TestHealthController_Show(t *testing.T) {
	tests := []struct {
		name   string
		db     controllers.Pinger
		redis  controllers.Pinger
		status int
		body   string
	}{
		{
			"tudo ok", up, up, http.StatusOK,
			`{"status":"ok","checks":{"database":"ok","redis":"ok"}}`,
		},
		{
			"database down", down, up, http.StatusServiceUnavailable,
			`{"status":"degraded","checks":{"database":"down","redis":"ok"}}`,
		},
		{
			"redis down", up, down, http.StatusServiceUnavailable,
			`{"status":"degraded","checks":{"database":"ok","redis":"down"}}`,
		},
		{
			"ambos down", down, down, http.StatusServiceUnavailable,
			`{"status":"degraded","checks":{"database":"down","redis":"down"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := &controllers.HealthController{DB: tt.db, Redis: tt.redis}

			status, body := getHealth(t, ctrl)

			assert.Equal(t, tt.status, status)
			assert.JSONEq(t, tt.body, body)
		})
	}
}

func TestHealthController_Show_NaoExpoeErroInterno(t *testing.T) {
	ctrl := &controllers.HealthController{DB: down, Redis: down}

	_, body := getHealth(t, ctrl)

	assert.NotContains(t, body, "dial tcp")
	assert.NotContains(t, body, "segredo")
	assert.NotContains(t, body, "5432")
}

func TestHealthController_Show_CheckQueEstouraTimeoutFicaDown(t *testing.T) {
	ctrl := &controllers.HealthController{DB: up, Redis: hang, Timeout: 50 * time.Millisecond}

	start := time.Now()
	status, body := getHealth(t, ctrl)

	assert.Less(t, time.Since(start), time.Second)
	assert.Equal(t, http.StatusServiceUnavailable, status)
	assert.JSONEq(t, `{"status":"degraded","checks":{"database":"ok","redis":"down"}}`, body)
}

func TestHealthController_TimeoutPadraoDe2s(t *testing.T) {
	assert.Equal(t, 2*time.Second, controllers.DefaultHealthTimeout)
}

func TestHealthController_Show_PingerQueIgnoraContextoFicaDown(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	// stuck ignora o ctx: só volta quando o teste termina.
	stuck := controllers.PingerFunc(func(context.Context) error {
		<-release
		return nil
	})
	ctrl := &controllers.HealthController{DB: stuck, Redis: up, Timeout: 100 * time.Millisecond}

	start := time.Now()
	status, body := getHealth(t, ctrl)
	elapsed := time.Since(start)

	assert.Less(t, elapsed, 500*time.Millisecond, "health demorou %s", elapsed)
	assert.Equal(t, http.StatusServiceUnavailable, status)
	assert.JSONEq(t, `{"status":"degraded","checks":{"database":"down","redis":"ok"}}`, body)
}
