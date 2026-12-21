package controllers_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/controllers"
	"github.com/willa/claude_tempplate/backend/internal/middleware"
)

type fakeRunner struct {
	res     *agent.Result
	err     error
	session string
	history []agent.Message
}

func (f *fakeRunner) Run(_ context.Context, session string, h []agent.Message) (*agent.Result, error) {
	f.session, f.history = session, h
	return f.res, f.err
}

func postChat(t *testing.T, r controllers.ChatRunner, body string) (int, map[string]any) {
	t.Helper()
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/chat", (&controllers.ChatController{Agent: r}).Create)
	req := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out))
	return resp.StatusCode, out
}

func errCode(body map[string]any) string { return body["error"].(map[string]any)["code"].(string) }

func TestChatController_Create_200(t *testing.T) {
	f := &fakeRunner{res: &agent.Result{Reply: "FURIA 3x1", ToolCalls: []agent.ToolCall{{Name: "list_events", Input: json.RawMessage(`{}`)}}}}

	status, body := postChat(t, f, `{"sessionId":"abc-123","messages":[{"role":"user","content":"oi"},{"role":"assistant","content":"olá"},{"role":"user","content":"final?"}]}`)

	assert.Equal(t, 200, status)
	assert.Equal(t, "FURIA 3x1", body["reply"])
	assert.Equal(t, []any{map[string]any{"name": "list_events", "input": map[string]any{}}}, body["toolCalls"])
	assert.Equal(t, "abc-123", f.session)
	assert.Equal(t, []agent.Message{{Role: "user", Content: "oi"}, {Role: "assistant", Content: "olá"}, {Role: "user", Content: "final?"}}, f.history)
}

func TestChatController_Create_422(t *testing.T) {
	msg := func(role, content string) string { return `{"role":"` + role + `","content":"` + content + `"}` }
	many := strings.TrimSuffix(strings.Repeat(msg("user", "x")+",", 21), ",")
	tests := []struct{ name, body string }{
		{"json quebrado", `{`},
		{"sem sessionId", `{"messages":[` + msg("user", "oi") + `]}`},
		{"sessionId com caractere inválido", `{"sessionId":"a b","messages":[` + msg("user", "oi") + `]}`},
		{"sessionId longo", `{"sessionId":"` + strings.Repeat("a", 65) + `","messages":[` + msg("user", "oi") + `]}`},
		{"sem mensagens", `{"sessionId":"s","messages":[]}`},
		{"mais de 20 mensagens", `{"sessionId":"s","messages":[` + many + `]}`},
		{"role inválido", `{"sessionId":"s","messages":[` + msg("system", "oi") + `]}`},
		{"última não é user", `{"sessionId":"s","messages":[` + msg("user", "oi") + `,` + msg("assistant", "x") + `]}`},
		{"content vazio", `{"sessionId":"s","messages":[` + msg("user", "") + `]}`},
		{"content grande", `{"sessionId":"s","messages":[` + msg("user", strings.Repeat("é", 2001)) + `]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := postChat(t, &fakeRunner{}, tt.body)

			assert.Equal(t, 422, status)
			assert.Equal(t, "VALIDATION_ERROR", errCode(body))
		})
	}
}

func TestChatController_Create_ConteudoNoLimiteEh200(t *testing.T) {
	f := &fakeRunner{res: &agent.Result{ToolCalls: []agent.ToolCall{}}}

	status, _ := postChat(t, f, `{"sessionId":"s","messages":[{"role":"user","content":"`+strings.Repeat("é", 2000)+`"}]}`)

	assert.Equal(t, 200, status)
}

func TestChatController_Create_503SemChave(t *testing.T) {
	status, body := postChat(t, nil, `{"sessionId":"s","messages":[{"role":"user","content":"oi"}]}`)

	assert.Equal(t, 503, status)
	assert.Equal(t, "AI_UNAVAILABLE", errCode(body))
}

func TestChatController_Create_502(t *testing.T) {
	for name, err := range map[string]error{"llm": errors.New("llm: status 401 segredo"), "iterações": agent.ErrTooManyIterations} {
		t.Run(name, func(t *testing.T) {
			status, body := postChat(t, &fakeRunner{err: err}, `{"sessionId":"s","messages":[{"role":"user","content":"oi"}]}`)

			assert.Equal(t, 502, status)
			assert.Equal(t, "AI_ERROR", errCode(body))
			assert.NotContains(t, body["error"].(map[string]any)["message"], "segredo")
		})
	}
}
