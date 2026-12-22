package controllers

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
)

// CS2Controller serve os dados de CS2 já importados; nunca chama a Cito.
type CS2Controller struct {
	DB *gorm.DB
}

type teamJSON struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Tag         string `json:"tag"`
	LogoURL     string `json:"logoUrl"`
	CountryCode string `json:"countryCode"`
}

type eventRefJSON struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type mapJSON struct {
	Number     int     `json:"number"`
	Name       string  `json:"name"`
	Team1Score int     `json:"team1Score"`
	Team2Score int     `json:"team2Score"`
	Winner     *string `json:"winner"`
	PickedBy   *string `json:"pickedBy"`
}

type matchJSON struct {
	ID         uint         `json:"id"`
	Event      eventRefJSON `json:"event"`
	Stage      string       `json:"stage"`
	BestOf     int          `json:"bestOf"`
	StartsAt   *time.Time   `json:"startsAt"`
	Team1      teamJSON     `json:"team1"`
	Team2      teamJSON     `json:"team2"`
	Team1Score int          `json:"team1Score"`
	Team2Score int          `json:"team2Score"`
	Winner     *string      `json:"winner"`
	Maps       []mapJSON    `json:"maps"`
}

// utc normaliza para UTC, como o contrato exige (o driver devolve no fuso local).
func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func apiError(c fiber.Ctx, status int, code, msg string) error {
	return c.Status(status).JSON(errorBody(code, msg))
}

// errorBody é o formato de erro do contrato, usado no JSON e no evento error do SSE.
func errorBody(code, msg string) fiber.Map {
	return fiber.Map{"error": fiber.Map{"code": code, "message": msg}}
}

func toTeam(t models.Team) teamJSON {
	return teamJSON{t.Slug, t.Name, t.Tag, t.LogoURL, t.CountryCode}
}

func toMatch(m models.MatchDetail) matchJSON {
	slug := func(id *uint) *string {
		switch {
		case id == nil:
			return nil
		case *id == m.Team1.ID:
			return &m.Team1.Slug
		case *id == m.Team2.ID:
			return &m.Team2.Slug
		}
		return nil
	}
	maps := make([]mapJSON, len(m.Maps))
	for i, mm := range m.Maps {
		maps[i] = mapJSON{mm.MapNumber, mm.MapName, mm.Team1Score, mm.Team2Score, slug(mm.WinnerTeamID), slug(mm.PickTeamID)}
	}
	return matchJSON{m.ID, eventRefJSON{m.Event.Slug, m.Event.Name}, m.StageName, m.BestOf, utc(m.StartsAt),
		toTeam(m.Team1), toTeam(m.Team2), m.Team1Score, m.Team2Score, slug(m.WinnerTeamID), maps}
}

func toMatches(ms []models.MatchDetail) []matchJSON {
	out := make([]matchJSON, len(ms))
	for i, m := range ms {
		out[i] = toMatch(m)
	}
	return out
}

// notFound responde o 404 do contrato; qualquer outro erro vira 500 pelo handler global.
func notFound(c fiber.Ctx, err error, code, msg string) (handled bool, _ error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, apiError(c, fiber.StatusNotFound, code, msg)
	}
	return err != nil, err
}

type standingGroup struct {
	Placement     string     `json:"placement"`
	PlacementFrom *int       `json:"placementFrom"`
	PlacementTo   *int       `json:"placementTo"`
	Prize         int64      `json:"prize"`
	Currency      string     `json:"currency"`
	Teams         []teamJSON `json:"teams"`
}

func (h *CS2Controller) Standings(c fiber.Ctx) error {
	ev, err := models.FindEventBySlug(h.DB, c.Params("slug"))
	if done, err := notFound(c, err, "EVENT_NOT_FOUND", "evento não encontrado"); done {
		return err
	}
	rows, err := models.EventStandings(h.DB, ev.ID)
	if err != nil {
		return err
	}
	groups := []standingGroup{}
	for _, r := range rows {
		if n := len(groups); n == 0 || !samePlacement(groups[n-1], r) {
			groups = append(groups, standingGroup{r.PlacementLabel, r.PlacementFrom, r.PlacementTo, r.Prize, r.PrizeCurrency, []teamJSON{}})
		}
		g := &groups[len(groups)-1]
		g.Teams = append(g.Teams, toTeam(r.Team))
	}
	return c.JSON(fiber.Map{
		"event": fiber.Map{"slug": ev.Slug, "name": ev.Name, "startsAt": utc(ev.StartsAt), "endsAt": utc(ev.EndsAt),
			"location": ev.Location, "prizePool": ev.PrizePool, "currency": ev.Currency},
		"standings": groups,
	})
}

