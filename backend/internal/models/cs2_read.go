package models

import (
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

func FindEventBySlug(db *gorm.DB, slug string) (*Event, error) {
	var e Event
	if err := db.Where("slug = ?", slug).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// ListEvents devolve todos os eventos, mais recente primeiro (sem data por último), desempate por nome.
func ListEvents(db *gorm.DB) ([]Event, error) {
	evs := []Event{}
	err := db.Order("starts_at DESC NULLS LAST, name").Find(&evs).Error
	return evs, err
}

func FindTeamBySlug(db *gorm.DB, slug string) (*Team, error) {
	var t Team
	if err := db.Where("slug = ?", slug).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

type StandingRow struct {
	Team           Team
	PlacementFrom  *int
	PlacementTo    *int
	PlacementLabel string
	Prize          int64
	PrizeCurrency  string
}

// EventStandings devolve as equipes do evento por faixa (sem colocação por último) e nome.
func EventStandings(db *gorm.DB, eventID uint) ([]StandingRow, error) {
	var ets []EventTeam
	if err := db.Where("event_id = ?", eventID).Find(&ets).Error; err != nil {
		return nil, err
	}
	ids := make([]uint, len(ets))
	for i, et := range ets {
		ids[i] = et.TeamID
	}
	var teams []Team
	if err := db.Where("id IN ?", ids).Find(&teams).Error; err != nil {
		return nil, err
	}
	byID := make(map[uint]Team, len(teams))
	for _, t := range teams {
		byID[t.ID] = t
	}
	rows := make([]StandingRow, len(ets))
	for i, et := range ets {
		rows[i] = StandingRow{byID[et.TeamID], et.PlacementFrom, et.PlacementTo, et.PlacementLabel, et.Prize, et.PrizeCurrency}
	}
	sortStandings(rows)
	return rows, nil
}

type MatchDetail struct {
	Match
	Event        Event
	Team1, Team2 Team
	Maps         []MatchMap
}

type MatchFilter struct {
	EventID, TeamID *uint
	Stage           string // substring, sem diferenciar caixa
	Limit, Offset   int    // Limit 0 = sem limite
}

// ListMatches pagina partidas (mais recente primeiro) e carrega eventos, equipes e mapas em 3 queries.
func ListMatches(db *gorm.DB, f MatchFilter) ([]MatchDetail, int64, error) {
	q := db.Model(&Match{})
	if f.EventID != nil {
		q = q.Where("event_id = ?", *f.EventID)
	}
	if f.TeamID != nil {
		q = q.Where("team1_id = ? OR team2_id = ?", *f.TeamID, *f.TeamID)
	}
	if f.Stage != "" {
		esc := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(f.Stage)
		q = q.Where("stage_name ILIKE ?", "%"+esc+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	q = q.Order("starts_at DESC NULLS LAST, id DESC").Offset(f.Offset)
	if f.Limit > 0 {
		q = q.Limit(f.Limit)
	}
	var ms []Match
	if err := q.Find(&ms).Error; err != nil {
		return nil, 0, err
	}
	if len(ms) == 0 {
		return []MatchDetail{}, total, nil
	}

	var matchIDs, eventIDs, teamIDs []uint
	for _, m := range ms {
		matchIDs = append(matchIDs, m.ID)
		eventIDs = append(eventIDs, m.EventID)
		teamIDs = append(teamIDs, m.Team1ID, m.Team2ID)
	}
	var events []Event
	var teams []Team
	var maps []MatchMap
	if err := db.Where("id IN ?", eventIDs).Find(&events).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Where("id IN ?", teamIDs).Find(&teams).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Where("match_id IN ?", matchIDs).Order("map_number").Find(&maps).Error; err != nil {
		return nil, 0, err
	}
	evByID := map[uint]Event{}
	for _, e := range events {
		evByID[e.ID] = e
	}
	teamByID := map[uint]Team{}
	for _, t := range teams {
		teamByID[t.ID] = t
	}
	mapsByMatch := map[uint][]MatchMap{}
	for _, mm := range maps {
		mapsByMatch[mm.MatchID] = append(mapsByMatch[mm.MatchID], mm)
	}
	out := make([]MatchDetail, len(ms))
	for i, m := range ms {
		out[i] = MatchDetail{m, evByID[m.EventID], teamByID[m.Team1ID], teamByID[m.Team2ID], mapsByMatch[m.ID]}
	}
	return out, total, nil
}

// TeamRecord conta séries ganhas e perdidas; partida sem vencedor não conta.
func TeamRecord(db *gorm.DB, teamID uint) (wins, losses int, err error) {
	err = db.Raw(`SELECT
		COUNT(*) FILTER (WHERE winner_team_id = @t),
		COUNT(*) FILTER (WHERE winner_team_id IS NOT NULL AND winner_team_id <> @t)
		FROM matches WHERE team1_id = @t OR team2_id = @t`, map[string]any{"t": teamID}).
		Row().Scan(&wins, &losses)
	return
}

type TeamEvent struct {
	Slug           string
	Name           string
	StartsAt       *time.Time
	PlacementFrom  *int
	PlacementTo    *int
	PlacementLabel string
	Prize          int64
	PrizeCurrency  string
}

// TeamEvents lista os eventos da equipe, do mais recente para o mais antigo.
func TeamEvents(db *gorm.DB, teamID uint) ([]TeamEvent, error) {
	var out []TeamEvent
	err := db.Table("event_teams et").
		Select("e.slug, e.name, e.starts_at, et.placement_from, et.placement_to, et.placement_label, et.prize, et.prize_currency").
		Joins("JOIN events e ON e.id = et.event_id").
		Where("et.team_id = ?", teamID).
		Order("e.starts_at DESC NULLS LAST, e.id DESC").
		Scan(&out).Error
	return out, err
}

func sortStandings(rows []StandingRow) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if (a.PlacementFrom == nil) != (b.PlacementFrom == nil) {
			return b.PlacementFrom == nil
		}
		if a.PlacementFrom != nil && *a.PlacementFrom != *b.PlacementFrom {
			return *a.PlacementFrom < *b.PlacementFrom
		}
		return a.Team.Name < b.Team.Name
	})
}
