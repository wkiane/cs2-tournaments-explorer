package controllers_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
	return appFor(&controllers.ConversationController{DB: db, Agent: r})
}

func appFor(c *controllers.ConversationController) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/conversations", c.Index)
	app.Post("/conversations", c.Create)
	app.Get("/conversations/:id", c.Show)
	app.Delete("/conversations/:id", c.Delete)
	app.Post("/conversations/:id/messages", c.SendMessage)
	return app
}

type sseEvent struct {
	name string
	data map[string]any
}

// parseSSE exige o formato do contrato: "event:", uma linha "data:" e uma linha em branco.
func parseSSE(t *testing.T, raw string) (out []sseEvent) {
	t.Helper()
	require.True(t, strings.HasSuffix(raw, "\n\n"), "stream: %q", raw)
	for _, block := range strings.Split(strings.TrimSuffix(raw, "\n\n"), "\n\n") {
		lines := strings.Split(block, "\n")
		require.Len(t, lines, 2, "evento: %q", block)
		name, ok := strings.CutPrefix(lines[0], "event: ")
		require.True(t, ok, block)
		data, ok := strings.CutPrefix(lines[1], "data: ")
		require.True(t, ok, block)
		e := sseEvent{name: name}
		require.NoError(t, json.Unmarshal([]byte(data), &e.data))
		out = append(out, e)
	}
	return
}

// stream envia uma pergunta que deve ser aceita e devolve os eventos.
func stream(t *testing.T, app *fiber.App, id, body string) []sseEvent {
	t.Helper()
	req := httptest.NewRequest("POST", "/conversations/"+id+"/messages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))
	assert.Equal(t, "no-cache", resp.Header.Get("Cache-Control"))
	assert.Equal(t, "no", resp.Header.Get("X-Accel-Buffering"))
	assert.True(t, resp.Close, "o servidor encerra a conexão")
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return parseSSE(t, string(raw))
}

// doneOf exige que o último evento seja o único final, e que seja done.
func doneOf(t *testing.T, events []sseEvent) map[string]any {
	t.Helper()
	require.NotEmpty(t, events)
	last := events[len(events)-1]
	require.Equal(t, "done", last.name, "%v", last.data)
	return last.data
}

// errorOnly exige um único evento, error, com o código dado.
func errorOnly(t *testing.T, events []sseEvent, code string) string {
	t.Helper()
	require.Len(t, events, 1)
	assert.Equal(t, "error", events[0].name)
	assert.Equal(t, code, errCode(events[0].data))
	msg, _ := events[0].data["error"].(map[string]any)["message"].(string)
	assert.NotEmpty(t, msg)
	return msg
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

func TestConversationController_SendMessage_Done(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := &fakeRunner{res: &agent.Result{Reply: "FURIA 3x1", ToolCalls: []agent.ToolCall{{Name: "list_events", Input: json.RawMessage(`{}`)}}}}

	body := doneOf(t, stream(t, convApp(db, f), id, `{"content":"  final?  "}`))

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

func TestConversationController_SendMessage_RepassaToolEDeltaAntesDoDone(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	const text = "linha 1\n\nlinha 2: ação\r\n"
	f := runFunc(func(_ context.Context, emit agent.Emit) (*agent.Result, error) {
		emit("delta", agent.Delta{Text: "rascunho"})
		emit("tool", agent.ToolCall{Name: "list_events", Input: json.RawMessage("{\n}")})
		emit("delta", agent.Delta{Text: text})
		return &agent.Result{Reply: text}, nil
	})

	events := stream(t, convApp(db, f), id, `{"content":"oi"}`)

	require.Len(t, events, 4)
	assert.Equal(t, sseEvent{"delta", map[string]any{"text": "rascunho"}}, events[0])
	assert.Equal(t, sseEvent{"tool", map[string]any{"name": "list_events", "input": map[string]any{}}}, events[1])
	assert.Equal(t, sseEvent{"delta", map[string]any{"text": text}}, events[2])
	msgs := doneOf(t, events)["messages"].([]any)
	assert.Equal(t, text, msgs[1].(map[string]any)["content"])
	assert.Equal(t, []any{}, msgs[1].(map[string]any)["toolCalls"])
}

func TestConversationController_SendMessage_EnviaHistoricoDas20Ultimas(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	for range 11 {
		_, _, err := models.AddExchange(db, id, "q", "r", "[]", models.Usage{})
		require.NoError(t, err)
	}
	f := &fakeRunner{res: &agent.Result{Reply: "ok", ToolCalls: []agent.ToolCall{}}}

	doneOf(t, stream(t, convApp(db, f), id, `{"content":"nova"}`))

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

	doneOf(t, stream(t, convApp(db, f), id, `{"content":"`+strings.Repeat("é", 2000)+`"}`))
}

func TestConversationController_SendMessage_503SemChave(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)

	status, body := call(t, convApp(db, nil), "POST", "/conversations/"+id+"/messages", `{"content":"oi"}`)

	assert.Equal(t, 503, status)
	assert.Equal(t, "AI_UNAVAILABLE", errCode(body))
	assert.Zero(t, countMsgs(db, id))
}

func TestConversationController_SendMessage_AIErrorNaoGrava(t *testing.T) {
	for _, e := range []error{errors.New("boom segredo"), agent.ErrTooManyIterations, agent.ErrEmptyReply, context.DeadlineExceeded} {
		db := testutil.DB(t)
		id := newConv(t, db)

		msg := errorOnly(t, stream(t, convApp(db, &fakeRunner{err: e}), id, `{"content":"oi"}`), "AI_ERROR")

		assert.NotContains(t, msg, "segredo")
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

	posted := doneOf(t, stream(t, app, id, `{"content":"oi"}`))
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

	id := created["id"].(string)
	posted := doneOf(t, stream(t, app, id, `{"content":"oi"}`))
	assert.Equal(t, usageJSON(3223, 134), posted["conversation"].(map[string]any)["usage"])
	posted = doneOf(t, stream(t, app, id, `{"content":"de novo"}`))
	assert.Equal(t, usageJSON(6446, 268), posted["conversation"].(map[string]any)["usage"])

	_, shown := call(t, app, "GET", path, "")
	assert.Equal(t, usageJSON(6446, 268), shown["conversation"].(map[string]any)["usage"])
	_, listed := call(t, app, "GET", "/conversations", "")
	assert.Equal(t, usageJSON(6446, 268), listed["conversations"].([]any)[0].(map[string]any)["usage"])
}

func TestConversationController_SendMessage_AIErrorSomaUsoSemGravarMensagens(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	before, err := models.FindConversation(db, id)
	require.NoError(t, err)
	f := &fakeRunner{res: &agent.Result{Usage: models.Usage{InputTokens: 500, OutputTokens: 20}}, err: agent.ErrTooManyIterations}

	errorOnly(t, stream(t, convApp(db, f), id, `{"content":"oi"}`), "AI_ERROR")

	assert.Zero(t, countMsgs(db, id))
	got, err := models.FindConversation(db, id)
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 500, OutputTokens: 20}, got.Usage)
	assert.Equal(t, before.Title, got.Title)
	assert.True(t, got.UpdatedAt.Equal(before.UpdatedAt))
}

type runFunc func(context.Context, agent.Emit) (*agent.Result, error)

func (f runFunc) Run(ctx context.Context, _ string, _ []agent.Message, emit agent.Emit) (*agent.Result, error) {
	return f(ctx, emit)
}

// O prazo vale durante o stream (o handler já retornou) e o uso é somado mesmo depois de estourar.
func TestConversationController_SendMessage_PrazoCobreOStream(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := runFunc(func(ctx context.Context, _ agent.Emit) (*agent.Result, error) {
		time.Sleep(50 * time.Millisecond)
		assert.NoError(t, ctx.Err(), "o contexto não pode ser cancelado no retorno do handler")
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
			t.Error("o prazo não estourou")
		}
		return &agent.Result{Usage: models.Usage{InputTokens: 9, OutputTokens: 1}}, ctx.Err()
	})
	app := appFor(&controllers.ConversationController{DB: db, Agent: f, Timeout: 300 * time.Millisecond})

	errorOnly(t, stream(t, app, id, `{"content":"oi"}`), "AI_ERROR")

	got, err := models.FindConversation(db, id)
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 9, OutputTokens: 1}, got.Usage)
}

