package controllers_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/controllers"
	"github.com/willa/claude_tempplate/backend/internal/middleware"
	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

const missingConv = "00000000-0000-4000-8000-000000000000"

type fakeRunner struct {
	res     *agent.Result
	err     error
	session string
	history []agent.Message
	calls   int
}

func (f *fakeRunner) Run(_ context.Context, session string, h []agent.Message, _ agent.Emit) (*agent.Result, error) {
	f.calls++
	f.session, f.history = session, h
	return f.res, f.err
}

func convApp(db *gorm.DB, r controllers.ChatRunner) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	c := &controllers.ConversationController{DB: db, Agent: r}
	app.Get("/conversations", c.Index)
	app.Post("/conversations", c.Create)
	app.Get("/conversations/:id", c.Show)
	app.Delete("/conversations/:id", c.Delete)
	app.Post("/conversations/:id/messages", c.SendMessage)
	return app
}

func call(t *testing.T, app *fiber.App, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	if len(raw) > 0 {
		require.NoError(t, json.Unmarshal(raw, &out))
	}
	return resp.StatusCode, out
}

func newConv(t *testing.T, db *gorm.DB) string {
	c, err := models.CreateConversation(db)
	require.NoError(t, err)
	return c.ID
}

func countMsgs(db *gorm.DB, id string) int64 {
	var n int64
	db.Model(&models.ChatMessage{}).Where("conversation_id = ?", id).Count(&n)
	return n
}

func TestConversationController_Create_201(t *testing.T) {
	status, body := call(t, convApp(testutil.DB(t), nil), "POST", "/conversations", "")

	assert.Equal(t, 201, status)
	assert.Equal(t, "Nova conversa", body["title"])
	assert.Len(t, body["id"], 36)
	assert.NotEmpty(t, body["createdAt"])
	assert.NotEmpty(t, body["updatedAt"])
}

func TestConversationController_Index_200(t *testing.T) {
	db := testutil.DB(t)
	require.NoError(t, db.Exec("LOCK TABLE conversations IN EXCLUSIVE MODE").Error)
	require.NoError(t, db.Exec("DELETE FROM conversations").Error)
	id := newConv(t, db)

	status, body := call(t, convApp(db, nil), "GET", "/conversations", "")

	assert.Equal(t, 200, status)
	list := body["conversations"].([]any)
	require.Len(t, list, 1)
	assert.Equal(t, id, list[0].(map[string]any)["id"])
}

func TestConversationController_Index_Vazio(t *testing.T) {
	db := testutil.DB(t)
	require.NoError(t, db.Exec("LOCK TABLE conversations IN EXCLUSIVE MODE").Error)
	require.NoError(t, db.Exec("DELETE FROM conversations").Error)

	status, body := call(t, convApp(db, nil), "GET", "/conversations", "")

	assert.Equal(t, 200, status)
	assert.Equal(t, []any{}, body["conversations"])
}

func TestConversationController_Show(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	_, _, err := models.AddExchange(db, id, "oi", "olá", `[{"name":"list_events","input":{}}]`, models.Usage{})
	require.NoError(t, err)

	status, body := call(t, convApp(db, nil), "GET", "/conversations/"+id, "")

	assert.Equal(t, 200, status)
	assert.Equal(t, "oi", body["conversation"].(map[string]any)["title"])
	msgs := body["messages"].([]any)
	require.Len(t, msgs, 2)
	u, a := msgs[0].(map[string]any), msgs[1].(map[string]any)
	assert.Equal(t, "user", u["role"])
	assert.Equal(t, []any{}, u["toolCalls"])
	assert.Equal(t, "assistant", a["role"])
	assert.Equal(t, []any{map[string]any{"name": "list_events", "input": map[string]any{}}}, a["toolCalls"])
	assert.NotZero(t, a["id"])
	assert.NotEmpty(t, a["createdAt"])
}

func TestConversationController_Show_404(t *testing.T) {
	for _, id := range []string{missingConv, "abc"} {
		status, body := call(t, convApp(testutil.DB(t), nil), "GET", "/conversations/"+id, "")
		assert.Equal(t, 404, status, id)
		assert.Equal(t, "CONVERSATION_NOT_FOUND", errCode(body), id)
	}
}

func TestConversationController_Delete(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	app := convApp(db, nil)

	status, _ := call(t, app, "DELETE", "/conversations/"+id, "")
	assert.Equal(t, 204, status)

	status, body := call(t, app, "DELETE", "/conversations/"+id, "")
	assert.Equal(t, 404, status)
	assert.Equal(t, "CONVERSATION_NOT_FOUND", errCode(body))

	status, body = call(t, app, "DELETE", "/conversations/abc", "")
	assert.Equal(t, 404, status)
	assert.Equal(t, "CONVERSATION_NOT_FOUND", errCode(body))
}

