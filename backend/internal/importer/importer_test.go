package importer_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/importer"
	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

type fakeAPI struct {
	paths []string
	err   error
}

func (f *fakeAPI) Get(_ context.Context, path string) ([]byte, error) {
	f.paths = append(f.paths, path)
	if f.err != nil {
		return nil, f.err
	}
	file := "testdata/event_matches.json"
	if strings.Contains(path, "/participants") {
		file = "testdata/event_participants.json"
	}
	return os.ReadFile(file)
}

func rows(t *testing.T, db *gorm.DB, table string) int64 {
	t.Helper()
	var n int64
	require.NoError(t, db.Table(table).Count(&n).Error)
	return n
}

func TestImportEvent_GravaTudo(t *testing.T) {
	db := testutil.DB(t)
	api := &fakeAPI{}
	imp := &importer.Importer{DB: db, API: api}

	st, err := imp.ImportEvent(context.Background(), "pgl-major-singapore-2026")

	require.NoError(t, err)
	assert.Equal(t, importer.Stats{Fetched: 2, Events: 1, Teams: 7, Matches: 3, Maps: 9}, st)
	assert.Equal(t, []string{
		"/cs2/events/pgl-major-singapore-2026/matches?limit=200",
		"/cs2/events/pgl-major-singapore-2026/participants?limit=250",
	}, api.paths)
	assert.EqualValues(t, 7, rows(t, db, "teams"))
	assert.EqualValues(t, 2, rows(t, db, "event_teams"))
	assert.EqualValues(t, 2, rows(t, db, "api_raw"))

	var m models.Match
	require.NoError(t, db.Where("external_id = ?", "cs2-match-2400757").First(&m).Error)
	nemiga, err := models.FindTeamByExternalID(db, "cs2-team-7969")
	require.NoError(t, err)
	assert.Equal(t, nemiga.ID, *m.WinnerTeamID)
	assert.Equal(t, "Swiss round 1", m.StageName)
	assert.Equal(t, 3, m.BestOf)
	assert.Equal(t, 1, m.Team1Score)
	assert.Equal(t, 2, m.Team2Score)

	var mm models.MatchMap
	require.NoError(t, db.Where("external_id = ?", "cs2-match-2400757-map-1").First(&mm).Error)
	assert.Equal(t, "Inferno", mm.MapName)
	assert.Equal(t, 13, mm.Team1Score)
	assert.Equal(t, nemiga.ID, *mm.PickTeamID)

	var et models.EventTeam
	furia, err := models.FindTeamByExternalID(db, "cs2-team-8297")
	require.NoError(t, err)
	require.NoError(t, db.Where("team_id = ?", furia.ID).First(&et).Error)
	assert.Equal(t, 1, *et.PlacementFrom)
	assert.Equal(t, "1st", et.PlacementLabel)
	assert.EqualValues(t, 500000, et.Prize)
}

func TestImportEvent_Idempotente(t *testing.T) {
	db := testutil.DB(t)
	imp := &importer.Importer{DB: db, API: &fakeAPI{}}
	_, err := imp.ImportEvent(context.Background(), "x")
	require.NoError(t, err)

	st, err := imp.ImportEvent(context.Background(), "x")

	require.NoError(t, err)
	assert.Equal(t, importer.Stats{Cached: 2, Events: 1, Teams: 7, Matches: 3, Maps: 9}, st)
	for table, want := range map[string]int64{"events": 1, "teams": 7, "event_teams": 2, "matches": 3, "match_maps": 9, "api_raw": 2} {
		assert.Equal(t, want, rows(t, db, table), table)
	}
}

func TestImportEvent_CacheNaoChamaAPI(t *testing.T) {
	db := testutil.DB(t)
	_, err := (&importer.Importer{DB: db, API: &fakeAPI{}}).ImportEvent(context.Background(), "x")
	require.NoError(t, err)
	api := &fakeAPI{err: errors.New("não devia chamar")}

	st, err := (&importer.Importer{DB: db, API: api}).ImportEvent(context.Background(), "x")

	require.NoError(t, err)
	assert.Empty(t, api.paths)
	assert.Equal(t, 2, st.Cached)
}

func TestImportEvent_RefreshIgnoraCache(t *testing.T) {
	db := testutil.DB(t)
	_, err := (&importer.Importer{DB: db, API: &fakeAPI{}}).ImportEvent(context.Background(), "x")
	require.NoError(t, err)
	api := &fakeAPI{}

	st, err := (&importer.Importer{DB: db, API: api, Refresh: true}).ImportEvent(context.Background(), "x")

	require.NoError(t, err)
	assert.Len(t, api.paths, 2)
	assert.Equal(t, importer.Stats{Fetched: 2, Events: 1, Teams: 7, Matches: 3, Maps: 9}, st)
}

func TestImportEvent_ErroDaAPINaoGravaNada(t *testing.T) {
	db := testutil.DB(t)
	imp := &importer.Importer{DB: db, API: &fakeAPI{err: errors.New("boom")}}

	_, err := imp.ImportEvent(context.Background(), "x")

	assert.Error(t, err)
	assert.EqualValues(t, 0, rows(t, db, "events"))
	assert.EqualValues(t, 0, rows(t, db, "api_raw"))
}
