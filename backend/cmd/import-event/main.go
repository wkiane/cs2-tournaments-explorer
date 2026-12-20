// Comando import-event: importa eventos de CS2 da Cito API para o Postgres.
// Uso: import-event slug1,slug2   (REFRESH=1 ignora o cache; CITO_MAX_CALLS limita as chamadas, padrão 20)
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/willa/claude_tempplate/backend/internal/cito"
	"github.com/willa/claude_tempplate/backend/internal/config"
	"github.com/willa/claude_tempplate/backend/internal/database"
	"github.com/willa/claude_tempplate/backend/internal/importer"
)

func main() {
	_ = godotenv.Load()
	if len(os.Args) != 2 || strings.TrimSpace(os.Args[1]) == "" {
		log.Fatal("uso: make import-event EVENT=slug1,slug2")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.CitoAPIKey == "" {
		log.Fatal("CITO_API_KEY obrigatória")
	}
	maxCalls := 20
	if v := os.Getenv("CITO_MAX_CALLS"); v != "" {
		if maxCalls, err = strconv.Atoi(v); err != nil {
			log.Fatal("CITO_MAX_CALLS inválida")
		}
	}
	db, err := database.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer database.ClosePostgres(db)

	// 6 s entre chamadas respeita o limite de ~10 req/min do plano Free.
	api := &cito.Client{BaseURL: cito.DefaultBaseURL, APIKey: cfg.CitoAPIKey, Interval: 6 * time.Second,
		MaxCalls: maxCalls, Retry429: 15 * time.Second}
	imp := &importer.Importer{DB: db, API: api, Refresh: os.Getenv("REFRESH") == "1"}

	var total importer.Stats
	var runErr error
	for _, slug := range strings.Split(os.Args[1], ",") {
		slug = strings.TrimSpace(slug)
		if slug == "" {
			continue
		}
		var st importer.Stats
		if st, runErr = imp.ImportEvent(context.Background(), slug); runErr != nil {
			runErr = fmt.Errorf("%s: %w", slug, runErr)
			break
		}
		total.Cached += st.Cached
		total.Events += st.Events
		total.Teams += st.Teams
		total.Matches += st.Matches
		total.Maps += st.Maps
		total.Skipped += st.Skipped
	}
	fmt.Printf("chamadas à API: %d | respostas do cache: %d\neventos: %d | equipes: %d | partidas: %d | mapas: %d | partidas puladas (TBD): %d\n",
		api.Calls, total.Cached, total.Events, total.Teams, total.Matches, total.Maps, total.Skipped)
	if runErr != nil {
		log.Fatal(runErr)
	}
}
