package agent_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/agent"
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

	msg, err := agent.NewOpenAI(srv.URL+"/v1", "segredo", "m").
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

	_, err := agent.NewOpenAI(srv.URL, "segredo", "m").Chat(context.Background(), "s", nil, nil)

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "segredo")
}

func TestNewOpenAI_AcumulaTokensComChamadasConcorrentes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"oi"}}],"usage":{"prompt_tokens":10,"completion_tokens":3,"total_tokens":13}}`))
	}))
	defer srv.Close()
	llm := agent.NewOpenAI(srv.URL, "k", "m")
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			_, err := llm.Chat(context.Background(), "s", nil, nil)
			assert.NoError(t, err)
		})
	}
	wg.Wait()

	in, out := llm.(agent.UsageReporter).Usage()

	assert.Equal(t, int64(50), in)
	assert.Equal(t, int64(15), out)
}
