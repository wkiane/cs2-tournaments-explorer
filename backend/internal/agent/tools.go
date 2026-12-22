// Package agent implementa o chat com tool calling sobre os dados CS2 (só leitura).
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3/log"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
)

const (
	maxResultBytes = 8 * 1024
	defaultLimit   = 10
	maxLimit       = 20
	dateFmt        = "2006-01-02"
)

type toolDef struct {
	name, desc string
	props      map[string]any
	required   []string
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

var toolDefs = []toolDef{
	{name: "list_events", desc: "Lista os eventos (campeonatos) disponíveis, mais recente primeiro."},
	{name: "get_standings", desc: "Classificação final de um evento, com colocação e premiação.",
		props: map[string]any{"event": str("slug do evento, obtido em list_events")}, required: []string{"event"}},
	{name: "search_matches", desc: "Busca partidas, mais recente primeiro, com placar e mapas. Cada mapa tem score (ordem team1-team2), winner e pickedBy (slugs; \"decider\" = mapa decisivo, sem pick).",
		props: map[string]any{
			"event": str("slug do evento"),
			"team":  str("slug da equipe"),
			"stage": str("trecho do nome da fase, ex: Grand final"),
			"limit": map[string]any{"type": "integer", "description": "padrão 10, máximo 20"},
		}},
	{name: "get_team", desc: "Dados de uma equipe: campanha (vitórias e derrotas) e eventos disputados.",
		props: map[string]any{"team": str("slug da equipe")}, required: []string{"team"}},
}

// ToolNames lista as ferramentas existentes (o eval valida o gabarito contra ela).
func ToolNames() []string {
	names := make([]string, len(toolDefs))
	for i, d := range toolDefs {
		names[i] = d.name
	}
	return names
}

// RunTool executa uma ferramenta e devolve o resultado como JSON compacto (até 8KB).
// Qualquer falha vira texto "erro: ..." para o modelo corrigir a chamada.
func RunTool(ctx context.Context, db *gorm.DB, name, args string) string {
	out, err := runTool(db.WithContext(ctx), name, args)
	if err != nil {
		return "erro: " + err.Error()
	}
	b, _ := json.Marshal(out)
	return truncate(string(b))
}

func truncate(s string) string {
	if len(s) <= maxResultBytes {
		return s
	}
	cut := maxResultBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + `... [truncado]`
}

func runTool(db *gorm.DB, name, args string) (any, error) {
	var a struct {
		Event, Team, Stage string
		Limit              *int
	}
	if strings.TrimSpace(args) == "" {
		args = "{}"
	}
	if err := json.Unmarshal([]byte(args), &a); err != nil {
		return nil, errors.New("argumentos inválidos: JSON esperado")
	}
	switch name {
	case "list_events":
		return listEvents(db)
	case "get_standings":
		if a.Event == "" {
			return nil, errors.New("argumento obrigatório: event")
		}
		return standings(db, a.Event)
	case "search_matches":
		return searchMatches(db, a.Event, a.Team, a.Stage, a.Limit)
	case "get_team":
		if a.Team == "" {
			return nil, errors.New("argumento obrigatório: team")
		}
		return team(db, a.Team)
	}
	return nil, fmt.Errorf("ferramenta desconhecida: %s", name)
}

func listEvents(db *gorm.DB) (any, error) {
	evs, err := models.ListEvents(db)
	if err != nil {
		return nil, dbErr(err)
	}
	out := make([]map[string]any, len(evs))
	for i, e := range evs {
		m := map[string]any{"slug": e.Slug, "name": e.Name, "location": e.Location}
		if e.StartsAt != nil {
			m["startsAt"] = e.StartsAt.UTC().Format(dateFmt)
		}
		if e.EndsAt != nil {
			m["endsAt"] = e.EndsAt.UTC().Format(dateFmt)
		}
		out[i] = m
	}
	return out, nil
}

func standings(db *gorm.DB, slug string) (any, error) {
	ev, err := models.FindEventBySlug(db, slug)
	if err != nil {
		return nil, lookupErr(err, "evento não encontrado: "+slug)
	}
	rows, err := models.EventStandings(db, ev.ID)
	if err != nil {
		return nil, dbErr(err)
	}
	out := make([]map[string]any, len(rows))
	for i, r := range rows {
		out[i] = map[string]any{"placement": r.PlacementLabel, "team": r.Team.Name, "slug": r.Team.Slug, "prize": r.Prize, "currency": r.PrizeCurrency}
	}
	return map[string]any{"event": ev.Name, "standings": out}, nil
}

// mapOut é struct (não map) para manter a ordem das chaves no JSON.
type mapOut struct {
	Map      string `json:"map"`
	Score    string `json:"score"`
	Winner   string `json:"winner,omitempty"`
	PickedBy string `json:"pickedBy"`
}

func searchMatches(db *gorm.DB, event, team, stage string, limit *int) (any, error) {
	n := defaultLimit
	if limit != nil {
		if *limit < 1 {
			return nil, errors.New("limit deve ser >= 1")
		}
		n = min(*limit, maxLimit)
	}
	f := models.MatchFilter{Stage: stage, Limit: n}
	if event != "" {
		ev, err := models.FindEventBySlug(db, event)
		if err != nil {
			return nil, lookupErr(err, "evento não encontrado: "+event)
		}
		f.EventID = &ev.ID
	}
	if team != "" {
		tm, err := models.FindTeamBySlug(db, team)
		if err != nil {
			return nil, lookupErr(err, "equipe não encontrada: "+team)
		}
		f.TeamID = &tm.ID
	}
	ms, total, err := models.ListMatches(db, f)
	if err != nil {
		return nil, dbErr(err)
	}
	out := make([]map[string]any, len(ms))
	for i, m := range ms {
		slug := map[uint]string{m.Team1ID: m.Team1.Slug, m.Team2ID: m.Team2.Slug}
		maps := make([]mapOut, len(m.Maps))
		for j, mm := range m.Maps {
			picked := "decider"
			if mm.PickTeamID != nil {
				picked = slug[*mm.PickTeamID]
			}
			// score na ordem team1-team2; winner e pickedBy são slugs
			maps[j] = mapOut{Map: mm.MapName, Score: fmt.Sprintf("%d-%d", mm.Team1Score, mm.Team2Score), PickedBy: picked}
			if mm.WinnerTeamID != nil {
				maps[j].Winner = slug[*mm.WinnerTeamID]
			}
		}
		row := map[string]any{"event": m.Event.Name, "stage": m.StageName, "team1": m.Team1.Name, "team2": m.Team2.Name,
			"score": fmt.Sprintf("%dx%d", m.Team1Score, m.Team2Score), "bestOf": m.BestOf, "maps": maps}
		if m.StartsAt != nil {
			row["date"] = m.StartsAt.UTC().Format(dateFmt)
		}
		switch {
		case m.WinnerTeamID == nil:
		case *m.WinnerTeamID == m.Team1ID:
			row["winner"] = m.Team1.Name
		case *m.WinnerTeamID == m.Team2ID:
			row["winner"] = m.Team2.Name
		}
		out[i] = row
	}
	return map[string]any{"total": total, "matches": out}, nil
}

func team(db *gorm.DB, slug string) (any, error) {
	tm, err := models.FindTeamBySlug(db, slug)
	if err != nil {
		return nil, lookupErr(err, "equipe não encontrada: "+slug)
	}
	wins, losses, err := models.TeamRecord(db, tm.ID)
	if err != nil {
		return nil, dbErr(err)
	}
	evs, err := models.TeamEvents(db, tm.ID)
	if err != nil {
		return nil, dbErr(err)
	}
	events := make([]map[string]any, len(evs))
	for i, e := range evs {
		events[i] = map[string]any{"slug": e.Slug, "name": e.Name, "placement": e.PlacementLabel, "prize": e.Prize, "currency": e.PrizeCurrency}
	}
	return map[string]any{"name": tm.Name, "slug": tm.Slug, "country": tm.CountryCode, "wins": wins, "losses": losses, "events": events}, nil
}

// lookupErr troca "não achou" pela mensagem para o modelo; erro de banco continua opaco.
func lookupErr(err error, msg string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New(msg)
	}
	return dbErr(err)
}

// dbErr loga o erro real e devolve ao modelo só uma mensagem genérica.
func dbErr(err error) error {
	log.Errorf("agent: tool: %v", err)
	return errors.New("falha ao consultar o banco")
}
