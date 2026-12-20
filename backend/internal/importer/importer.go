// Package importer grava um evento da Cito (partidas, mapas, equipes e colocação) no Postgres.
package importer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/models"
)

// Fetcher é o que o importador precisa do cliente HTTP (facilita o fake nos testes).
type Fetcher interface {
	Get(ctx context.Context, path string) ([]byte, error)
}

type Importer struct {
	DB      *gorm.DB
	API     Fetcher
	Refresh bool // ignora o cache em api_raw
}

type Stats struct {
	Fetched, Cached              int // respostas vindas da API / do cache
	Events, Teams, Matches, Maps int
	Skipped                      int // partidas sem os dois times definidos (TBD)
}

type teamJSON struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	TeamTag     string `json:"teamTag"`
	LogoURL     string `json:"logoUrl"`
	CountryCode string `json:"countryCode"`
}

type matchesResp struct {
	Data []struct {
		ID           string     `json:"id"`
		StageName    string     `json:"stageName"`
		BestOf       int        `json:"bestOf"`
		Status       string     `json:"status"`
		StartsAt     *time.Time `json:"startsAt"`
		Team1        *teamJSON  `json:"team1"`
		Team2        *teamJSON  `json:"team2"`
		Team1Score   int        `json:"team1Score"`
		Team2Score   int        `json:"team2Score"`
		WinnerTeamID *string    `json:"winnerTeamId"`
		Maps         []struct {
			ID           string  `json:"id"`
			Status       string  `json:"status"`
			MapNumber    int     `json:"mapNumber"`
			MapName      string  `json:"mapName"`
			Team1Score   int     `json:"team1Score"`
			Team2Score   int     `json:"team2Score"`
			WinnerTeamID *string `json:"winnerTeamId"`
			PickTeamID   *string `json:"pickTeamId"`
		} `json:"maps"`
	} `json:"data"`
	Meta struct {
		HasNext bool `json:"hasNext"`
		Event   struct {
			ID        string     `json:"id"`
			Name      string     `json:"name"`
			Slug      string     `json:"slug"`
			Location  string     `json:"location"`
			PrizePool int64      `json:"prizePool"`
			Currency  string     `json:"currency"`
			Format    string     `json:"format"`
			Tier      string     `json:"tier"`
			Status    string     `json:"status"`
			StartsAt  *time.Time `json:"startsAt"`
			EndsAt    *time.Time `json:"endsAt"`
		} `json:"event"`
	} `json:"meta"`
}

type participantsResp struct {
	Meta struct {
		HasNext bool `json:"hasNext"`
	} `json:"meta"`
	Data struct {
		Teams []struct {
			TeamID         string `json:"teamId"`
			TeamName       string `json:"teamName"`
			Seed           *int   `json:"seed"`
			Placement      *int   `json:"placement"`
			PlacementTo    *int   `json:"placementTo"`
			PlacementLabel string `json:"placementLabel"`
			Prize          int64  `json:"prize"`
			PrizeCurrency  string `json:"prizeCurrency"`
		} `json:"teams"`
	} `json:"data"`
}

