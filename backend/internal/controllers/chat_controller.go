package controllers

import (
	"context"
	"errors"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"

	"github.com/willa/claude_tempplate/backend/internal/agent"
)

const chatTimeout = 60 * time.Second

var sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

type ChatRunner interface {
	Run(ctx context.Context, sessionID string, history []agent.Message) (*agent.Result, error)
}

// ChatController expõe o agente; Agent nil (sem chave do LLM) responde 503.
type ChatController struct {
	Agent ChatRunner
}

type chatRequest struct {
	SessionID string `json:"sessionId"`
	Messages  []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

func (r chatRequest) history() ([]agent.Message, bool) {
	n := len(r.Messages)
	if !sessionIDRe.MatchString(r.SessionID) || n < 1 || n > 20 || r.Messages[n-1].Role != "user" {
		return nil, false
	}
	h := make([]agent.Message, n)
	for i, m := range r.Messages {
		if (m.Role != "user" && m.Role != "assistant") || utf8.RuneCountInString(m.Content) < 1 || utf8.RuneCountInString(m.Content) > 2000 {
			return nil, false
		}
		h[i] = agent.Message{Role: m.Role, Content: m.Content}
	}
	return h, true
}

func (h *ChatController) Create(c fiber.Ctx) error {
	if h.Agent == nil {
		return apiError(c, fiber.StatusServiceUnavailable, "AI_UNAVAILABLE", "assistente indisponível: chave do LLM não configurada")
	}
	var req chatRequest
	if err := c.Bind().JSON(&req); err != nil {
		return apiError(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "corpo inválido")
	}
	history, ok := req.history()
	if !ok {
		return apiError(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR",
			"sessionId (1-64, A-Za-z0-9-) e 1-20 mensagens (user/assistant, 1-2000 caracteres) são obrigatórios; a última deve ser user")
	}
	ctx, cancel := context.WithTimeout(c.Context(), chatTimeout)
	defer cancel()
	res, err := h.Agent.Run(ctx, req.SessionID, history)
	if err != nil {
		if !errors.Is(err, agent.ErrTooManyIterations) {
			log.Errorf("chat: %v", err)
		}
		return apiError(c, fiber.StatusBadGateway, "AI_ERROR", "o assistente não conseguiu responder")
	}
	return c.JSON(res)
}
