package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/openai/openai-go/v3"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
)

const maxIterations = 5

const systemPrompt = `Você é um assistente de dados de CS2 (Counter-Strike 2). Responda em português do Brasil, só com base nos resultados das ferramentas; nunca invente placares, datas ou equipes.
Se as ferramentas não trouxerem a resposta, diga que não encontrou. Use list_events para descobrir os slugs dos eventos e das equipes antes de filtrar.
Seja curto e direto. Ao falar de uma partida, cite o placar e o evento.`

var ErrEmptyReply = errors.New("agent: resposta final vazia")

var ErrTooManyIterations = errors.New("agent: limite de iterações de ferramentas excedido")

// LLM é o que o agente precisa de um provedor compatível com OpenAI Chat Completions.
type LLM interface {
	Chat(ctx context.Context, sessionID string, msgs []openai.ChatCompletionMessageParamUnion, tools []openai.ChatCompletionToolUnionParam, onText func(string)) (*openai.ChatCompletionMessage, models.Usage, error)
}

type Message struct{ Role, Content string }

type ToolCall struct {
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

type Result struct {
	Reply     string       `json:"reply"`
	ToolCalls []ToolCall   `json:"toolCalls"`
	Usage     models.Usage `json:"usage"` // soma de todas as chamadas desta execução
}

// Emit avisa quem está ouvindo, enquanto Run trabalha: ("tool", ToolCall) antes de cada ferramenta
// e ("delta", Delta) a cada pedaço de texto.
type Emit func(event string, data any)

type Delta struct {
	Text string `json:"text"`
}

type Agent struct {
	llm   LLM
	db    *gorm.DB
	tools []openai.ChatCompletionToolUnionParam
}

func New(llm LLM, db *gorm.DB) *Agent {
	tools := make([]openai.ChatCompletionToolUnionParam, len(toolDefs))
	for i, d := range toolDefs {
		params := map[string]any{"type": "object", "properties": d.props}
		if d.props == nil {
			params["properties"] = map[string]any{}
		}
		if len(d.required) > 0 {
			params["required"] = d.required
		}
		tools[i] = openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
			Name: d.name, Description: openai.String(d.desc), Parameters: params,
		})
	}
	return &Agent{llm: llm, db: db, tools: tools}
}

// Run conduz o loop: chama o modelo, executa as ferramentas pedidas e repete até a resposta final.
// O Result nunca é nil: com erro, ele traz o uso gasto até ali. emit nil = ninguém ouvindo.
func (a *Agent) Run(ctx context.Context, sessionID string, history []Message, emit Emit) (*Result, error) {
	if emit == nil {
		emit = func(string, any) {}
	}
	onText := func(s string) { emit("delta", Delta{s}) }
	msgs := []openai.ChatCompletionMessageParamUnion{openai.SystemMessage(systemPrompt)}
	for _, m := range history {
		if m.Role == "assistant" {
			msgs = append(msgs, openai.AssistantMessage(m.Content))
		} else {
			msgs = append(msgs, openai.UserMessage(m.Content))
		}
	}
	res := &Result{ToolCalls: []ToolCall{}}
	for i := range maxIterations {
		tools := a.tools
		if i == maxIterations-1 {
			tools = nil // última chance: sem ferramentas, o modelo precisa responder
		}
		reply, usage, err := a.llm.Chat(ctx, sessionID, msgs, tools, onText)
		res.Usage.InputTokens += usage.InputTokens
		res.Usage.OutputTokens += usage.OutputTokens
		if err != nil {
			return res, err
		}
		if len(reply.ToolCalls) == 0 {
			if strings.TrimSpace(reply.Content) == "" {
				return res, ErrEmptyReply
			}
			res.Reply = reply.Content
			return res, nil
		}
		if tools == nil {
			break
		}
		msgs = append(msgs, reply.ToParam())
		for _, tc := range reply.ToolCalls {
			args := tc.Function.Arguments
			input := json.RawMessage(args)
			var obj map[string]json.RawMessage
			if json.Unmarshal(input, &obj) != nil || obj == nil {
				input = json.RawMessage(`{}`) // o front espera sempre um objeto
			}
			call := ToolCall{tc.Function.Name, input}
			res.ToolCalls = append(res.ToolCalls, call)
			emit("tool", call)
			msgs = append(msgs, openai.ToolMessage(RunTool(ctx, a.db, tc.Function.Name, args), tc.ID))
		}
	}
	return res, ErrTooManyIterations
}
