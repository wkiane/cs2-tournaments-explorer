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

	"cs2-tournaments-explorer/internal/importer"
	"cs2-tournaments-explorer/internal/models"
	"cs2-tournaments-explorer/internal/testutil"
)

type fakeAPI struct {
	paths  []string
	err    error
	mutate func(path string, body []byte) []byte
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
	b, err := os.ReadFile(file)
	if err == nil && f.mutate != nil {
		b = f.mutate(path, b)
	}
	return b, err
}

func replace(old, new string) func(string, []byte) []byte {
	return func(_ string, b []byte) []byte {
		return []byte(strings.Replace(string(b), old, new, 1))
	}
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

	st, err := imp.ImportEvent(context.Background(), "copa-aurora-lisboa-2031")

	require.NoError(t, err)
	assert.Equal(t, importer.Stats{Fetched: 2, Events: 1, Teams: 7, Matches: 3, Maps: 8}, st)
	assert.Equal(t, []string{
		"/cs2/events/copa-aurora-lisboa-2031/matches?limit=200",
		"/cs2/events/copa-aurora-lisboa-2031/participants?limit=250",
	}, api.paths)
	assert.EqualValues(t, 7, rows(t, db, "teams"))
	assert.EqualValues(t, 2, rows(t, db, "event_teams"))
	assert.EqualValues(t, 2, rows(t, db, "api_raw"))

	var m models.Match
	require.NoError(t, db.Where("external_id = ?", "cs2-match-900101").First(&m).Error)
	lobos, err := models.FindTeamByExternalID(db, "cs2-team-90012")
	require.NoError(t, err)
	assert.Equal(t, lobos.ID, *m.WinnerTeamID)
	assert.Equal(t, "Fase de grupos 2", m.StageName)
	assert.Equal(t, 3, m.BestOf)
	assert.Equal(t, 1, m.Team1Score)
	assert.Equal(t, 2, m.Team2Score)

	var mm models.MatchMap
	require.NoError(t, db.Where("external_id = ?", "cs2-match-900101-map-1").First(&mm).Error)
	assert.Equal(t, "Anubis", mm.MapName)
	assert.Equal(t, 9, mm.Team1Score)
	yaks, err := models.FindTeamByExternalID(db, "cs2-team-90011")
	require.NoError(t, err)
	assert.Equal(t, yaks.ID, *mm.PickTeamID)

	var et models.EventTeam
	campeao, err := models.FindTeamByExternalID(db, "cs2-team-90017")
	require.NoError(t, err)
	require.NoError(t, db.Where("team_id = ?", campeao.ID).First(&et).Error)
	assert.Equal(t, 1, *et.PlacementFrom)
	assert.Equal(t, "1st", et.PlacementLabel)
	assert.EqualValues(t, 150000, et.Prize)
}

func TestImportEvent_Idempotente(t *testing.T) {
	db := testutil.DB(t)
	imp := &importer.Importer{DB: db, API: &fakeAPI{}}
	_, err := imp.ImportEvent(context.Background(), "x")
	require.NoError(t, err)

	st, err := imp.ImportEvent(context.Background(), "x")

	require.NoError(t, err)
	assert.Equal(t, importer.Stats{Cached: 2, Events: 1, Teams: 7, Matches: 3, Maps: 8}, st)
	for table, want := range map[string]int64{"events": 1, "teams": 7, "event_teams": 2, "matches": 3, "match_maps": 8, "api_raw": 2} {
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
	assert.Equal(t, importer.Stats{Fetched: 2, Events: 1, Teams: 7, Matches: 3, Maps: 8}, st)
}

func TestImportEvent_ErroDaAPINaoGravaNada(t *testing.T) {
	db := testutil.DB(t)
	imp := &importer.Importer{DB: db, API: &fakeAPI{err: errors.New("boom")}}

	_, err := imp.ImportEvent(context.Background(), "x")

	assert.Error(t, err)
	assert.EqualValues(t, 0, rows(t, db, "events"))
	assert.EqualValues(t, 0, rows(t, db, "api_raw"))
}

func TestImportEvent_MapaNaoJogadoPulado(t *testing.T) {
	db := testutil.DB(t)
	_, err := (&importer.Importer{DB: db, API: &fakeAPI{}}).ImportEvent(context.Background(), "x")
	require.NoError(t, err)

	var n int64
	require.NoError(t, db.Table("match_maps").Where("external_id = ?", "cs2-match-900103-map-3").Count(&n).Error)
	assert.Zero(t, n)
}

func TestImportEvent_PartidaTBDContadaComoPulada(t *testing.T) {
	db := testutil.DB(t)
	api := &fakeAPI{mutate: replace(`"team2": {`, `"team2": null, "x": {`)}

	st, err := (&importer.Importer{DB: db, API: api}).ImportEvent(context.Background(), "x")

	require.NoError(t, err)
	assert.Equal(t, 1, st.Skipped)
	assert.Equal(t, 2, st.Matches)
}

func TestImportEvent_HasNextFalha(t *testing.T) {
	for _, tc := range []struct{ name, old string }{
		{"matches", `"hasNext": false`},
		{"participants", `"hasNext":false`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testutil.DB(t)
			api := &fakeAPI{mutate: replace(tc.old, strings.Replace(tc.old, "false", "true", 1))}

			_, err := (&importer.Importer{DB: db, API: api}).ImportEvent(context.Background(), "x")

			require.Error(t, err)
			assert.Contains(t, err.Error(), "hasNext")
			assert.EqualValues(t, 0, rows(t, db, "events"))
		})
	}
}

func TestImportEvent_RespostaSemSucessoNaoEhCacheada(t *testing.T) {
	db := testutil.DB(t)
	api := &fakeAPI{mutate: replace(`"success": true`, `"success": false`)}

	_, err := (&importer.Importer{DB: db, API: api}).ImportEvent(context.Background(), "x")

	require.Error(t, err)
	assert.EqualValues(t, 0, rows(t, db, "api_raw"))
}
