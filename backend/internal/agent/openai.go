package agent

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type openAIClient struct {
	client openai.Client
	model  string
	// atômicos porque a API usa o mesmo cliente em várias requisições ao mesmo tempo
	inputTokens, outputTokens atomic.Int64
}

// UsageReporter expõe os tokens gastos desde a criação do cliente (usado pelo eval).
type UsageReporter interface{ Usage() (input, output int64) }

func (c *openAIClient) Usage() (input, output int64) {
	return c.inputTokens.Load(), c.outputTokens.Load()
}

// NewOpenAI cria o cliente para um provedor compatível com OpenAI (OpenCode Go).
func NewOpenAI(baseURL, apiKey, model string) LLM {
	return &openAIClient{
		client: openai.NewClient(option.WithBaseURL(baseURL), option.WithAPIKey(apiKey),
			option.WithHeader("User-Agent", "hltv-rag/0.1"), option.WithMaxRetries(1)),
		model: model,
	}
}

func (c *openAIClient) Chat(ctx context.Context, sessionID string, msgs []openai.ChatCompletionMessageParamUnion, tools []openai.ChatCompletionToolUnionParam) (*openai.ChatCompletionMessage, error) {
	resp, err := c.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: c.model, Messages: msgs, Tools: tools,
	}, option.WithHeader("x-opencode-session", sessionID))
	if err != nil {
		// Só status e tipo: o corpo do erro do SDK pode conter dados do provedor.
		var apiErr *openai.Error
		if errors.As(err, &apiErr) {
			return nil, fmt.Errorf("llm: status %d", apiErr.StatusCode)
		}
		return nil, errors.New("llm: falha na chamada")
	}
	c.inputTokens.Add(resp.Usage.PromptTokens)
	c.outputTokens.Add(resp.Usage.CompletionTokens)
	if len(resp.Choices) == 0 {
		return nil, errors.New("llm: resposta sem choices")
	}
	return &resp.Choices[0].Message, nil
}