func samePlacement(g standingGroup, r models.StandingRow) bool {
	eq := func(a, b *int) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }
	return eq(g.PlacementFrom, r.PlacementFrom) && eq(g.PlacementTo, r.PlacementTo)
}

// intQuery lê um inteiro da query; ausente devolve def.
func intQuery(c fiber.Ctx, key string, def, min, max int) (int, bool) {
	s := c.Query(key)
	if s == "" {
		return def, true
	}
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= min && n <= max
}

func (h *CS2Controller) Matches(c fiber.Ctx) error {
	page, ok1 := intQuery(c, "page", 1, 1, math.MaxInt32)
	perPage, ok2 := intQuery(c, "perPage", 20, 1, 100)
	if !ok1 || !ok2 {
		return apiError(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "page deve ser >= 1 e perPage deve estar entre 1 e 100")
	}
	f := models.MatchFilter{Limit: perPage, Offset: (page - 1) * perPage}
	if slug := c.Query("event"); slug != "" {
		ev, err := models.FindEventBySlug(h.DB, slug)
		if done, err := notFound(c, err, "EVENT_NOT_FOUND", "evento não encontrado"); done {
			return err
		}
		f.EventID = &ev.ID
	}
	if slug := c.Query("team"); slug != "" {
		tm, err := models.FindTeamBySlug(h.DB, slug)
		if done, err := notFound(c, err, "TEAM_NOT_FOUND", "equipe não encontrada"); done {
			return err
		}
		f.TeamID = &tm.ID
	}
	ms, total, err := models.ListMatches(h.DB, f)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"matches": toMatches(ms), "total": total, "page": page, "perPage": perPage,
		"totalPages": (total + int64(perPage) - 1) / int64(perPage)})
}

func (h *CS2Controller) Events(c fiber.Ctx) error {
	evs, err := models.ListEvents(h.DB)
	if err != nil {
		return err
	}
	out := make([]fiber.Map, len(evs))
	for i, e := range evs {
		out[i] = fiber.Map{"slug": e.Slug, "name": e.Name, "startsAt": utc(e.StartsAt), "endsAt": utc(e.EndsAt),
			"location": e.Location, "prizePool": e.PrizePool, "currency": e.Currency}
	}
	return c.JSON(fiber.Map{"events": out})
}

type teamEventJSON struct {
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Placement     string `json:"placement"`
	PlacementFrom *int   `json:"placementFrom"`
	PlacementTo   *int   `json:"placementTo"`
	Prize         int64  `json:"prize"`
	Currency      string `json:"currency"`
}

func (h *CS2Controller) Team(c fiber.Ctx) error {
	tm, err := models.FindTeamBySlug(h.DB, c.Params("slug"))
	if done, err := notFound(c, err, "TEAM_NOT_FOUND", "equipe não encontrada"); done {
		return err
	}
	wins, losses, err := models.TeamRecord(h.DB, tm.ID)
	if err != nil {
		return err
	}
	evs, err := models.TeamEvents(h.DB, tm.ID)
	if err != nil {
		return err
	}
	events := make([]teamEventJSON, len(evs))
	for i, e := range evs {
		events[i] = teamEventJSON{e.Slug, e.Name, e.PlacementLabel, e.PlacementFrom, e.PlacementTo, e.Prize, e.PrizeCurrency}
	}
	ms, _, err := models.ListMatches(h.DB, models.MatchFilter{TeamID: &tm.ID})
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"team":    toTeam(*tm),
		"record":  fiber.Map{"wins": wins, "losses": losses},
		"events":  events,
		"matches": toMatches(ms),
	})
}
