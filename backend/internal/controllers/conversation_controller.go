package controllers

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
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
	DB      *gorm.DB
	Agent   ChatRunner
	Timeout time.Duration // prazo de uma pergunta; 0 = chatTimeout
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

// SendMessage valida a pergunta (erros em JSON) e, aceita, responde por SSE.
func (h *ConversationController) SendMessage(c fiber.Ctx) error {
	timeout := h.Timeout
	if timeout == 0 {
		timeout = chatTimeout
	}
	deadline := time.Now().Add(timeout)
	ctx, cancel := context.WithDeadline(c.Context(), deadline)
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
		content = strings.Clone(strings.TrimSpace(req.Content)) // usado depois que o handler retorna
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

	id := cv.ID // veio do banco: não aponta para a memória reaproveitada do Fiber
	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set(fiber.HeaderCacheControl, "no-cache")
	c.Set("X-Accel-Buffering", "no") // proxy (nginx) não segura o stream
	c.Response().SetConnectionClose()
	c.Response().ImmediateHeaderFlush = true
	// Daqui em diante roda depois que o handler retorna: nada de c.
	return c.SendStreamWriter(func(w *bufio.Writer) {
		gone := false
		send := func(event string, data any) {
			if gone {
				return // cliente saiu: o agente termina e grava mesmo assim
			}
			b, err := json.Marshal(data) // uma linha só: quebras de linha saem escapadas
			if err != nil {
				log.Errorf("chat: evento %s: %v", event, err)
				return
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
			gone = w.Flush() != nil
		}
		// contexto próprio: cliente desconectado não cancela a pergunta
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		send(h.answer(ctx, id, history, send))
	})
}

func errorEvent(code, message string) (string, any) {
	return "error", fiber.Map{"error": fiber.Map{"code": code, "message": message}}
}

// answer roda o agente, grava a troca e devolve o evento final (done ou error).
func (h *ConversationController) answer(ctx context.Context, id string, history []agent.Message, emit agent.Emit) (event string, data any) {
	internal := func(err any) (string, any) {
		log.Errorf("chat: %v", err)
		return errorEvent("INTERNAL_ERROR", "erro interno")
	}
	// Aqui o middleware recover não alcança: um panic derrubaria o processo.
	defer func() {
		if r := recover(); r != nil {
			event, data = internal(fmt.Sprintf("panic: %v\n%s", r, debug.Stack()))
		}
	}()

	res, err := h.Agent.Run(ctx, id, history, emit)
	if err != nil {
		if !errors.Is(err, agent.ErrTooManyIterations) {
			log.Errorf("chat: %v", err)
		}
		if res != nil {
			// contexto próprio: o da pergunta pode já ter estourado
			uctx, ucancel := context.WithTimeout(context.Background(), usageTimeout)
			defer ucancel()
			if err := models.AddUsage(h.DB.WithContext(uctx), id, res.Usage); err != nil {
				log.Errorf("chat: gravar uso de tokens: %v", err)
			}
		}
		return errorEvent("AI_ERROR", "o assistente não conseguiu responder")
	}
	toolCalls, err := json.Marshal(res.ToolCalls)
	if err != nil {
		return internal(err)
	}
	if res.ToolCalls == nil {
		toolCalls = []byte("[]")
	}

	cv, msgs, err := models.AddExchange(h.DB.WithContext(ctx), id, history[len(history)-1].Content, res.Reply, string(toolCalls), res.Usage)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errorEvent("CONVERSATION_NOT_FOUND", "conversa não encontrada")
	}
	if err != nil {
		return internal(err)
	}
	return "done", fiber.Map{"conversation": toConversation(*cv), "messages": toChatMessages(msgs)}
}
