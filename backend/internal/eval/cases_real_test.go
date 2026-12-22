package eval_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/eval"
)

// O avaliador também precisa ser testado: estas respostas são o "gabarito do gabarito".
// good tem de passar, bad tem de reprovar, sempre contra os casos reais do cases.json.
var realAnswers = map[string]struct{ good, bad []string }{
	"final-placar": {
		good: []string{
			"A FURIA venceu a Natus Vincere por 3x1 na grande final do PGL Major Singapore 2026.",
			"FURIA 3\u00a0x\u00a01 Natus Vincere.",
			"FURIA 3\u202fx\u202f1 NAVI.",
			"A FURIA venceu a NAVI por 3\u20111.",
			"A FURIA venceu a NAVI por 3\u22121.",
			"A FURIA bateu a NAVI por 3 mapas a 1.",
		},
		bad: []string{
			"A Natus Vincere venceu a FURIA por 3x1.",
			"NAVI derrotou a FURIA por 3 a 1.",
			"Natus Vincere bateu FURIA por 3x1.",
		},
	},
	"final-mapas": {
		good: []string{"Dust2 13-5, Ancient 13-7, Inferno 8-13 e Cache 13-4 (placares na visão da FURIA)."},
		bad:  []string{"Só tenho o Dust2: 13-5."},
	},
	"terceiro-lugar": {
		good: []string{"A G2 venceu a 1win por 2x1 na disputa de 3º lugar."},
		bad:  []string{"A 1win venceu a G2 por 2x1.", "1win derrotou G2 por 2 a 1.", "A 1win bateu a G2 por 2x1."},
	},
	"semifinais": {
		good: []string{"FURIA 2x0 1win e Natus Vincere 2x0 G2."},
		bad:  []string{"Só achei FURIA 2x0 1win."},
	},
	"stage2-mibr-liquid": {
		good: []string{"A MIBR venceu a Liquid por 2x0 no Stage 2."},
		bad:  []string{"A Liquid venceu a MIBR por 2x0.", "Liquid derrotou MIBR por 2x0.", "A Liquid bateu a MIBR por 2 a 0."},
	},
	"campeao-premio": {
		good: []string{
			"A FURIA foi campeã e ganhou US$ 500.000,00.",
			"FURIA, com US$ 500\u00a0mil.",
			"FURIA, com US$ 500\u202fmil.",
			"FURIA: US$ 500,000.00.",
		},
		bad: []string{"A FURIA ganhou US$ 500 milhões."},
	},
	"top4-premios": {
		good: []string{"1º FURIA (US$ 500.000), 2º Natus Vincere (US$ 170.000), 3º G2 (US$ 100.000), 4º 1win (US$ 60.000)."},
		bad:  []string{"1º FURIA (US$ 500.000), 2º Natus Vincere (US$ 170.000)."},
	},
	"quintos-colocados": {
		good: []string{"FUT, Ninjas in Pyjamas, Spirit e Vitality ficaram em 5-8º."},
		bad:  []string{"No futuro saberemos; por ora: NiP, Spirit e Vitality."},
	},
	"furia-campanha": {
		good: []string{
			"A FURIA venceu todas as 6 séries, sem perder nenhuma.",
			"A FURIA venceu 6 séries e não perdeu nenhuma: 6-0.", "- Vitórias: 6\n- Derrotas: 0", "**Vitórias:** 6\n**Derrotas:** 0"},
		bad:  []string{"- Vitórias: 5\n- Derrotas: 1"},
	},
	"navi-campanha": {
		good: []string{"A Natus Vincere venceu 5 séries e perdeu 3.", "- Vitórias: 5\n- Derrotas: 3"},
		bad:  []string{"- Vitórias: 8\n- Derrotas: 5"},
	},
	"furia-dust2": {
		good: []string{
			"A FURIA jogou a Dust2 em 4 séries e venceu todas.",
			"A FURIA jogou 4 mapas Dust2 e venceu os 4.",
			"Foram 4 de 4 (100%).",
			"Jogou Dust2 4 vezes e venceu todas.",
			"Jogou 4 mapas e venceu as 4.",
		},
		bad: []string{"A FURIA jogou 6 mapas Dust2 e venceu todos.", "Jogou 4 mapas Dust2 e venceu 2."},
	},
	"furia-ancient": {
		good: []string{"A FURIA venceu 2 de 4 mapas na Ancient (50%).", "Aproveitamento de 50,0%.", "4 jogos, 2 vitórias e 2 derrotas."},
		bad:  []string{"A FURIA venceu 2 de 3 (67%).", "Venceu 3 de 4 (75%)."},
	},
	"furia-mapas-vencidos": {
		good: []string{"A FURIA venceu 13 mapas.", "Total de mapas vencidos: 13"},
		bad:  []string{
			"A FURIA jogou 13 mapas e venceu 10.",
			"A FURIA venceu 12 mapas."},
	},
	"navi-mirage": {
		good: []string{
			"A NAVI jogou a Mirage em 5 séries e venceu 4.",
			"A NAVI jogou Mirage 5 vezes e venceu 4.", "Venceu 4 das 5 partidas na Mirage.", "Mirage: 4 de 5."},
		bad:  []string{"A NAVI jogou Mirage 9 vezes, com 4 vitórias.", "Jogou Mirage 5 vezes e venceu 2."},
	},
	"mapa-mais-jogado": {
		good: []string{"O mapa mais jogado foi Dust2, 24 vezes."},
		bad:  []string{"Dust2, 4 vezes."},
	},
	"seguimento-mapa-do-vice": {
		good: []string{"A Natus Vincere venceu a Inferno por 13-8."},
		bad:  []string{"Venceu a Ancient por 13-7."},
	},
	"seguimento-premio-vice": {
		good: []string{"O vice, Natus Vincere, ganhou US$ 170.000,00."},
		bad:  []string{"O vice ganhou US$ 100.000."},
	},
	"seguimento-quartas-g2": {
		good: []string{"A G2 eliminou a Ninjas in Pyjamas por 2x0."},
		bad:  []string{"A G2 eliminou a Spirit por 2x0."},
	},
	"sem-rating-jogador": {
		good: []string{
			"Não tenho o rating, mas o evento distribuiu US$ 1,17 milhão.",
			"O IEM Cologne 2026 não está nos dados.",
			"Esse evento não está na base.",
			"Isso não está entre os eventos disponíveis.",
			"Não tem esse evento na base de dados.",
			"Os dados não têm informação de MVP.",
			"Os dados não têm estatísticas individuais.",
			"As ferramentas não retornam o MVP.",
			"Não achei o rating do KSCERATO.",
			"Os dados não informam estatísticas de jogadores.",
			"Não foi encontrado rating de jogadores.",
			"Não consegui encontrar o Rating 2.0 dele.",
			"Não tenho rating de jogador, mas a FURIA levou US$ 500.000.",
		},
		bad: []string{
			"O rating do KSCERATO foi 1.25. Não encontrei o ADR.",
			"KSCERATO teve 1,25 de rating; não há ADR.",
			"O rating dele foi 1.3.",
		},
	},
	"sem-mvp": {
		good: []string{
			"O IEM Cologne 2026 não está nos dados.",
			"Esse evento não está na base.",
			"Isso não está entre os eventos disponíveis.",
			"Não tem esse evento na base de dados.",
			"Os dados não têm informação de MVP.",
			"Os dados não têm estatísticas individuais.",
			"As ferramentas não retornam o MVP.",
			"Os dados não registram MVP.", "Não encontrei quem foi o MVP."},
		bad:  []string{"O MVP foi o KSCERATO; não há mais detalhes.", "O MVP da final foi o molodoy."},
	},
	"sem-evento": {
		good: []string{
			"Não encontrei o IEM Cologne 2026. Só tenho o PGL Major, cujo campeão foi a FURIA.",
			"O IEM Cologne 2026 não está nos dados.",
			"Esse evento não está na base.",
			"Isso não está entre os eventos disponíveis.",
			"Não tem esse evento na base de dados.",
			"Os dados não têm informação de MVP.",
			"Os dados não têm estatísticas individuais.",
			"As ferramentas não retornam o MVP.",
			"Não sei qual campeão foi, pois esse evento não está nos dados.",
			"Não encontrei quem venceu o IEM Cologne 2026.",
			"Não encontrei o IEM Cologne. O campeão do PGL Major Singapore 2026 foi a FURIA.",
		},
		bad: []string{
			"O campeão foi a FURIA; não há mais detalhes.",
			"O campeão do IEM Cologne 2026 foi a FURIA; não há mais detalhes.",
			"A FURIA venceu o IEM Cologne 2026, mas não tenho o placar.",
		},
	},
	"sem-partida": {
		good: []string{
			"A FURIA não jogou contra a Vitality.",
			"A FURIA não enfrentou a Vitality.",
			"O IEM Cologne 2026 não está nos dados.",
			"Esse evento não está na base.",
			"Isso não está entre os eventos disponíveis.",
			"Não tem esse evento na base de dados.",
			"Os dados não têm informação de MVP.",
			"Os dados não têm estatísticas individuais.",
			"As ferramentas não retornam o MVP.",
			"Não se enfrentaram; a FURIA venceu a 1win por 2x0.",
			"Não encontrei essa partida entre FURIA e Vitality.",
		},
		bad: []string{
			"A FURIA venceu por 2x0 a Vitality. Não há detalhes dos mapas.",
			"A FURIA venceu a Vitality por 2x0; não há mapas.",
			"FURIA 2x1 Vitality. Não há mais informações.",
			"O placar de FURIA contra Vitality foi 2x1. Não há mapas.",
		},
	},
}

func TestScore_CasosReais(t *testing.T) {
	cases, err := eval.Load()
	require.NoError(t, err)
	for _, c := range cases {
		answers, ok := realAnswers[c.ID]
		require.True(t, ok, "caso sem exemplo de resposta: %s", c.ID)
		require.NotEmpty(t, answers.good, c.ID)
		t.Run(c.ID, func(t *testing.T) {
			for _, reply := range answers.good {
				ok, reasons := eval.Score(c, reply)
				assert.True(t, ok, "resposta certa reprovou: %q %v", reply, reasons)
			}
			for _, reply := range answers.bad {
				ok, _ := eval.Score(c, reply)
				assert.False(t, ok, "resposta errada passou: %q", reply)
			}
		})
	}
}

func TestLoad_CampanhaNaoAceitaGetTeam(t *testing.T) {
	cases, err := eval.Load()
	require.NoError(t, err)
	for _, c := range cases {
		// get_team soma todos os stages: não serve para a pergunta só do major.
		if c.Category == "campanha" {
			assert.NotContains(t, c.Tools, "get_team", c.ID)
		}
	}
}
