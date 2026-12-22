package agent_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/models"
)

func TestNewOpenAI_EnviaHeadersEModelo(t *testing.T) {
	var got http.Header
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, path = r.Header, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"1","object":"chat.completion","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"oi"}}]}`))
	}))
	defer srv.Close()

	msg, _, err := agent.NewOpenAI(srv.URL+"/v1", "segredo", "m").
		Chat(context.Background(), "sess-9", []openai.ChatCompletionMessageParamUnion{openai.UserMessage("x")}, nil)

	require.NoError(t, err)
	assert.Equal(t, "oi", msg.Content)
	assert.Equal(t, "/v1/chat/completions", path)
	assert.Equal(t, "sess-9", got.Get("x-opencode-session"))
	assert.Equal(t, "hltv-rag/0.1", got.Get("User-Agent"))
	assert.Equal(t, "Bearer segredo", got.Get("Authorization"))
}

func TestNewOpenAI_ErroDoProvedorNaoVazaCorpoNemChave(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"bad key segredo"}}`))
	}))
	defer srv.Close()

	_, _, err := agent.NewOpenAI(srv.URL, "segredo", "m").Chat(context.Background(), "s", nil, nil)

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "segredo")
}

func TestNewOpenAI_DevolveOUsoDeCadaChamada(t *testing.T) {
	const usage = `"usage":{"prompt_tokens":10,"completion_tokens":3,"total_tokens":13}`
	for name, body := range map[string]string{
		"com resposta": `{"choices":[{"message":{"role":"assistant","content":"oi"}}],` + usage + `}`,
		"sem choices":  `{"choices":[],` + usage + `}`,
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			}))
			defer srv.Close()
			llm := agent.NewOpenAI(srv.URL, "k", "m")

			for range 2 { // não acumula no cliente
				_, got, _ := llm.Chat(context.Background(), "s", nil, nil)
				assert.Equal(t, models.Usage{InputTokens: 10, OutputTokens: 3}, got)
			}
		})
	}
}
