package models

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	defaultTitle  = "Nova conversa"
	maxTitleRunes = 60
	maxListed     = 100
)

// Usage são os tokens gastos no LLM.
type Usage struct {
	InputTokens  int64 `json:"inputTokens"`
	OutputTokens int64 `json:"outputTokens"`
}

type Conversation struct {
	ID        string `gorm:"primaryKey;default:gen_random_uuid()"`
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
	Usage     // somado desde a criação
}

type ChatMessage struct {
	ID             uint `gorm:"primaryKey"`
	ConversationID string
	Role           string
	Content        string
	ToolCalls      string `gorm:"type:jsonb;default:'[]'"` // JSON já serializado
	CreatedAt      time.Time
}

func CreateConversation(db *gorm.DB) (*Conversation, error) {
	now := time.Now().UTC().Round(time.Microsecond) // precisão do Postgres: o 201 bate com o GET
	c := &Conversation{Title: defaultTitle, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(c).Error; err != nil {
		return nil, err
	}
	return c, nil
}

func ListConversations(db *gorm.DB) ([]Conversation, error) {
	cs := []Conversation{}
	err := db.Order("updated_at DESC, created_at DESC").Limit(maxListed).Find(&cs).Error
	return cs, err
}

// FindConversation devolve gorm.ErrRecordNotFound também para id que não é UUID.
func FindConversation(db *gorm.DB, id string) (*Conversation, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, gorm.ErrRecordNotFound
	}
	var c Conversation
	if err := db.First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// ConversationMessages devolve as mensagens em ordem cronológica; limit > 0 pega só as últimas.
func ConversationMessages(db *gorm.DB, id string, limit int) ([]ChatMessage, error) {
	msgs := []ChatMessage{}
	q := db.Where("conversation_id = ?", id)
	if limit > 0 {
		q = q.Order("created_at DESC, id DESC").Limit(limit)
	} else {
		q = q.Order("created_at, id")
	}
	if err := q.Find(&msgs).Error; err != nil {
		return nil, err
	}
	if limit > 0 {
		for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
			msgs[i], msgs[j] = msgs[j], msgs[i]
		}
	}
	return msgs, nil
}

func DeleteConversation(db *gorm.DB, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return gorm.ErrRecordNotFound
	}
	res := db.Delete(&Conversation{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// addUsage soma no próprio SQL, para perguntas concorrentes não se sobrescreverem.
func addUsage(u Usage) map[string]any {
	return map[string]any{
		"input_tokens":  gorm.Expr("input_tokens + ?", u.InputTokens),
		"output_tokens": gorm.Expr("output_tokens + ?", u.OutputTokens),
	}
}

// AddUsage soma só os tokens (pergunta que falhou): UpdateColumns não mexe em updated_at.
func AddUsage(db *gorm.DB, id string, u Usage) error {
	if _, err := uuid.Parse(id); err != nil {
		return gorm.ErrRecordNotFound
	}
	res := db.Model(&Conversation{}).Where("id = ?", id).UpdateColumns(addUsage(u))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// AddExchange grava a pergunta e a resposta, soma os tokens, atualiza updated_at e, na primeira pergunta, o título.
func AddExchange(db *gorm.DB, id, question, reply, toolCalls string, u Usage) (*Conversation, []ChatMessage, error) {
	var conv *Conversation
	msgs := []ChatMessage{
		{ConversationID: id, Role: "user", Content: question, ToolCalls: "[]"},
		{ConversationID: id, Role: "assistant", Content: reply, ToolCalls: toolCalls},
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		// trava a linha: pergunta concorrente espera e já vê as mensagens da anterior
		c, err := FindConversation(tx.Clauses(clause.Locking{Strength: "UPDATE"}), id)
		if err != nil {
			return err
		}
		var n int64
		if err := tx.Model(&ChatMessage{}).Where("conversation_id = ?", id).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			c.Title = truncateTitle(question)
		}
		now := time.Now().UTC().Round(time.Microsecond) // precisão do Postgres: o 201 bate com o GET
		c.UpdatedAt = now
		for i := range msgs {
			msgs[i].CreatedAt = now
		}
		if err := tx.Create(&msgs).Error; err != nil {
			return err
		}
		c.InputTokens += u.InputTokens // a linha está travada: bate com o que o SQL grava
		c.OutputTokens += u.OutputTokens
		conv = c
		set := addUsage(u)
		set["title"], set["updated_at"] = c.Title, now
		return tx.Model(&Conversation{}).Where("id = ?", id).Updates(set).Error
	})
	if err != nil {
		return nil, nil, err
	}
	return conv, msgs, nil
}

func truncateTitle(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= maxTitleRunes {
		return s
	}
	return string([]rune(s)[:maxTitleRunes]) + "…"
}
