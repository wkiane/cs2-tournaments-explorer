package agent_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

const (
	stopChunk  = `{"id":"1","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`
	usageChunk = `{"id":"1","choices":[],"usage":{"prompt_tokens":10,"completion_tokens":3,"total_tokens":13}}`
	done       = `[DONE]`
)

func textChunk(s string) string {
	b, _ := json.Marshal(s)
	return `{"id":"1","choices":[{"index":0,"delta":{"role":"assistant","content":` + string(b) + `}}]}`
}

// sseServer é um provedor falso: responde cada data como um evento do stream e fecha.
func sseServer(t *testing.T, data ...string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, d := range data {
			fmt.Fprintf(w, "data: %s\n\n", d)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func chat(url string, onText func(string)) (*openai.ChatCompletionMessage, models.Usage, error) {
	return agent.NewOpenAI(url, "segredo", "m").Chat(context.Background(), "s",
		[]openai.ChatCompletionMessageParamUnion{openai.UserMessage("x")}, nil, onText)
}

func TestNewOpenAI_PedeStreamComUsoEEnviaHeaders(t *testing.T) {
	var got http.Header
	var path string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, path = r.Header, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: %s\n\ndata: %s\n\ndata: %s\n\n", textChunk("oi"), stopChunk, done)
	}))
	defer srv.Close()

	msg, _, err := chat(srv.URL+"/v1", nil)

	require.NoError(t, err)
	assert.Equal(t, "oi", msg.Content)
	assert.Equal(t, "/v1/chat/completions", path)
	assert.Equal(t, "s", got.Get("x-opencode-session"))
	assert.Equal(t, "hltv-rag/0.1", got.Get("User-Agent"))
	assert.Equal(t, "Bearer segredo", got.Get("Authorization"))
	assert.Equal(t, true, body["stream"])
	assert.Equal(t, map[string]any{"include_usage": true}, body["stream_options"])
}

func TestNewOpenAI_JuntaERepassaCadaPedacoDeTexto(t *testing.T) {
	url := sseServer(t, textChunk("A final\n"), textChunk("foi é"), stopChunk, usageChunk, done)
	var pieces []string

	msg, usage, err := chat(url, func(s string) { pieces = append(pieces, s) })

	require.NoError(t, err)
	assert.Equal(t, []string{"A final\n", "foi é"}, pieces)
	assert.Equal(t, "A final\nfoi é", msg.Content)
	assert.Equal(t, models.Usage{InputTokens: 10, OutputTokens: 3}, usage)
}

func TestNewOpenAI_JuntaArgumentosDeToolCallDivididos(t *testing.T) {
	url := sseServer(t,
		// sem "type": há provedor que omite, e sem ele a tool call sumiria do histórico
		`{"id":"1","choices":[{"index":0,"delta":{"role":"assistant","tool_calls":[{"index":0,"id":"c1","function":{"name":"get_team","arguments":""}}]}}]}`,
		`{"id":"1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"slug\":"}}]}}]}`,
		`{"id":"1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"furia\"}"}}]}}]}`,
		`{"id":"1","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`, done)

	msg, _, err := chat(url, nil)

	require.NoError(t, err)
	require.Len(t, msg.ToolCalls, 1)
	assert.Equal(t, "c1", msg.ToolCalls[0].ID)
	assert.Equal(t, "get_team", msg.ToolCalls[0].Function.Name)
	assert.JSONEq(t, `{"slug":"furia"}`, msg.ToolCalls[0].Function.Arguments)
	back, err := json.Marshal(msg.ToParam())
	require.NoError(t, err)
	assert.JSONEq(t, `{"role":"assistant","tool_calls":[{"id":"c1","type":"function","function":{"name":"get_team","arguments":"{\"slug\":\"furia\"}"}}]}`, string(back))
}

func TestNewOpenAI_UsoDeCadaChamadaNaoAcumula(t *testing.T) {
	// há provedor que manda o chunk de uso com outro id
	url := sseServer(t, textChunk("oi"), stopChunk,
		`{"id":"","choices":[],"usage":{"prompt_tokens":10,"completion_tokens":3}}`, done)
	llm := agent.NewOpenAI(url, "k", "m")

	for range 2 {
		_, got, err := llm.Chat(context.Background(), "s", nil, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, models.Usage{InputTokens: 10, OutputTokens: 3}, got)
	}
}