func TestConversationController_SendMessage_201(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := &fakeRunner{res: &agent.Result{Reply: "FURIA 3x1", ToolCalls: []agent.ToolCall{{Name: "list_events", Input: json.RawMessage(`{}`)}}}}
	app := convApp(db, f)

	status, body := call(t, app, "POST", "/conversations/"+id+"/messages", `{"content":"  final?  "}`)

	assert.Equal(t, 201, status)
	assert.Equal(t, "final?", body["conversation"].(map[string]any)["title"])
	msgs := body["messages"].([]any)
	require.Len(t, msgs, 2)
	assert.Equal(t, "user", msgs[0].(map[string]any)["role"])
	assert.Equal(t, "final?", msgs[0].(map[string]any)["content"])
	assert.Equal(t, []any{}, msgs[0].(map[string]any)["toolCalls"])
	assert.Equal(t, "FURIA 3x1", msgs[1].(map[string]any)["content"])
	assert.Equal(t, []any{map[string]any{"name": "list_events", "input": map[string]any{}}}, msgs[1].(map[string]any)["toolCalls"])
	assert.Equal(t, id, f.session)
	assert.Equal(t, []agent.Message{{Role: "user", Content: "final?"}}, f.history)
	assert.EqualValues(t, 2, countMsgs(db, id))
}

func TestConversationController_SendMessage_EnviaHistoricoDas20Ultimas(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	for range 11 {
		_, _, err := models.AddExchange(db, id, "q", "r", "[]", models.Usage{})
		require.NoError(t, err)
	}
	f := &fakeRunner{res: &agent.Result{Reply: "ok", ToolCalls: []agent.ToolCall{}}}

	status, _ := call(t, convApp(db, f), "POST", "/conversations/"+id+"/messages", `{"content":"nova"}`)

	assert.Equal(t, 201, status)
	require.Len(t, f.history, 21)
	assert.Equal(t, agent.Message{Role: "user", Content: "nova"}, f.history[20])
	assert.Equal(t, "assistant", f.history[19].Role)
}

func TestConversationController_SendMessage_404(t *testing.T) {
	f := &fakeRunner{}
	for _, id := range []string{missingConv, "abc"} {
		status, body := call(t, convApp(testutil.DB(t), f), "POST", "/conversations/"+id+"/messages", `{"content":"oi"}`)
		assert.Equal(t, 404, status, id)
		assert.Equal(t, "CONVERSATION_NOT_FOUND", errCode(body), id)
	}
	assert.Zero(t, f.calls)
}

func TestConversationController_SendMessage_422(t *testing.T) {
	tests := map[string]string{
		"vazio":      `{"content":""}`,
		"só espaços": `{"content":"   "}`,
		"faltando":   `{}`,
		"grande":     `{"content":"` + strings.Repeat("a", 2001) + `"}`,
		"json":       `{`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			db := testutil.DB(t)
			id := newConv(t, db)
			f := &fakeRunner{res: &agent.Result{Reply: "x"}}

			status, out := call(t, convApp(db, f), "POST", "/conversations/"+id+"/messages", body)

			assert.Equal(t, 422, status)
			assert.Equal(t, "VALIDATION_ERROR", errCode(out))
			assert.Zero(t, f.calls)
		})
	}
}

func TestConversationController_SendMessage_Aceita2000Runas(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := &fakeRunner{res: &agent.Result{Reply: "x", ToolCalls: []agent.ToolCall{}}}

	status, _ := call(t, convApp(db, f), "POST", "/conversations/"+id+"/messages", `{"content":"`+strings.Repeat("é", 2000)+`"}`)

	assert.Equal(t, 201, status)
}

func TestConversationController_SendMessage_503SemChave(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)

	status, body := call(t, convApp(db, nil), "POST", "/conversations/"+id+"/messages", `{"content":"oi"}`)

	assert.Equal(t, 503, status)
	assert.Equal(t, "AI_UNAVAILABLE", errCode(body))
	assert.Zero(t, countMsgs(db, id))
}

func TestConversationController_SendMessage_502NaoGrava(t *testing.T) {
	for _, e := range []error{errors.New("boom segredo"), agent.ErrTooManyIterations, agent.ErrEmptyReply} {
		db := testutil.DB(t)
		id := newConv(t, db)

		status, body := call(t, convApp(db, &fakeRunner{err: e}), "POST", "/conversations/"+id+"/messages", `{"content":"oi"}`)

		assert.Equal(t, 502, status)
		assert.Equal(t, "AI_ERROR", errCode(body))
		assert.NotContains(t, body["error"].(map[string]any)["message"], "segredo")
		assert.Zero(t, countMsgs(db, id))
		c, _ := models.FindConversation(db, id)
		assert.Equal(t, "Nova conversa", c.Title)
	}
}

func TestConversationController_SendMessage_422ComNUL(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := &fakeRunner{res: &agent.Result{Reply: "x"}}

	status, out := call(t, convApp(db, f), "POST", "/conversations/"+id+"/messages", `{"content":"a\u0000b"}`)

	assert.Equal(t, 422, status)
	assert.Equal(t, "VALIDATION_ERROR", errCode(out))
	assert.Zero(t, f.calls)
}

