package controllers_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/controllers"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

// cs2Getter semeia uma transação por teste e devolve a função que faz os GETs nela.
func cs2Getter(t *testing.T) func(url string) (int, map[string]any) {
	t.Helper()
	db := testutil.DB(t)
	testutil.SeedCS2(t, db)
	ctrl := &controllers.CS2Controller{DB: db}
	app := fiber.New()
	app.Get("/events/:slug/standings", ctrl.Standings)
	app.Get("/matches", ctrl.Matches)
	app.Get("/teams/:slug", ctrl.Team)

	return func(url string) (int, map[string]any) {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, url, nil))
		require.NoError(t, err)
		raw, _ := io.ReadAll(resp.Body)
		var body map[string]any
		require.NoError(t, json.Unmarshal(raw, &body))
		return resp.StatusCode, body
	}
}

func cs2Get(t *testing.T, url string) (int, map[string]any) {
	t.Helper()
	return cs2Getter(t)(url)
}

func errCode(body map[string]any) string {
	return body["error"].(map[string]any)["code"].(string)
}

func TestCS2Controller_Standings(t *testing.T) {
	status, body := cs2Get(t, "/events/major/standings")

	require.Equal(t, 200, status)
	assert.Equal(t, "Singapore", body["event"].(map[string]any)["location"])
	st := body["standings"].([]any)
	require.Len(t, st, 4)
	first := st[0].(map[string]any)
	assert.Equal(t, "1st", first["placement"])
	assert.EqualValues(t, 500, first["prize"])
	third := st[2].(map[string]any)
	assert.Equal(t, "3-4th", third["placement"])
	assert.Len(t, third["teams"], 2)
	last := st[3].(map[string]any)
	assert.Equal(t, "", last["placement"])
	assert.Nil(t, last["placementFrom"])
	team := first["teams"].([]any)[0].(map[string]any)
	assert.Equal(t, "a", team["slug"])
	assert.Equal(t, "BR", team["countryCode"])
}

func TestCS2Controller_Standings_EventoInexistente(t *testing.T) {
	status, body := cs2Get(t, "/events/nope/standings")

	assert.Equal(t, 404, status)
	assert.Equal(t, "EVENT_NOT_FOUND", errCode(body))
}

func TestCS2Controller_Matches(t *testing.T) {
	status, body := cs2Get(t, "/matches")

	require.Equal(t, 200, status)
	assert.EqualValues(t, 4, body["total"])
	ms := body["matches"].([]any)
	require.Len(t, ms, 4)
	m1 := ms[1].(map[string]any)
	assert.Equal(t, "a", m1["winner"])
	assert.Equal(t, "Final", m1["stage"])
	assert.EqualValues(t, 3, m1["bestOf"])
	assert.Equal(t, "major", m1["event"].(map[string]any)["slug"])
	assert.Equal(t, "2026-12-01T11:00:00Z", m1["startsAt"], "UTC")
	maps := m1["maps"].([]any)
	require.Len(t, maps, 2)
	map1 := maps[0].(map[string]any)
	assert.Equal(t, "Dust2", map1["name"])
	assert.Equal(t, "a", map1["winner"])
	assert.Equal(t, "b", map1["pickedBy"])
	assert.Nil(t, maps[1].(map[string]any)["pickedBy"])
	m3 := ms[3].(map[string]any)
	assert.Nil(t, m3["winner"])
	assert.Nil(t, m3["startsAt"])
	assert.Equal(t, []any{}, m3["maps"])
}

func TestCS2Controller_Matches_Filtros(t *testing.T) {
	get := cs2Getter(t)
	_, body := get("/matches?team=b&limit=1")
	assert.EqualValues(t, 1, body["total"])
	assert.Len(t, body["matches"], 1)

	_, body = get("/matches?event=old-cup")
	assert.EqualValues(t, 1, body["total"])

	_, body = get("/matches?limit=1&offset=3")
	assert.EqualValues(t, 4, body["total"])
	assert.Len(t, body["matches"], 1)
}

func TestCS2Controller_Matches_Erros(t *testing.T) {
	tests := []struct {
		url    string
		status int
		code   string
	}{
		{"/matches?event=nope", 404, "EVENT_NOT_FOUND"},
		{"/matches?team=nope", 404, "TEAM_NOT_FOUND"},
		{"/matches?limit=0", 422, "VALIDATION_ERROR"},
		{"/matches?limit=201", 422, "VALIDATION_ERROR"},
		{"/matches?limit=abc", 422, "VALIDATION_ERROR"},
		{"/matches?offset=-1", 422, "VALIDATION_ERROR"},
	}
	get := cs2Getter(t)
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			status, body := get(tt.url)
			assert.Equal(t, tt.status, status)
			assert.Equal(t, tt.code, errCode(body))
		})
	}
}

func TestCS2Controller_Team(t *testing.T) {
	status, body := cs2Get(t, "/teams/a")

	require.Equal(t, 200, status)
	assert.Equal(t, "a", body["team"].(map[string]any)["slug"])
	assert.Equal(t, map[string]any{"wins": float64(1), "losses": float64(2)}, body["record"])
	evs := body["events"].([]any)
	require.Len(t, evs, 2)
	assert.Equal(t, "major", evs[0].(map[string]any)["slug"])
	assert.Equal(t, "1st", evs[0].(map[string]any)["placement"])
	assert.Len(t, body["matches"], 4)
}

func TestCS2Controller_Team_Inexistente(t *testing.T) {
	status, body := cs2Get(t, "/teams/nope")

	assert.Equal(t, 404, status)
	assert.Equal(t, "TEAM_NOT_FOUND", errCode(body))
}
