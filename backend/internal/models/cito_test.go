package models_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

func count(t *testing.T, db *gorm.DB, table string) int64 {
	t.Helper()
	var n int64
	require.NoError(t, db.Table(table).Count(&n).Error)
	return n
}

func TestUpsertEvent_NaoDuplicaEAtualiza(t *testing.T) {
	db := testutil.DB(t)
	e := &models.Event{ExternalID: "cs2-event-1", Name: "Major", Slug: "major", Status: "live"}
	require.NoError(t, models.UpsertEvent(db, e))
	require.NotZero(t, e.ID)

	again := &models.Event{ExternalID: "cs2-event-1", Name: "Major", Slug: "major", Status: "completed"}
	require.NoError(t, models.UpsertEvent(db, again))

	assert.Equal(t, e.ID, again.ID)
	assert.EqualValues(t, 1, count(t, db, "events"))
	var got models.Event
	require.NoError(t, db.First(&got, e.ID).Error)
	assert.Equal(t, "completed", got.Status)
}

func TestUpsertTeam_NaoDuplicaEAtualiza(t *testing.T) {
	db := testutil.DB(t)
	a := &models.Team{ExternalID: "cs2-team-1", Name: "Old"}
	require.NoError(t, models.UpsertTeam(db, a))

	b := &models.Team{ExternalID: "cs2-team-1", Name: "New", Slug: "new"}
	require.NoError(t, models.UpsertTeam(db, b))

	assert.Equal(t, a.ID, b.ID)
	assert.EqualValues(t, 1, count(t, db, "teams"))
	got, err := models.FindTeamByExternalID(db, "cs2-team-1")
	require.NoError(t, err)
	assert.Equal(t, "New", got.Name)
}

func TestFindTeamByExternalID_NaoEncontrado(t *testing.T) {
	_, err := models.FindTeamByExternalID(testutil.DB(t), "nope")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func seed(t *testing.T, db *gorm.DB) (*models.Event, *models.Team, *models.Team) {
	t.Helper()
	e := &models.Event{ExternalID: "e1", Name: "E", Slug: "e"}
	t1 := &models.Team{ExternalID: "t1", Name: "A"}
	t2 := &models.Team{ExternalID: "t2", Name: "B"}
	require.NoError(t, models.UpsertEvent(db, e))
	require.NoError(t, models.UpsertTeam(db, t1))
	require.NoError(t, models.UpsertTeam(db, t2))
	return e, t1, t2
}

func TestUpsertEventTeam_ChaveCompostaNaoDuplica(t *testing.T) {
	db := testutil.DB(t)
	e, t1, _ := seed(t, db)
	one, eight := 1, 8
	require.NoError(t, models.UpsertEventTeam(db, &models.EventTeam{EventID: e.ID, TeamID: t1.ID, PlacementFrom: &eight}))
	require.NoError(t, models.UpsertEventTeam(db, &models.EventTeam{EventID: e.ID, TeamID: t1.ID, PlacementFrom: &one, PlacementLabel: "1st"}))

	assert.EqualValues(t, 1, count(t, db, "event_teams"))
	var got models.EventTeam
	require.NoError(t, db.First(&got).Error)
	assert.Equal(t, 1, *got.PlacementFrom)
	assert.Equal(t, "1st", got.PlacementLabel)
}

func TestUpsertMatch_NaoDuplicaEAceitaVencedorNulo(t *testing.T) {
	db := testutil.DB(t)
	e, t1, t2 := seed(t, db)
	m := &models.Match{ExternalID: "m1", EventID: e.ID, Team1ID: t1.ID, Team2ID: t2.ID, Status: "live"}
	require.NoError(t, models.UpsertMatch(db, m))

	w := &models.Match{ExternalID: "m1", EventID: e.ID, Team1ID: t1.ID, Team2ID: t2.ID, Status: "completed", Team1Score: 2, WinnerTeamID: &t1.ID}
	require.NoError(t, models.UpsertMatch(db, w))

	assert.Equal(t, m.ID, w.ID)
	assert.EqualValues(t, 1, count(t, db, "matches"))
	var got models.Match
	require.NoError(t, db.First(&got, m.ID).Error)
	assert.Equal(t, t1.ID, *got.WinnerTeamID)
	assert.Equal(t, 2, got.Team1Score)
}

func TestUpsertMatch_TimeInexistente(t *testing.T) {
	db := testutil.DB(t)
	e, _, _ := seed(t, db)
	err := models.UpsertMatch(db, &models.Match{ExternalID: "m1", EventID: e.ID, Team1ID: 999999, Team2ID: 999998})
	assert.Error(t, err)
}

func TestUpsertMatchMap_NaoDuplicaEAtualiza(t *testing.T) {
	db := testutil.DB(t)
	e, t1, t2 := seed(t, db)
	m := &models.Match{ExternalID: "m1", EventID: e.ID, Team1ID: t1.ID, Team2ID: t2.ID}
	require.NoError(t, models.UpsertMatch(db, m))

	require.NoError(t, models.UpsertMatchMap(db, &models.MatchMap{ExternalID: "m1-map-1", MatchID: m.ID, MapNumber: 1, MapName: "Inferno"}))
	require.NoError(t, models.UpsertMatchMap(db, &models.MatchMap{ExternalID: "m1-map-1", MatchID: m.ID, MapNumber: 1, MapName: "Inferno", Team1Score: 13, PickTeamID: &t2.ID}))

	assert.EqualValues(t, 1, count(t, db, "match_maps"))
	var got models.MatchMap
	require.NoError(t, db.First(&got).Error)
	assert.Equal(t, 13, got.Team1Score)
	assert.Equal(t, t2.ID, *got.PickTeamID)
}

func TestApiRaw_SalvaEBusca(t *testing.T) {
	db := testutil.DB(t)
	require.NoError(t, models.SaveRaw(db, "/p?limit=1", `{"a":1}`))
	require.NoError(t, models.SaveRaw(db, "/p?limit=1", `{"a":2}`))

	got, err := models.FindRaw(db, "/p?limit=1")
	require.NoError(t, err)
	assert.JSONEq(t, `{"a":2}`, got.Body)
	assert.EqualValues(t, 1, count(t, db, "api_raw"))
}

func TestFindRaw_NaoEncontrado(t *testing.T) {
	_, err := models.FindRaw(testutil.DB(t), "/nada")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestSaveRaw_JSONInvalido(t *testing.T) {
	assert.Error(t, models.SaveRaw(testutil.DB(t), "/p", `{`))
}
