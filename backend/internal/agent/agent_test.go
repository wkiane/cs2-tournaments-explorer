package agent_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

// fakeLLM devolve respostas roteirizadas (JSON de message) e guarda o que recebeu.
type fakeLLM struct {
	replies  []string
	err      error
	sessions []string
	history  [][]openai.ChatCompletionMessageParamUnion
	tools    []int
	pieces   []string // pedaços de texto repassados em toda chamada
}

func (f *fakeLLM) Chat(_ context.Context, session string, msgs []openai.ChatCompletionMessageParamUnion, tools []openai.ChatCompletionToolUnionParam, onText func(string)) (*openai.ChatCompletionMessage, models.Usage, error) {
	for _, p := range f.pieces {
		onText(p)
	}
	f.sessions = append(f.sessions, session)
	f.history = append(f.history, append([]openai.ChatCompletionMessageParamUnion(nil), msgs...))
	f.tools = append(f.tools, len(tools))
	if f.err != nil {
		return nil, callUsage, f.err
	}
	i := min(len(f.history)-1, len(f.replies)-1)
	var m openai.ChatCompletionMessage
	if err := json.Unmarshal([]byte(f.replies[i]), &m); err != nil {
		return nil, callUsage, err
	}
	return &m, callUsage, nil
}

// callUsage é o que cada chamada ao fakeLLM "gasta".
var callUsage = models.Usage{InputTokens: 100, OutputTokens: 10}

func toolCall(id, name, args string) string {
	a, _ := json.Marshal(args)
	return `{"role":"assistant","content":"","tool_calls":[{"id":"` + id + `","type":"function","function":{"name":"` + name + `","arguments":` + string(a) + `}}]}`
}

const final = `{"role":"assistant","content":"A final foi A 2x1 B."}`

var ask = []agent.Message{{Role: "user", Content: "quanto foi a final?"}}

func toolResults(msgs []openai.ChatCompletionMessageParamUnion) (out []string) {
	for _, m := range msgs {
		if m.OfTool != nil {
			out = append(out, m.OfTool.Content.OfString.Value)
		}
	}
	return
}

func TestAgentRun_ToolCallDepoisRespostaFinal(t *testing.T) {
	db := testutil.DB(t)
	testutil.SeedCS2(t, db)
	llm := &fakeLLM{replies: []string{toolCall("c1", "search_matches", `{"event":"major","stage":"final"}`), final}}

	res, err := agent.New(llm, db).Run(context.Background(), "sess-1", ask, nil)

	require.NoError(t, err)
	assert.Equal(t, "A final foi A 2x1 B.", res.Reply)
	require.Len(t, res.ToolCalls, 1)
	assert.Equal(t, "search_matches", res.ToolCalls[0].Name)
	assert.JSONEq(t, `{"event":"major","stage":"final"}`, string(res.ToolCalls[0].Input))
	assert.Equal(t, []string{"sess-1", "sess-1"}, llm.sessions)
	assert.Equal(t, []int{4, 4}, llm.tools)
	// 2ª chamada: system + user + assistant(tool_calls) + tool.
	require.Len(t, llm.history[1], 4)
	assert.NotNil(t, llm.history[0][0].OfSystem)
	require.Len(t, toolResults(llm.history[1]), 1)
	assert.Contains(t, toolResults(llm.history[1])[0], `"score":"2x1"`)
}

func TestAgentRun_SemFerramentaDevolveToolCallsVazio(t *testing.T) {
	llm := &fakeLLM{replies: []string{final}}

	res, err := agent.New(llm, testutil.DB(t)).Run(context.Background(), "s", ask, nil)

	require.NoError(t, err)
	assert.NotNil(t, res.ToolCalls)
	assert.Empty(t, res.ToolCalls)
}

func TestAgentRun_ArgumentoInvalidoVoltaComoErroParaOModelo(t *testing.T) {
	db := testutil.DB(t)
	llm := &fakeLLM{replies: []string{toolCall("c1", "get_team", `{`), final}}

	res, err := agent.New(llm, db).Run(context.Background(), "s", ask, nil)

	require.NoError(t, err)
	assert.Equal(t, "A final foi A 2x1 B.", res.Reply)
	require.Len(t, res.ToolCalls, 1)
	assert.JSONEq(t, `{}`, string(res.ToolCalls[0].Input))
	assert.Contains(t, toolResults(llm.history[1])[0], "erro")
}

func TestAgentRun_InputSempreEhObjeto(t *testing.T) {
	for _, args := range []string{`null`, `5`, `"x"`, `[]`, `{`} {
		t.Run(args, func(t *testing.T) {
			llm := &fakeLLM{replies: []string{toolCall("c1", "list_events", args), final}}

			res, err := agent.New(llm, testutil.DB(t)).Run(context.Background(), "s", ask, nil)

			require.NoError(t, err)
			assert.JSONEq(t, `{}`, string(res.ToolCalls[0].Input))
		})
	}
}