func TestConversationController_SendMessage_TimestampsBatemComGET(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := &fakeRunner{res: &agent.Result{Reply: "x", ToolCalls: []agent.ToolCall{}}}
	app := convApp(db, f)

	_, posted := call(t, app, "POST", "/conversations/"+id+"/messages", `{"content":"oi"}`)
	_, got := call(t, app, "GET", "/conversations/"+id, "")

	assert.Equal(t, got["conversation"], posted["conversation"])
	assert.Equal(t, got["messages"], posted["messages"])
	assert.True(t, strings.HasSuffix(posted["conversation"].(map[string]any)["updatedAt"].(string), "Z"))
}

func TestConversationController_Create_TimestampsBatemComGET(t *testing.T) {
	app := convApp(testutil.DB(t), nil)

	_, created := call(t, app, "POST", "/conversations", "")
	_, got := call(t, app, "GET", "/conversations/"+created["id"].(string), "")

	assert.Equal(t, got["conversation"], created)
}

func usageJSON(in, out float64) map[string]any {
	return map[string]any{"inputTokens": in, "outputTokens": out}
}

func TestConversationController_UsageEmTodasAsRotas(t *testing.T) {
	db := testutil.DB(t)
	require.NoError(t, db.Exec("LOCK TABLE conversations IN EXCLUSIVE MODE").Error)
	require.NoError(t, db.Exec("DELETE FROM conversations").Error)
	f := &fakeRunner{res: &agent.Result{Reply: "ok", ToolCalls: []agent.ToolCall{}, Usage: models.Usage{InputTokens: 3223, OutputTokens: 134}}}
	app := convApp(db, f)

	_, created := call(t, app, "POST", "/conversations", "")
	assert.Equal(t, usageJSON(0, 0), created["usage"])
	path := "/conversations/" + created["id"].(string)

	_, posted := call(t, app, "POST", path+"/messages", `{"content":"oi"}`)
	assert.Equal(t, usageJSON(3223, 134), posted["conversation"].(map[string]any)["usage"])
	_, posted = call(t, app, "POST", path+"/messages", `{"content":"de novo"}`)
	assert.Equal(t, usageJSON(6446, 268), posted["conversation"].(map[string]any)["usage"])

	_, shown := call(t, app, "GET", path, "")
	assert.Equal(t, usageJSON(6446, 268), shown["conversation"].(map[string]any)["usage"])
	_, listed := call(t, app, "GET", "/conversations", "")
	assert.Equal(t, usageJSON(6446, 268), listed["conversations"].([]any)[0].(map[string]any)["usage"])
}

func TestConversationController_SendMessage_502SomaUsoSemGravarMensagens(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	before, err := models.FindConversation(db, id)
	require.NoError(t, err)
	f := &fakeRunner{res: &agent.Result{Usage: models.Usage{InputTokens: 500, OutputTokens: 20}}, err: agent.ErrTooManyIterations}

	status, body := call(t, convApp(db, f), "POST", "/conversations/"+id+"/messages", `{"content":"oi"}`)

	assert.Equal(t, 502, status)
	assert.Equal(t, "AI_ERROR", errCode(body))
	assert.Zero(t, countMsgs(db, id))
	got, err := models.FindConversation(db, id)
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 500, OutputTokens: 20}, got.Usage)
	assert.Equal(t, before.Title, got.Title)
	assert.True(t, got.UpdatedAt.Equal(before.UpdatedAt))
}

type runFunc func() (*agent.Result, error)

func (f runFunc) Run(context.Context, string, []agent.Message, agent.Emit) (*agent.Result, error) { return f() }

// O prazo da pergunta já estourou quando o 502 vai somar o uso.
func TestConversationController_SendMessage_502SomaUsoComContextoCancelado(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := &controllers.ConversationController{DB: db, Agent: runFunc(func() (*agent.Result, error) {
		cancel()
		return &agent.Result{Usage: models.Usage{InputTokens: 9, OutputTokens: 1}}, context.Canceled
	})}
	app := fiber.New()
	app.Post("/conversations/:id/messages", func(c fiber.Ctx) error {
		c.SetContext(ctx)
		return h.SendMessage(c)
	})

	status, _ := call(t, app, "POST", "/conversations/"+id+"/messages", `{"content":"oi"}`)

	assert.Equal(t, 502, status)
	got, err := models.FindConversation(db, id)
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 9, OutputTokens: 1}, got.Usage)
}

func TestConversationController_SendMessage_FalhaAoSomarUsoMantem502(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := runFunc(func() (*agent.Result, error) {
		// a conversa some durante a pergunta: a soma do uso falha
		require.NoError(t, models.DeleteConversation(db, id))
		return &agent.Result{Usage: models.Usage{InputTokens: 1}}, errors.New("boom")
	})

	status, body := call(t, convApp(db, f), "POST", "/conversations/"+id+"/messages", `{"content":"oi"}`)

	assert.Equal(t, 502, status)
	assert.Equal(t, "AI_ERROR", errCode(body))
}
