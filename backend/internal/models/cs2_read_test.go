package models_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

func TestFindEventBySlug(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)

	e, err := models.FindEventBySlug(db, "major")
	require.NoError(t, err)
	assert.Equal(t, s.Major.ID, e.ID)

	_, err = models.FindEventBySlug(db, "nope")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestFindTeamBySlug(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)

	tm, err := models.FindTeamBySlug(db, "a")
	require.NoError(t, err)
	assert.Equal(t, s.A.ID, tm.ID)

	_, err = models.FindTeamBySlug(db, "nope")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestEventStandings_OrdenaPorFaixaENomeComSemColocacaoNoFim(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)

	rows, err := models.EventStandings(db, s.Major.ID)

	require.NoError(t, err)
	var names []string
	for _, r := range rows {
		names = append(names, r.Team.Name)
	}
	assert.Equal(t, []string{"A", "B", "C", "D", "E"}, names)
	assert.Equal(t, "1st", rows[0].PlacementLabel)
	assert.EqualValues(t, 500, rows[0].Prize)
	assert.Nil(t, rows[4].PlacementFrom)
}

func TestListMatches_OrdemEHidratacao(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)

	ms, total, err := models.ListMatches(db, models.MatchFilter{Limit: 50})

	require.NoError(t, err)
	assert.EqualValues(t, 4, total)
	// M2 (mais recente), M1, M4, e M3 sem data por último.
	assert.Equal(t, []uint{s.M2.ID, s.M1.ID, s.M4.ID, s.M3.ID}, []uint{ms[0].ID, ms[1].ID, ms[2].ID, ms[3].ID})
	assert.Equal(t, "major", ms[1].Event.Slug)
	assert.Equal(t, "A", ms[1].Team1.Name)
	assert.Equal(t, "B", ms[1].Team2.Name)
	require.Len(t, ms[1].Maps, 2)
	assert.Equal(t, 1, ms[1].Maps[0].MapNumber)
	assert.Empty(t, ms[0].Maps)
}

func TestListMatches_Filtros(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)

	byEvent, total, err := models.ListMatches(db, models.MatchFilter{EventID: &s.Old.ID, Limit: 50})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Len(t, byEvent, 1)

	byTeam, total, err := models.ListMatches(db, models.MatchFilter{TeamID: &s.B.ID, Limit: 50})
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, s.M1.ID, byTeam[0].ID)

	page, total, err := models.ListMatches(db, models.MatchFilter{Limit: 1, Offset: 1})
	require.NoError(t, err)
	assert.EqualValues(t, 4, total)
	require.Len(t, page, 1)
	assert.Equal(t, s.M1.ID, page[0].ID)

	all, _, err := models.ListMatches(db, models.MatchFilter{TeamID: &s.A.ID})
	require.NoError(t, err)
	assert.Len(t, all, 4, "Limit 0 = sem limite")
}

func TestTeamRecord_ContaSeriesComVencedor(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)

	wins, losses, err := models.TeamRecord(db, s.A.ID)

	require.NoError(t, err)
	assert.Equal(t, 1, wins)   // M1
	assert.Equal(t, 2, losses) // M2, M4 (M3 sem vencedor não conta)
}

func TestTeamEvents_MaisRecentePrimeiro(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)

	evs, err := models.TeamEvents(db, s.A.ID)

	require.NoError(t, err)
	require.Len(t, evs, 2)
	assert.Equal(t, "major", evs[0].Slug)
	assert.Equal(t, "1st", evs[0].PlacementLabel)
	assert.Equal(t, "old-cup", evs[1].Slug)
}

func TestListEvents_MaisRecentePrimeiroNulosPorUltimoEDesempatePorNome(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)
	for _, e := range []models.Event{{ExternalID: "n1", Name: "Zeta", Slug: "zeta"}, {ExternalID: "n2", Name: "Alfa", Slug: "alfa"}} {
		require.NoError(t, models.UpsertEvent(db, &e))
	}

	evs, err := models.ListEvents(db)

	require.NoError(t, err)
	var slugs []string
	for _, e := range evs {
		slugs = append(slugs, e.Slug)
	}
	assert.Equal(t, []string{"major", "old-cup", "alfa", "zeta"}, slugs)
	assert.Equal(t, s.Major.ID, evs[0].ID)
}

func TestListEvents_SemEventos(t *testing.T) {
	evs, err := models.ListEvents(testutil.DB(t))

	require.NoError(t, err)
	assert.NotNil(t, evs)
	assert.Empty(t, evs)
}

func TestListMatches_FiltroStageSubstringSemCaixa(t *testing.T) {
	db := testutil.DB(t)
	s := testutil.SeedCS2(t, db)
	require.NoError(t, db.Model(&models.Match{}).Where("id = ?", s.M1.ID).Update("stage_name", "Grand Final").Error)

	ms, total, err := models.ListMatches(db, models.MatchFilter{Stage: "grand fin"})

	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, s.M1.ID, ms[0].ID)

	_, total, err = models.ListMatches(db, models.MatchFilter{Stage: "final"})
	require.NoError(t, err)
	assert.EqualValues(t, 4, total)

	_, total, err = models.ListMatches(db, models.MatchFilter{Stage: "100%"})
	require.NoError(t, err)
	assert.EqualValues(t, 0, total, "% é literal")
}
