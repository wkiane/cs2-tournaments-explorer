// Comando eval: faz perguntas com gabarito ao agente real (LLM + ferramentas + Postgres de dev)
// e mede as respostas. Gasta cota do LLM; por isso não faz parte do `make test`.
// Uso: make eval [MODEL=a,b] [CASE=id]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/config"
	"github.com/willa/claude_tempplate/backend/internal/database"
	"github.com/willa/claude_tempplate/backend/internal/eval"
)

const caseTimeout = 60 * time.Second // o mesmo da API: o que estoura aqui estoura para o usuário

func main() {
	models := flag.String("model", "", "modelos separados por vírgula (padrão: LLM_MODEL)")
	only := flag.String("case", "", "roda só o caso com este id")
	flag.Parse()

	_ = godotenv.Load()
	cases, err := eval.Load()
	if err != nil {
		log.Fatal(err)
	}
	if *only != "" {
		i := slices.IndexFunc(cases, func(c eval.Case) bool { return c.ID == *only })
		if i < 0 {
			log.Fatalf("eval: caso %q não existe", *only)
		}
		cases = cases[i : i+1]
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.OpenCodeAPIKey == "" {
		log.Fatal("OPENCODE_API_KEY obrigatória")
	}
	names := strings.FieldsFunc(*models, func(r rune) bool { return r == ',' || r == ' ' })
	if len(names) == 0 {
		names = []string{cfg.LLMModel}
	}
	db, err := database.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer database.ClosePostgres(db)
	// ConnectPostgres não falha com o banco fora; testamos antes de chamar o LLM.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := (database.PostgresPinger{DB: db}).Ping(ctx); err != nil {
		log.Fatalf("eval: Postgres indisponível: %v", err)
	}
	if err := eval.CheckData(ctx, db); err != nil {
		log.Fatal(err)
	}

	var sums []eval.Summary
	answered := 0
	for _, model := range names {
		fmt.Printf("\n== %s (%d casos) ==\n", model, len(cases))
		// cliente novo por modelo: a contagem de tokens começa do zero
		llm := agent.NewOpenAI(cfg.OpenCodeBaseURL, cfg.OpenCodeAPIKey, model)
		s := eval.Run(context.Background(), agent.New(llm, db), cases, caseTimeout, os.Stdout)
		s.Model = model
		if u, ok := llm.(agent.UsageReporter); ok {
			s.InputTokens, s.OutputTokens = u.Usage()
		}
		sums = append(sums, s)
		answered += s.Total - s.Errors
	}
	eval.PrintSummary(os.Stdout, sums)
	// Resposta errada é resultado da medição, não falha do comando.
	if answered == 0 {
		database.ClosePostgres(db)
		log.Fatal("eval: todos os casos deram ERRO")
	}
}
