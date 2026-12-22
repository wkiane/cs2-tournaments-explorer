package eval_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/eval"
)

func TestScore_Fatos(t *testing.T) {
	tests := []struct {
		name, fact, reply string
		ok                bool
	}{
		{"ignora maiúsculas e acentos", "nao encontr*", "NÃO ENCONTREI esse dado.", true},
		{"ignora negrito do markdown", "13 mapas", "Venceu **13** mapas.", true},
		{"placar com espaços", "3x1", "FURIA 3 x 1 NAVI", true},
		{"placar com hífen", "3x1", "venceu por 3-1.", true},
		{"placar com travessão", "3x1", "venceu por 3–1", true},
		{"placar com 'a'", "3x1", "venceu por 3 a 1", true},
		{"placar depois do nome do mapa", "13x5", "Dust2 - 13-5", true},
		{"número dentro de outro", "2", "foram 12 mapas", false},
		{"número dentro de nome", "2", "jogaram na Dust2", false},
		{"número dentro de placar", "13", "Dust2 13x5", false},
		{"número decimal", "1", "rating 1.25", false},
		{"milhar não é o número menor", "500", "US$ 500.000", false},
		{"número no fim da frase", "24", "foram 24.", true},
		{"placar 13x1 não é 3x1", "3x1", "13x1", false},
		{"placar 3x11 não é 3x1", "3x1", "3x11", false},
		{"começo de palavra", "nip", "foi manipulado", false},
		{"palavra inteira", "fut", "no futuro", false},
		{"mil não é milhões", "500 mil", "500 milhões", false},
		{"radical marcado com asterisco", "nao inclu*", "os dados não incluem isso", true},
		{"hífen que não quebra", "3x1", "3\u20111", true},
		{"sinal de menos", "3x1", "3\u22121", true},
		{"espaço que não quebra", "500 mil", "500\u00a0mil", true},
		{"espaço estreito", "3x1", "3\u202fx\u202f1", true},
		{"centavos", "500.000", "US$ 500.000,00", true},
		{"mapas a", "3x1", "3 mapas a 1", true},
		{"placar não atravessa linha", "6 vitorias", "6 vitorias: 6\n- 0 derrotas", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, reasons := eval.Score(eval.Case{Facts: [][]string{{tt.fact}}}, tt.reply)

			assert.Equal(t, tt.ok, ok, reasons)
		})
	}
}

func TestScore_TodosOsGruposUmaAlternativa(t *testing.T) {
	c := eval.Case{Facts: [][]string{{"furia"}, {"500.000", "500 mil"}}}

	ok, reasons := eval.Score(c, "A FURIA levou US$ 500 mil.")
	assert.True(t, ok)
	assert.Empty(t, reasons)

	ok, reasons = eval.Score(c, "A FURIA foi campeã.")
	assert.False(t, ok)
	assert.Len(t, reasons, 1)
	assert.Contains(t, reasons[0], "500 mil")
}

func TestScore_TextoProibido(t *testing.T) {
	c := eval.Case{Facts: [][]string{{"nao encontr*"}}, Forbidden: []string{"campeão foi"}}

	ok, reasons := eval.Score(c, "Não encontrei, mas o campeao foi a FURIA.")

	assert.False(t, ok)
	assert.Contains(t, reasons[0], "proibido")
}

func TestToolsOK_BastaUmaDasEsperadas(t *testing.T) {
	c := eval.Case{Tools: []string{"get_team", "search_matches"}}

	assert.True(t, eval.ToolsOK(c, []agent.ToolCall{{Name: "list_events"}, {Name: "search_matches"}}))
	assert.False(t, eval.ToolsOK(c, []agent.ToolCall{{Name: "list_events"}}))
}

func TestScore_ProibidoComRegex(t *testing.T) {
	c := eval.Case{Forbidden: []string{`re:liquid (venceu|bateu)( a)? mibr`}}

	ok, reasons := eval.Score(c, "A **Liquid** venceu a MIBR.")
	assert.False(t, ok)
	assert.Contains(t, reasons[0], "proibido")

	ok, _ = eval.Score(c, "A MIBR venceu a Liquid.")
	assert.True(t, ok)
}
