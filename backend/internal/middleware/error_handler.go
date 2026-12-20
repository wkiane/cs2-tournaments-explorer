// Package middleware reúne middlewares e o error handler global do Fiber.
package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

// ErrorHandler responde no formato de erro do contrato:
// { "error": { "code": "STRING_CODE", "message": "texto legível" } }
// Em 5xx (fiber.Error ou erro qualquer) a mensagem é sempre genérica: o erro
// real só vai para o log.
func ErrorHandler(c fiber.Ctx, err error) error {
	status := http.StatusInternalServerError
	message := ""
	var fe *fiber.Error
	if errors.As(err, &fe) {
		status, message = fe.Code, fe.Message
	}

	body := errorBody{Code: codeFor(status), Message: message}
	if status >= http.StatusInternalServerError {
		body.Message = "erro interno"
		log.Errorf("%s %s: %v", c.Method(), c.Path(), err)
	}
	return c.Status(status).JSON(errorResponse{Error: body})
}

// codeFor transforma o status HTTP em código: 404 -> NOT_FOUND, 500 -> INTERNAL_ERROR.
func codeFor(status int) string {
	if status == http.StatusInternalServerError {
		return "INTERNAL_ERROR"
	}
	return strings.ToUpper(strings.ReplaceAll(http.StatusText(status), " ", "_"))
}