func TestNewOpenAI_SemUsoContaZero(t *testing.T) {
	msg, usage, err := chat(sseServer(t, textChunk("oi"), stopChunk, done), nil)

	require.NoError(t, err)
	assert.Equal(t, "oi", msg.Content)
	assert.Zero(t, usage)
}

func TestNewOpenAI_StreamCortadoEhErro(t *testing.T) {
	for name, data := range map[string][]string{
		"sem finish_reason":       {textChunk("A fin")},
		"DONE sem finish_reason":  {textChunk("A fin"), done},
		"vazio":                   {},
		"erro no meio do stream":  {textChunk("A fin"), `{"error":{"message":"segredo"}}`},
		"json quebrado no stream": {textChunk("A fin"), `{segredo`},
	} {
		t.Run(name, func(t *testing.T) {
			msg, _, err := chat(sseServer(t, data...), nil)

			require.Error(t, err)
			assert.Nil(t, msg)
			assert.NotContains(t, err.Error(), "segredo")
		})
	}
}

func TestNewOpenAI_DevolveOUsoQueVeioAntesDoErro(t *testing.T) {
	_, usage, err := chat(sseServer(t, textChunk("A"), usageChunk), nil)

	require.Error(t, err)
	assert.Equal(t, models.Usage{InputTokens: 10, OutputTokens: 3}, usage)
}

func TestNewOpenAI_ErroDoProvedorNaoVazaCorpoNemChave(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"bad key segredo"}}`))
	}))
	defer srv.Close()

	_, _, err := chat(srv.URL, nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
	assert.NotContains(t, err.Error(), "segredo")
}

func TestNewOpenAI_ChunkDepoisDoFinishReasonNaoDerrubaAResposta(t *testing.T) {
	url := sseServer(t, textChunk("oi"), stopChunk,
		`{"id":"1","choices":[{"index":0,"delta":{"content":""},"finish_reason":null}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`, done)

	msg, usage, err := chat(url, nil)

	require.NoError(t, err)
	assert.Equal(t, "oi", msg.Content)
	assert.Equal(t, models.Usage{InputTokens: 10, OutputTokens: 3}, usage)
}

func TestNewOpenAI_IDDiferenteEntreChunksEhIgnorado(t *testing.T) {
	url := sseServer(t, textChunk("oi"), `{"id":"","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`, done)

	msg, _, err := chat(url, nil)

	require.NoError(t, err)
	assert.Equal(t, "oi", msg.Content)
}

// index começando em 1 faz o acumulador criar uma chamada vazia na posição 0.
func TestNewOpenAI_DescartaToolCallSemNome(t *testing.T) {
	url := sseServer(t,
		`{"id":"1","choices":[{"index":0,"delta":{"tool_calls":[{"index":1,"id":"c1","type":"function","function":{"name":"list_events","arguments":"{}"}}]}}]}`,
		`{"id":"1","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`, done)

	msg, _, err := chat(url, nil)

	require.NoError(t, err)
	require.Len(t, msg.ToolCalls, 1)
	assert.Equal(t, "c1", msg.ToolCalls[0].ID)
}

func TestNewOpenAI_SoToolCallSemNomeEhRespostaVazia(t *testing.T) {
	url := sseServer(t,
		`{"id":"1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{}"}}]}}]}`,
		`{"id":"1","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`, done)

	_, err := agent.New(agent.NewOpenAI(url, "k", "m"), testutil.DB(t)).Run(context.Background(), "s", ask, nil)

	assert.ErrorIs(t, err, agent.ErrEmptyReply)
}

func TestNewOpenAI_ErrorNullNoChunkNaoEhErro(t *testing.T) {
	url := sseServer(t, `{"id":"1","error":null,"choices":[{"index":0,"delta":{"content":"oi"},"finish_reason":"stop"}]}`, done)

	msg, _, err := chat(url, nil)

	require.NoError(t, err)
	assert.Equal(t, "oi", msg.Content)
}

// Mesmo com finish_reason antes, um erro informado pelo provedor não passa como resposta.
func TestNewOpenAI_ErroNoStreamDepoisDoFimContinuaSendoErro(t *testing.T) {
	_, _, err := chat(sseServer(t, textChunk("oi"), stopChunk, `{"error":"segredo"}`, done), nil)

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "segredo")
}
