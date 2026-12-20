package testutil

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
)

// CS2 são os dados semeados por SeedCS2.
type CS2 struct {
	Major, Old     models.Event
	A, B, C, D, E  models.Team
	M1, M2, M3, M4 models.Match
}

func ip(i int) *int { return &i }

// SeedCS2 cria 2 eventos, 5 equipes e 4 partidas dentro da transação do teste.
// Major: A 1º, B 2º, C e D 3-4º, E sem colocação. M2 é a mais recente, M3 não tem data nem vencedor.
func SeedCS2(t *testing.T, db *gorm.DB) CS2 {
	t.Helper()
	var s CS2
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	t1, t2 := t0.Add(time.Hour), t0.Add(2*time.Hour)

	s.Major = models.Event{ExternalID: "e1", Name: "Major", Slug: "major", Location: "Singapore", PrizePool: 1000, Currency: "USD", StartsAt: &t0, EndsAt: &t2}
	s.Old = models.Event{ExternalID: "e2", Name: "Old Cup", Slug: "old-cup", StartsAt: &[]time.Time{t0.AddDate(0, -1, 0)}[0]}
	for _, e := range []*models.Event{&s.Major, &s.Old} {
		require.NoError(t, models.UpsertEvent(db, e))
	}
	for i, tm := range []*models.Team{&s.A, &s.B, &s.C, &s.D, &s.E} {
		*tm = models.Team{ExternalID: "t" + string(rune('a'+i)), Name: string(rune('A' + i)), Slug: string(rune('a' + i)), Tag: "T", LogoURL: "http://logo", CountryCode: "BR"}
		require.NoError(t, models.UpsertTeam(db, tm))
	}
	ets := []models.EventTeam{
		{EventID: s.Major.ID, TeamID: s.A.ID, PlacementFrom: ip(1), PlacementTo: ip(1), PlacementLabel: "1st", Prize: 500, PrizeCurrency: "USD"},
		{EventID: s.Major.ID, TeamID: s.B.ID, PlacementFrom: ip(2), PlacementTo: ip(2), PlacementLabel: "2nd", Prize: 300, PrizeCurrency: "USD"},
		{EventID: s.Major.ID, TeamID: s.D.ID, PlacementFrom: ip(3), PlacementTo: ip(4), PlacementLabel: "3-4th", Prize: 100, PrizeCurrency: "USD"},
		{EventID: s.Major.ID, TeamID: s.C.ID, PlacementFrom: ip(3), PlacementTo: ip(4), PlacementLabel: "3-4th", Prize: 100, PrizeCurrency: "USD"},
		{EventID: s.Major.ID, TeamID: s.E.ID},
		{EventID: s.Old.ID, TeamID: s.A.ID, PlacementFrom: ip(5), PlacementTo: ip(8), PlacementLabel: "5-8th"},
	}
	for i := range ets {
		require.NoError(t, models.UpsertEventTeam(db, &ets[i]))
	}

	mk := func(m *models.Match, ext string, ev models.Event, a, b models.Team, at *time.Time, s1, s2 int, w *models.Team) {
		*m = models.Match{ExternalID: ext, EventID: ev.ID, StageName: "Final", BestOf: 3, StartsAt: at, Team1ID: a.ID, Team2ID: b.ID, Team1Score: s1, Team2Score: s2}
		if w != nil {
			m.WinnerTeamID = &w.ID
		}
		require.NoError(t, models.UpsertMatch(db, m))
	}
	mk(&s.M1, "m1", s.Major, s.A, s.B, &t1, 2, 1, &s.A)
	mk(&s.M2, "m2", s.Major, s.C, s.A, &t2, 2, 0, &s.C)
	mk(&s.M3, "m3", s.Major, s.A, s.D, nil, 0, 0, nil)
	mk(&s.M4, "m4", s.Old, s.A, s.C, &t0, 0, 2, &s.C)

	maps := []models.MatchMap{
		{ExternalID: "mm2", MatchID: s.M1.ID, MapNumber: 2, MapName: "Mirage", Team1Score: 10, Team2Score: 13, WinnerTeamID: &s.B.ID},
		{ExternalID: "mm1", MatchID: s.M1.ID, MapNumber: 1, MapName: "Dust2", Team1Score: 13, Team2Score: 5, WinnerTeamID: &s.A.ID, PickTeamID: &s.B.ID},
	}
	for i := range maps {
		require.NoError(t, models.UpsertMatchMap(db, &maps[i]))
	}
	return s
}
