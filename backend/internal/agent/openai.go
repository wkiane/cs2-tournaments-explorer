package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"github.com/willa/claude_tempplate/backend/internal/models"
)

type openAIClient struct {
	client openai.Client
	model  string
}

// NewOpenAI cria o cliente para um provedor compatível com OpenAI (OpenCode Go).
func NewOpenAI(baseURL, apiKey, model string) LLM {
	return &openAIClient{
		client: openai.NewClient(option.WithBaseURL(baseURL), option.WithAPIKey(apiKey),
			option.WithHeader("User-Agent", "hltv-rag/0.1"), option.WithMaxRetries(1)),
		model: model,
	}
}

func (c *openAIClient) Chat(ctx context.Context, sessionID string, msgs []openai.ChatCompletionMessageParamUnion, tools []openai.ChatCompletionToolUnionParam) (*openai.ChatCompletionMessage, models.Usage, error) {
	resp, err := c.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: c.model, Messages: msgs, Tools: tools,
	}, option.WithHeader("x-opencode-session", sessionID))
	if err != nil {
		// Só status e tipo: o corpo do erro do SDK pode conter dados do provedor.
		var apiErr *openai.Error
		if errors.As(err, &apiErr) {
			return nil, models.Usage{}, fmt.Errorf("llm: status %d", apiErr.StatusCode)
		}
		return nil, models.Usage{}, errors.New("llm: falha na chamada")
	}
	usage := models.Usage{InputTokens: resp.Usage.PromptTokens, OutputTokens: resp.Usage.CompletionTokens}
	if len(resp.Choices) == 0 {
		return nil, usage, errors.New("llm: resposta sem choices")
	}
	return &resp.Choices[0].Message, usage, nil
}
