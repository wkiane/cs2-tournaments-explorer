package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/models"
)

const (
	chatTimeout    = 60 * time.Second
	usageTimeout   = 5 * time.Second
	historySize    = 20
	maxContentRune = 2000
)

type ChatRunner interface {
	Run(ctx context.Context, sessionID string, history []agent.Message, emit agent.Emit) (*agent.Result, error)
}

// ConversationController guarda as conversas; Agent nil (sem chave do LLM) faz só /messages responder 503.
type ConversationController struct {
	DB    *gorm.DB
	Agent ChatRunner
}

type conversationJSON struct {
	ID        string       `json:"id"`
	Title     string       `json:"title"`
	CreatedAt time.Time    `json:"createdAt"`
	UpdatedAt time.Time    `json:"updatedAt"`
	Usage     models.Usage `json:"usage"`
}

type chatMessageJSON struct {
	ID        uint            `json:"id"`
	Role      string          `json:"role"`
	Content   string          `json:"content"`
	ToolCalls json.RawMessage `json:"toolCalls"`
	CreatedAt time.Time       `json:"createdAt"`
}

func toConversation(c models.Conversation) conversationJSON {
	return conversationJSON{c.ID, c.Title, c.CreatedAt.UTC(), c.UpdatedAt.UTC(), c.Usage}
}

func toChatMessages(ms []models.ChatMessage) []chatMessageJSON {
	out := make([]chatMessageJSON, len(ms))
	for i, m := range ms {
		out[i] = chatMessageJSON{m.ID, m.Role, m.Content, json.RawMessage(m.ToolCalls), m.CreatedAt.UTC()}
	}
	return out
}

func conversationNotFound(c fiber.Ctx, err error) (bool, error) {
	return notFound(c, err, "CONVERSATION_NOT_FOUND", "conversa não encontrada")
}

func (h *ConversationController) Index(c fiber.Ctx) error {
	cs, err := models.ListConversations(h.DB)
	if err != nil {
		return err
	}
	out := make([]conversationJSON, len(cs))
	for i, cv := range cs {
		out[i] = toConversation(cv)
	}
	return c.JSON(fiber.Map{"conversations": out})
}

func (h *ConversationController) Create(c fiber.Ctx) error {
	cv, err := models.CreateConversation(h.DB)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(toConversation(*cv))
}

func (h *ConversationController) Show(c fiber.Ctx) error {
	cv, err := models.FindConversation(h.DB, c.Params("id"))
	if done, err := conversationNotFound(c, err); done {
		return err
	}
	msgs, err := models.ConversationMessages(h.DB, cv.ID, 0)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"conversation": toConversation(*cv), "messages": toChatMessages(msgs)})
}

func (h *ConversationController) Delete(c fiber.Ctx) error {
	if done, err := conversationNotFound(c, models.DeleteConversation(h.DB, c.Params("id"))); done {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *ConversationController) SendMessage(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), chatTimeout)
	defer cancel()
	db := h.DB.WithContext(ctx)
	cv, err := models.FindConversation(db, c.Params("id"))
	if done, err := conversationNotFound(c, err); done {
		return err
	}
	var req struct {
		Content string `json:"content"`
	}
	content := ""
	if c.Bind().JSON(&req) == nil {
		content = strings.TrimSpace(req.Content)
	}
	if n := utf8.RuneCountInString(content); n < 1 || n > maxContentRune || strings.ContainsRune(content, 0) { // Postgres rejeita NUL
		return apiError(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "content é obrigatório (1-2000 caracteres)")
	}
	if h.Agent == nil {
		return apiError(c, fiber.StatusServiceUnavailable, "AI_UNAVAILABLE", "assistente indisponível: chave do LLM não configurada")
	}

	saved, err := models.ConversationMessages(db, cv.ID, historySize)
	if err != nil {
		return err
	}
	history := make([]agent.Message, 0, len(saved)+1)
	for _, m := range saved {
		history = append(history, agent.Message{Role: m.Role, Content: m.Content})
	}
	history = append(history, agent.Message{Role: "user", Content: content})

	res, err := h.Agent.Run(ctx, cv.ID, history, nil)
	if err != nil {
		if !errors.Is(err, agent.ErrTooManyIterations) {
			log.Errorf("chat: %v", err)
		}
		if res != nil {
			// contexto próprio: o da pergunta pode já ter estourado
			uctx, ucancel := context.WithTimeout(context.WithoutCancel(ctx), usageTimeout)
			defer ucancel()
			if err := models.AddUsage(h.DB.WithContext(uctx), cv.ID, res.Usage); err != nil {
				log.Errorf("chat: gravar uso de tokens: %v", err)
			}
		}
		return apiError(c, fiber.StatusBadGateway, "AI_ERROR", "o assistente não conseguiu responder")
	}
	toolCalls, err := json.Marshal(res.ToolCalls)
	if err != nil {
		return err
	}
	if res.ToolCalls == nil {
		toolCalls = []byte("[]")
	}

	cv, msgs, err := models.AddExchange(db, cv.ID, content, res.Reply, string(toolCalls), res.Usage)
	if done, err := conversationNotFound(c, err); done {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"conversation": toConversation(*cv), "messages": toChatMessages(msgs)})
}
