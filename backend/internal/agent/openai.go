package agent

import (
	"context"
	"errors"
	"fmt"
	"slices"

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

func (c *openAIClient) Chat(ctx context.Context, sessionID string, msgs []openai.ChatCompletionMessageParamUnion, tools []openai.ChatCompletionToolUnionParam, onText func(string)) (*openai.ChatCompletionMessage, models.Usage, error) {
	stream := c.client.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
		Model: c.model, Messages: msgs, Tools: tools,
		StreamOptions: openai.ChatCompletionStreamOptionsParam{IncludeUsage: openai.Bool(true)},
	}, option.WithHeader("x-opencode-session", sessionID))
	defer stream.Close()
	stream.WithEventsMode() // sem isso o SDK trata "error":null como erro; checamos abaixo

	var acc openai.ChatCompletionAccumulator
	var usage models.Usage
	finished := false // guardado aqui: um chunk posterior zera o FinishReason do acumulador
	for stream.Next() {
		chunk := stream.Current()
		// O último valor vale: somar contaria em dobro quem manda o total parcial a cada chunk.
		if u := chunk.Usage; u.PromptTokens > 0 || u.CompletionTokens > 0 {
			usage = models.Usage{InputTokens: u.PromptTokens, OutputTokens: u.CompletionTokens}
		}
		if e := chunk.JSON.ExtraFields["error"].Raw(); e != "" && e != "null" {
			return nil, usage, errors.New("llm: erro no stream")
		}
		// Chunk só de uso fica fora do acumulador, que rejeita id diferente.
		if len(chunk.Choices) == 0 {
			continue
		}
		chunk.ID = "" // não usamos, e o acumulador rejeita chunk com id diferente
		if !acc.AddChunk(chunk) {
			return nil, usage, errors.New("llm: stream inválido")
		}
		for _, ch := range chunk.Choices {
			if ch.Index != 0 {
				continue
			}
			finished = finished || ch.FinishReason != ""
			if ch.Delta.Content != "" && onText != nil {
				onText(ch.Delta.Content)
			}
		}
	}
	if err := stream.Err(); err != nil {
		// Só status: o corpo do erro do SDK pode conter dados do provedor.
		var apiErr *openai.Error
		if errors.As(err, &apiErr) {
			return nil, usage, fmt.Errorf("llm: status %d", apiErr.StatusCode)
		}
		return nil, usage, errors.New("llm: falha na chamada")
	}
	// Sem finish_reason o stream foi cortado: o texto está pela metade.
	if !finished {
		return nil, usage, errors.New("llm: resposta incompleta")
	}
	msg := &acc.Choices[0].Message
	// Sem nome é sobra do acumulador (index que não começa em 0).
	msg.ToolCalls = slices.DeleteFunc(msg.ToolCalls, func(tc openai.ChatCompletionMessageToolCallUnion) bool { return tc.Function.Name == "" })
	for i := range msg.ToolCalls {
		if msg.ToolCalls[i].Type == "" {
			msg.ToolCalls[i].Type = "function" // ToParam descarta tool call sem tipo
		}
	}
	return msg, usage, nil
}