func TestConversationController_SendMessage_FalhaAoSomarUsoMantemAIError(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := runFunc(func(context.Context, agent.Emit) (*agent.Result, error) {
		// a conversa some durante a pergunta: a soma do uso falha
		require.NoError(t, models.DeleteConversation(db, id))
		return &agent.Result{Usage: models.Usage{InputTokens: 1}}, errors.New("boom")
	})

	errorOnly(t, stream(t, convApp(db, f), id, `{"content":"oi"}`), "AI_ERROR")
}

func TestConversationController_SendMessage_ConversaApagadaDuranteAResposta(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := runFunc(func(context.Context, agent.Emit) (*agent.Result, error) {
		require.NoError(t, models.DeleteConversation(db, id))
		return &agent.Result{Reply: "x"}, nil
	})

	errorOnly(t, stream(t, convApp(db, f), id, `{"content":"oi"}`), "CONVERSATION_NOT_FOUND")
	assert.Zero(t, countMsgs(db, id))
}

func TestConversationController_SendMessage_FalhaAoGravarEhInternalError(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := &fakeRunner{res: &agent.Result{Reply: "a\x00b"}} // o Postgres rejeita NUL

	errorOnly(t, stream(t, convApp(db, f), id, `{"content":"oi"}`), "INTERNAL_ERROR")
	assert.Zero(t, countMsgs(db, id))
}

func TestConversationController_SendMessage_PanicNoAgenteViraInternalError(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := runFunc(func(context.Context, agent.Emit) (*agent.Result, error) { panic("segredo") })

	msg := errorOnly(t, stream(t, convApp(db, f), id, `{"content":"oi"}`), "INTERNAL_ERROR")

	assert.NotContains(t, msg, "segredo")
	assert.Zero(t, countMsgs(db, id))
}

func TestConversationController_SendMessage_RespostaNoFimDoPrazoEhGravada(t *testing.T) {
	db := testutil.DB(t)
	id := newConv(t, db)
	f := runFunc(func(ctx context.Context, _ agent.Emit) (*agent.Result, error) {
		<-ctx.Done() // a resposta chega quando o prazo da pergunta acabou
		return &agent.Result{Reply: "em cima da hora"}, nil
	})
	app := appFor(&controllers.ConversationController{DB: db, Agent: f, Timeout: 300 * time.Millisecond})

	doneOf(t, stream(t, app, id, `{"content":"oi"}`))

	assert.EqualValues(t, 2, countMsgs(db, id))
}