func TestAgentRun_UltimaIteracaoSemFerramentasForcaRespostaFinal(t *testing.T) {
	call := toolCall("c1", "list_events", `{}`)
	llm := &fakeLLM{replies: []string{call, call, call, call, final}}

	res, err := agent.New(llm, testutil.DB(t)).Run(context.Background(), "s", ask, nil)

	require.NoError(t, err)
	assert.Equal(t, "A final foi A 2x1 B.", res.Reply)
	assert.Equal(t, []int{4, 4, 4, 4, 0}, llm.tools)
}

func TestAgentRun_RespostaFinalVaziaEhErro(t *testing.T) {
	llm := &fakeLLM{replies: []string{`{"role":"assistant","content":"  \n"}`}}

	_, err := agent.New(llm, testutil.DB(t)).Run(context.Background(), "s", ask, nil)

	assert.Error(t, err)
}

func TestAgentRun_LimiteDe5Iteracoes(t *testing.T) {
	db := testutil.DB(t)
	llm := &fakeLLM{replies: []string{toolCall("c1", "list_events", `{}`)}}

	_, err := agent.New(llm, db).Run(context.Background(), "s", ask, nil)

	assert.ErrorIs(t, err, agent.ErrTooManyIterations)
	assert.Len(t, llm.history, 5)
}

func TestAgentRun_ErroDoLLMPropaga(t *testing.T) {
	llm := &fakeLLM{err: errors.New("boom")}

	_, err := agent.New(llm, testutil.DB(t)).Run(context.Background(), "s", ask, nil)

	assert.ErrorContains(t, err, "boom")
}

func TestAgentRun_SomaTokensDeTodasAsIteracoes(t *testing.T) {
	llm := &fakeLLM{replies: []string{toolCall("c1", "list_events", `{}`), final}}

	res, err := agent.New(llm, testutil.DB(t)).Run(context.Background(), "s", ask, nil)

	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 200, OutputTokens: 20}, res.Usage)
}

func TestAgentRun_DevolveUsoParcialNoErro(t *testing.T) {
	call := toolCall("c1", "list_events", `{}`)
	tests := map[string]struct {
		llm   *fakeLLM
		calls int64
	}{
		"erro do LLM":    {&fakeLLM{err: errors.New("boom")}, 1},
		"resposta vazia": {&fakeLLM{replies: []string{call, `{"role":"assistant","content":""}`}}, 2},
		"limite":         {&fakeLLM{replies: []string{call}}, 5},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			res, err := agent.New(tt.llm, testutil.DB(t)).Run(context.Background(), "s", ask, nil)

			require.Error(t, err)
			require.NotNil(t, res)
			assert.Equal(t, models.Usage{InputTokens: 100 * tt.calls, OutputTokens: 10 * tt.calls}, res.Usage)
		})
	}
}

func TestAgentRun_DuasExecucoesNaoMisturamTokens(t *testing.T) {
	a := agent.New(&fakeLLM{replies: []string{final}}, testutil.DB(t))

	first, err := a.Run(context.Background(), "a", ask, nil)
	require.NoError(t, err)
	second, err := a.Run(context.Background(), "b", ask, nil)
	require.NoError(t, err)

	assert.Equal(t, callUsage, first.Usage)
	assert.Equal(t, callUsage, second.Usage)
}

func TestAgentRun_EmiteToolEDeltaNaOrdem(t *testing.T) {
	var events []string
	db := testutil.DB(t)
	llm := &fakeLLM{pieces: []string{"a", "b"}, replies: []string{toolCall("c1", "list_events", `null`), final}}

	_, err := agent.New(llm, db).Run(context.Background(), "s", ask, func(name string, data any) {
		b, err := json.Marshal(data)
		require.NoError(t, err)
		events = append(events, name+" "+string(b))
		if name == "tool" {
			assert.Len(t, llm.history, 1, "tool sai antes da chamada seguinte")
		}
	})

	require.NoError(t, err)
	assert.Equal(t, []string{
		`delta {"text":"a"}`, `delta {"text":"b"}`,
		`tool {"name":"list_events","input":{}}`,
		`delta {"text":"a"}`, `delta {"text":"b"}`,
	}, events)
}

func TestAgentRun_SemOuvinteIgnoraOsPedacos(t *testing.T) {
	llm := &fakeLLM{pieces: []string{"a"}, replies: []string{toolCall("c1", "list_events", `{}`), final}}

	res, err := agent.New(llm, testutil.DB(t)).Run(context.Background(), "s", ask, nil)

	require.NoError(t, err)
	assert.Equal(t, "A final foi A 2x1 B.", res.Reply)
}