// ImportEvent busca (ou lê do cache) matches e participants do evento e faz upsert de tudo.
// As respostas são cacheadas antes dos upserts: se o banco falhar, a próxima execução custa 0 chamadas.
// shortcut: limit fixo (200 partidas / 250 equipes) sem paginar, suficiente para um major; paginar se um evento passar disso.
func (i *Importer) ImportEvent(ctx context.Context, slug string) (Stats, error) {
	var st Stats
	base := "/cs2/events/" + url.PathEscape(slug)
	rawMatches, err := i.fetch(ctx, base+"/matches?limit=200", &st)
	if err != nil {
		return st, err
	}
	rawParts, err := i.fetch(ctx, base+"/participants?limit=250", &st)
	if err != nil {
		return st, err
	}
	var mr matchesResp
	var pr participantsResp
	if err := json.Unmarshal(rawMatches, &mr); err != nil {
		return st, fmt.Errorf("importer: matches de %s inválido: %w", slug, err)
	}
	if err := json.Unmarshal(rawParts, &pr); err != nil {
		return st, fmt.Errorf("importer: participants de %s inválido: %w", slug, err)
	}
	if mr.Meta.HasNext || pr.Meta.HasNext {
		return st, fmt.Errorf("importer: %s tem mais páginas (meta.hasNext); o importador não pagina", slug)
	}
	if mr.Meta.Event.ID == "" {
		return st, fmt.Errorf("importer: evento %s sem meta.event na resposta", slug)
	}

	err = i.DB.Transaction(func(tx *gorm.DB) error {
		ev := mr.Meta.Event
		event := &models.Event{ExternalID: ev.ID, Name: ev.Name, Slug: ev.Slug, Location: ev.Location,
			PrizePool: ev.PrizePool, Currency: ev.Currency, Format: ev.Format, Tier: ev.Tier,
			Status: ev.Status, StartsAt: ev.StartsAt, EndsAt: ev.EndsAt}
		if err := models.UpsertEvent(tx, event); err != nil {
			return err
		}
		st.Events = 1

		teams := map[string]uint{} // external_id -> id
		upsertTeam := func(t *teamJSON) error {
			if _, ok := teams[t.ID]; ok {
				return nil
			}
			team := &models.Team{ExternalID: t.ID, Name: t.Name, Slug: t.Slug, Tag: t.TeamTag, LogoURL: t.LogoURL, CountryCode: t.CountryCode}
			if err := models.UpsertTeam(tx, team); err != nil {
				return err
			}
			teams[t.ID] = team.ID
			return nil
		}
		optID := func(ext *string) *uint {
			if ext == nil {
				return nil
			}
			id, ok := teams[*ext]
			if !ok {
				return nil
			}
			return &id
		}

		for _, m := range mr.Data {
			if m.Team1 == nil || m.Team2 == nil {
				st.Skipped++ // chave ainda sem os dois times definidos (TBD): nada a gravar
				continue
			}
			for _, t := range []*teamJSON{m.Team1, m.Team2} {
				if err := upsertTeam(t); err != nil {
					return err
				}
			}
			match := &models.Match{ExternalID: m.ID, EventID: event.ID, StageName: m.StageName, BestOf: m.BestOf,
				Status: m.Status, StartsAt: m.StartsAt, Team1ID: teams[m.Team1.ID], Team2ID: teams[m.Team2.ID],
				Team1Score: m.Team1Score, Team2Score: m.Team2Score, WinnerTeamID: optID(m.WinnerTeamID)}
			if err := models.UpsertMatch(tx, match); err != nil {
				return err
			}
			st.Matches++
			for _, mp := range m.Maps {
				if mp.Status != "completed" {
					continue // ex. "map_not_played": sem placar nem vencedor
				}
				err := models.UpsertMatchMap(tx, &models.MatchMap{ExternalID: mp.ID, MatchID: match.ID,
					MapNumber: mp.MapNumber, MapName: mp.MapName, Team1Score: mp.Team1Score, Team2Score: mp.Team2Score,
					WinnerTeamID: optID(mp.WinnerTeamID), PickTeamID: optID(mp.PickTeamID)})
				if err != nil {
					return err
				}
				st.Maps++
			}
		}

		for _, p := range pr.Data.Teams {
			if _, ok := teams[p.TeamID]; !ok {
				// Time sem partida: só nome. Se já existe de outro evento, não sobrescreve os dados dele.
				existing, err := models.FindTeamByExternalID(tx, p.TeamID)
				if errors.Is(err, gorm.ErrRecordNotFound) {
					err = upsertTeam(&teamJSON{ID: p.TeamID, Name: p.TeamName})
				} else if err == nil {
					teams[p.TeamID] = existing.ID
				}
				if err != nil {
					return err
				}
			}
			err := models.UpsertEventTeam(tx, &models.EventTeam{EventID: event.ID, TeamID: teams[p.TeamID],
				Seed: p.Seed, PlacementFrom: p.Placement, PlacementTo: p.PlacementTo,
				PlacementLabel: p.PlacementLabel, Prize: p.Prize, PrizeCurrency: p.PrizeCurrency})
			if err != nil {
				return err
			}
		}
		st.Teams = len(teams)
		return nil
	})
	return st, err
}

func (i *Importer) fetch(ctx context.Context, path string, st *Stats) ([]byte, error) {
	if !i.Refresh {
		raw, err := models.FindRaw(i.DB, path)
		if err == nil {
			st.Cached++
			return []byte(raw.Body), nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	body, err := i.API.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	var ok struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(body, &ok); err != nil || !ok.Success {
		return nil, fmt.Errorf("importer: resposta de %s sem success:true", path)
	}
	if err := models.SaveRaw(i.DB, path, string(body)); err != nil {
		return nil, err
	}
	st.Fetched++
	return body, nil
}
