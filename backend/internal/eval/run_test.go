package eval_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/eval"
	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

// fakeLLM troca o modelo real: o teste não gasta cota e o resultado é sempre o mesmo.
type fakeLLM struct{ sessions []string }

func (f *fakeLLM) Chat(ctx context.Context, session string, msgs []openai.ChatCompletionMessageParamUnion, _ []openai.ChatCompletionToolUnionParam, _ func(string)) (*openai.ChatCompletionMessage, models.Usage, error) {
	usage := models.Usage{InputTokens: 10, OutputTokens: 3}
	f.sessions = append(f.sessions, session)
	question := ""
	for _, m := range msgs {
		if m.OfUser != nil {
			question = m.OfUser.Content.OfString.Value
		}
	}
	reply := `{"role":"assistant","content":"A final foi 3 x 1."}`
	switch {
	case question == "quebra":
		return nil, usage, errors.New("llm: status 500")
	case question == "trava":
		<-ctx.Done()
		return nil, usage, ctx.Err()
	case question == "usa ferramenta" && msgs[len(msgs)-1].OfTool == nil:
		reply = `{"role":"assistant","content":"","tool_calls":[{"id":"1","type":"function","function":{"name":"list_events","arguments":"{}"}}]}`
	}
	var m openai.ChatCompletionMessage
	return &m, usage, json.Unmarshal([]byte(reply), &m)
}

func TestRun_SeparaAcertoFalhaErroEFerramenta(t *testing.T) {
	cases := []eval.Case{
		{ID: "certo", Category: "a", Question: "usa ferramenta", Facts: [][]string{{"3x1"}}, Tools: []string{"list_events"}},
		{ID: "errado", Category: "a", Question: "final?", Facts: [][]string{{"2x0"}}, Tools: []string{"get_team"}},
		{ID: "erro", Category: "b", Question: "quebra", Facts: [][]string{{"x"}}, Tools: []string{"get_team"}},
		{ID: "lento", Category: "b", Question: "trava", Facts: [][]string{{"x"}}},
		{ID: "depois", Category: "b", Question: "final?", Facts: [][]string{{"3x1"}}},
	}
	llm := &fakeLLM{}
	var out bytes.Buffer

	s := eval.Run(context.Background(), agent.New(llm, testutil.DB(t)), cases, 100*time.Millisecond, &out)

	assert.Equal(t, 5, s.Total)
	assert.Equal(t, 2, s.Passed)
	assert.Equal(t, 2, s.Errors)
	assert.Equal(t, 1, s.ToolHits)
	assert.Equal(t, 2, s.ToolTotal, "caso com ERRO não entra na métrica de ferramenta")
	assert.Equal(t, map[string]eval.CategoryScore{"a": {Passed: 1, Total: 2}, "b": {Passed: 1, Total: 3}}, s.Categories)
	assert.Regexp(t, `OK\s+certo`, out.String())
	assert.Regexp(t, `FALHA\s+errado`, out.String())
	assert.Regexp(t, `ERRO\s+erro`, out.String())
	assert.Contains(t, out.String(), "faltou um de")
	assert.Contains(t, out.String(), "A final foi 3 x 1.", "falha mostra a resposta recebida")
	assert.Contains(t, out.String(), "llm: status 500")
	// 6 chamadas ao todo, inclusive as dos casos que deram ERRO
	assert.Equal(t, int64(60), s.InputTokens)
	assert.Equal(t, int64(18), s.OutputTokens)
	require.NotEmpty(t, llm.sessions)
	assert.NotEqual(t, llm.sessions[0], llm.sessions[len(llm.sessions)-1], "uma sessão por caso")
}

func TestRun_EnviaHistoricoAntesDaPergunta(t *testing.T) {
	var got []agent.Message
	r := runnerFunc(func(h []agent.Message) { got = h })
	c := eval.Case{ID: "a", Question: "e o vice?", History: []agent.Message{{Role: "user", Content: "q"}, {Role: "assistant", Content: "r"}}}

	eval.Run(context.Background(), r, []eval.Case{c}, time.Second, &bytes.Buffer{})

	require.Len(t, got, 3)
	assert.Equal(t, agent.Message{Role: "user", Content: "e o vice?"}, got[2])
}

type runnerFunc func([]agent.Message)

func (f runnerFunc) Run(_ context.Context, _ string, h []agent.Message, _ agent.Emit) (*agent.Result, error) {
	f(h)
	return &agent.Result{Reply: "ok"}, nil
}

func TestPrintSummary_TabelaPorModeloECategoria(t *testing.T) {
	var out bytes.Buffer

	eval.PrintSummary(&out, []eval.Summary{{Model: "modelo-x", Total: 4, Passed: 3, Errors: 1, ToolHits: 2, ToolTotal: 3,
		AvgTime: 1500 * time.Millisecond, InputTokens: 1234, OutputTokens: 56,
		Categories: map[string]eval.CategoryScore{"partidas": {Passed: 3, Total: 4}}}})

	for _, want := range []string{"modelo-x", "3/4", "2/3", "1.5s", "1234/56", "partidas"} {
		assert.Contains(t, out.String(), want)
	}
}

// Desistir do loop ou responder vazio é erro do modelo, não da infra.
func TestRun_FalhaDoModeloContaComoFalha(t *testing.T) {
	for _, modelErr := range []error{agent.ErrTooManyIterations, agent.ErrEmptyReply} {
		var out bytes.Buffer
		c := eval.Case{ID: "a", Category: "x", Question: "q", Facts: [][]string{{"x"}}, Tools: []string{"get_team"}}

		s := eval.Run(context.Background(), errRunner{fmt.Errorf("run: %w", modelErr)}, []eval.Case{c}, time.Second, &out)

		assert.Equal(t, 0, s.Errors)
		assert.Equal(t, 0, s.Passed)
		assert.Equal(t, 0, s.ToolTotal)
		assert.Regexp(t, `FALHA\s+a`, out.String())
		assert.Contains(t, out.String(), modelErr.Error())
	}
}

type errRunner struct{ err error }

func (r errRunner) Run(context.Context, string, []agent.Message, agent.Emit) (*agent.Result, error) {
	return nil, r.err
}
