package middleware_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/middleware"
)

func TestErrorHandler(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{
			"fiber.Error 404", fiber.ErrNotFound, http.StatusNotFound,
			`{"error":{"code":"NOT_FOUND","message":"Not Found"}}`,
		},
		{
			"fiber.Error 400 com mensagem", fiber.NewError(http.StatusBadRequest, "json inválido"), http.StatusBadRequest,
			`{"error":{"code":"BAD_REQUEST","message":"json inválido"}}`,
		},
		{
			"fiber.Error 5xx mantém status e não vaza mensagem",
			fiber.NewError(http.StatusServiceUnavailable, "redis 10.0.0.1:6379 senha=segredo"),
			http.StatusServiceUnavailable,
			`{"error":{"code":"SERVICE_UNAVAILABLE","message":"erro interno"}}`,
		},
		{
			"fiber.Error 500 usa INTERNAL_ERROR",
			fiber.NewError(http.StatusInternalServerError, "pq: senha=segredo"),
			http.StatusInternalServerError,
			`{"error":{"code":"INTERNAL_ERROR","message":"erro interno"}}`,
		},
		{
			"erro interno não vaza", errors.New("pq: senha=segredo"), http.StatusInternalServerError,
			`{"error":{"code":"INTERNAL_ERROR","message":"erro interno"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
			app.Get("/x", func(fiber.Ctx) error { return tt.err })

			resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/x", nil))
			require.NoError(t, err)
			body, _ := io.ReadAll(resp.Body)

			assert.Equal(t, tt.status, resp.StatusCode)
			assert.JSONEq(t, tt.body, string(body))
		})
	}
}
