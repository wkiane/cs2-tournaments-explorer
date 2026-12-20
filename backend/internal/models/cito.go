package models

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Todas as entidades vêm da Cito e são gravadas por upsert em external_id.

type Event struct {
	ID         uint `gorm:"primaryKey"`
	ExternalID string
	Name       string
	Slug       string
	Location   string
	PrizePool  int64
	Currency   string
	Format     string
	Tier       string
	Status     string
	StartsAt   *time.Time
	EndsAt     *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Team struct {
	ID          uint `gorm:"primaryKey"`
	ExternalID  string
	Name        string
	Slug        string
	Tag         string
	LogoURL     string
	CountryCode string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type EventTeam struct {
	EventID        uint `gorm:"primaryKey"`
	TeamID         uint `gorm:"primaryKey"`
	Seed           *int
	PlacementFrom  *int
	PlacementTo    *int
	PlacementLabel string
	Prize          int64
	PrizeCurrency  string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Match struct {
	ID           uint `gorm:"primaryKey"`
	ExternalID   string
	EventID      uint
	StageName    string
	BestOf       int
	Status       string
	StartsAt     *time.Time
	Team1ID      uint
	Team2ID      uint
	Team1Score   int
	Team2Score   int
	WinnerTeamID *uint
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type MatchMap struct {
	ID           uint `gorm:"primaryKey"`
	ExternalID   string
	MatchID      uint
	MapNumber    int
	MapName      string
	Team1Score   int
	Team2Score   int
	WinnerTeamID *uint
	PickTeamID   *uint
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// APIRaw guarda a resposta crua de um GET (path + query) para não gastar créditos de novo.
type APIRaw struct {
	ID        uint `gorm:"primaryKey"`
	Path      string
	Body      string `gorm:"type:jsonb"`
	FetchedAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (APIRaw) TableName() string { return "api_raw" }

// upsert insere ou, no conflito em conflictCols, atualiza updateCols (o ID volta preenchido).
func upsert(db *gorm.DB, v any, conflictCols []string, updateCols ...string) error {
	cols := make([]clause.Column, len(conflictCols))
	for i, c := range conflictCols {
		cols[i] = clause.Column{Name: c}
	}
	return db.Clauses(clause.OnConflict{
		Columns:   cols,
		DoUpdates: clause.AssignmentColumns(append(updateCols, "updated_at")),
	}).Create(v).Error
}

func UpsertEvent(db *gorm.DB, e *Event) error {
	return upsert(db, e, []string{"external_id"},
		"name", "slug", "location", "prize_pool", "currency", "format", "tier", "status", "starts_at", "ends_at")
}

func UpsertTeam(db *gorm.DB, t *Team) error {
	return upsert(db, t, []string{"external_id"}, "name", "slug", "tag", "logo_url", "country_code")
}

func FindTeamByExternalID(db *gorm.DB, externalID string) (*Team, error) {
	var t Team
	if err := db.Where("external_id = ?", externalID).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func UpsertEventTeam(db *gorm.DB, et *EventTeam) error {
	return upsert(db, et, []string{"event_id", "team_id"},
		"seed", "placement_from", "placement_to", "placement_label", "prize", "prize_currency")
}

func UpsertMatch(db *gorm.DB, m *Match) error {
	return upsert(db, m, []string{"external_id"},
		"event_id", "stage_name", "best_of", "status", "starts_at", "team1_id", "team2_id",
		"team1_score", "team2_score", "winner_team_id")
}

func UpsertMatchMap(db *gorm.DB, m *MatchMap) error {
	return upsert(db, m, []string{"external_id"},
		"match_id", "map_number", "map_name", "team1_score", "team2_score", "winner_team_id", "pick_team_id")
}

func SaveRaw(db *gorm.DB, path, body string) error {
	return upsert(db, &APIRaw{Path: path, Body: body, FetchedAt: time.Now()}, []string{"path"}, "body", "fetched_at")
}

func FindRaw(db *gorm.DB, path string) (*APIRaw, error) {
	var r APIRaw
	if err := db.Where("path = ?", path).First(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}
