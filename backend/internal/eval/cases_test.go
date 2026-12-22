package eval_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/eval"
)

func TestLoad_CasosVersionadosSaoValidos(t *testing.T) {
	cases, err := eval.Load()

	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(cases), 20)
	categories := map[string]bool{}
	for _, c := range cases {
		categories[c.Category] = true
	}
	assert.Len(t, categories, 6)
}

func TestParse_LeHistorico(t *testing.T) {
	cases, err := eval.Parse([]byte(`[{"id":"a","category":"c","question":"e o vice?",
		"history":[{"role":"user","content":"quem ganhou?"},{"role":"assistant","content":"FURIA"}],
		"facts":[["navi"]],"tools":["search_matches"]}]`))

	require.NoError(t, err)
	require.Len(t, cases[0].History, 2)
	assert.Equal(t, "assistant", cases[0].History[1].Role)
}

func TestParse_CasoInvalido(t *testing.T) {
	const ok = `{"id":"a","category":"c","question":"q","facts":[["x"]]}`
	tests := map[string]string{
		"json quebrado":        `[`,
		"lista vazia":          `[]`,
		"campo desconhecido":   `[{"id":"a","category":"c","question":"q","facts":[["x"]],"fatos":[]}]`,
		"id repetido":          `[` + ok + `,` + ok + `]`,
		"sem id":               `[{"category":"c","question":"q","facts":[["x"]]}]`,
		"sem categoria":        `[{"id":"a","question":"q","facts":[["x"]]}]`,
		"sem pergunta":         `[{"id":"a","category":"c","facts":[["x"]]}]`,
		"sem fatos":            `[{"id":"a","category":"c","question":"q"}]`,
		"grupo vazio":          `[{"id":"a","category":"c","question":"q","facts":[[]]}]`,
		"alternativa vazia":    `[{"id":"a","category":"c","question":"q","facts":[[" "]]}]`,
		"ferramenta inventada": `[{"id":"a","category":"c","question":"q","facts":[["x"]],"tools":["get_player"]}]`,
		"regex inválida":       `[{"id":"a","category":"c","question":"q","facts":[["x"]],"forbidden":["re:("]}]`,
		"proibido vazio":       `[{"id":"a","category":"c","question":"q","facts":[["x"]],"forbidden":[""]}]`,
		"papel inválido":       `[{"id":"a","category":"c","question":"q","facts":[["x"]],"history":[{"role":"system","content":"x"}]}]`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := eval.Parse([]byte(data))

			assert.Error(t, err)
		})
	}
}
