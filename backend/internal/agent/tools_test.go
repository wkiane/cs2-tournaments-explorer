package agent_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

func TestRunTool_ListEvents(t *testing.T) {
	db := testutil.DB(t)
	testutil.SeedCS2(t, db)

	out := agent.RunTool(context.Background(), db, "list_events", `{}`)

	assert.True(t, json.Valid([]byte(out)))
	assert.Contains(t, out, `"slug":"major"`)
	assert.Contains(t, out, `"slug":"old-cup"`)
}

func TestRunTool_GetStandings(t *testing.T) {
	db := testutil.DB(t)
	testutil.SeedCS2(t, db)

	out := agent.RunTool(context.Background(), db, "get_standings", `{"event":"major"}`)

	assert.Contains(t, out, `"placement":"1st"`)
	assert.Contains(t, out, `"team":"A"`)
}

func TestRunTool_SearchMatches(t *testing.T) {
	db := testutil.DB(t)
	testutil.SeedCS2(t, db)

	out := agent.RunTool(context.Background(), db, "search_matches", `{"event":"major","team":"b","stage":"final"}`)

	assert.Contains(t, out, `"total":1`)
	assert.Contains(t, out, `"team1":"A"`)
	assert.Contains(t, out, `"score":"2x1"`)
	assert.Contains(t, out, `"winner":"A"`)
	assert.Contains(t, out, `{"map":"Dust2","score":"13-5","winner":"a","pickedBy":"b"}`)
	assert.Contains(t, out, `{"map":"Mirage","score":"10-13","winner":"b","pickedBy":"decider"}`)
}

func TestRunTool_SearchMatches_LimitePadraoEMaximo(t *testing.T) {
	db := testutil.DB(t)
	testutil.SeedCS2(t, db)

	out := agent.RunTool(context.Background(), db, "search_matches", `{"limit":1}`)
	var r struct {
		Total   int
		Matches []any
	}
	require.NoError(t, json.Unmarshal([]byte(out), &r))
	assert.Equal(t, 4, r.Total)
	assert.Len(t, r.Matches, 1)

	assert.True(t, json.Valid([]byte(agent.RunTool(context.Background(), db, "search_matches", `{"limit":999}`))))
}

func TestRunTool_GetTeam(t *testing.T) {
	db := testutil.DB(t)
	testutil.SeedCS2(t, db)

	out := agent.RunTool(context.Background(), db, "get_team", `{"team":"a"}`)

	assert.Contains(t, out, `"wins":1`)
	assert.Contains(t, out, `"losses":2`)
	assert.Contains(t, out, `"slug":"major"`)
}

func TestRunTool_ErrosViramTextoParaOModelo(t *testing.T) {
	db := testutil.DB(t)
	testutil.SeedCS2(t, db)
	tests := []struct{ name, tool, args, want string }{
		{"json inválido", "get_team", `{`, "argumentos inválidos"},
		{"campo faltando", "get_team", `{}`, "team"},
		{"evento inexistente", "get_standings", `{"event":"nope"}`, "evento não encontrado"},
		{"equipe inexistente", "search_matches", `{"team":"nope"}`, "equipe não encontrada"},
		{"limit negativo", "search_matches", `{"limit":-1}`, "limit"},
		{"ferramenta desconhecida", "drop_tables", `{}`, "ferramenta desconhecida"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := agent.RunTool(context.Background(), db, tt.tool, tt.args)

			assert.Contains(t, out, "erro")
			assert.Contains(t, out, tt.want)
		})
	}
}

func TestRunTool_TruncaEm8KB(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)
	require.NoError(t, db.Exec("UPDATE events SET name = ? WHERE id = ?", strings.Repeat("é", 10000), s.Major.ID).Error)

	out := agent.RunTool(context.Background(), db, "list_events", `{}`)

	assert.LessOrEqual(t, len(out), 8*1024+64)
	assert.Contains(t, out, "truncado")
}

func TestRunTool_ContextoCanceladoViraErroGenericoSemDetalhes(t *testing.T) {
	db := testutil.DB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	out := agent.RunTool(ctx, db, "list_events", `{}`)

	assert.Equal(t, "erro: falha ao consultar o banco", out)
}

func TestRunTool_VencedorForaDosDoisTimesEhOmitido(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)
	require.NoError(t, db.Exec("UPDATE matches SET winner_team_id = ? WHERE id = ?", s.E.ID, s.M1.ID).Error)

	out := agent.RunTool(context.Background(), db, "search_matches", `{"event":"major","team":"b"}`)

	var r struct{ Matches []map[string]any }
	require.NoError(t, json.Unmarshal([]byte(out), &r))
	require.Len(t, r.Matches, 1)
	assert.NotContains(t, r.Matches[0], "winner") // o winner dos mapas fica em maps[]
}
