package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/config"
	"github.com/willa/claude_tempplate/backend/internal/controllers"
	"github.com/willa/claude_tempplate/backend/internal/database"
	"github.com/willa/claude_tempplate/backend/internal/middleware"
	"github.com/willa/claude_tempplate/backend/internal/routes"
)

func main() {
	// .env é opcional: em produção as variáveis vêm do ambiente.
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer database.ClosePostgres(db)

	rdb := database.ConnectRedis(cfg.RedisAddr)
	defer rdb.Close()

	var chat controllers.ChatRunner // nil sem chave: só /messages responde 503
	if cfg.OpenCodeAPIKey != "" {
		chat = agent.New(agent.NewOpenAI(cfg.OpenCodeBaseURL, cfg.OpenCodeAPIKey, cfg.LLMModel), db)
	}

	app := routes.New(routes.Deps{
		DB:          database.PostgresPinger{DB: db},
		Redis:       database.RedisPinger{Client: rdb},
		CORSOrigins: cfg.CORSOrigins,
		GORM:        db,
		Chat:        chat,
		RateLimit: middleware.RateLimit(middleware.RateLimitConfig{
			Redis: rdb, Prefix: cfg.RedisPrefix,
			PerMinute: cfg.ChatLimitPerMinute, PerDay: cfg.ChatLimitPerDay, GlobalPerDay: cfg.ChatLimitGlobalPerDay,
		}),
	})

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		<-quit
		_ = app.Shutdown()
	}()

	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
