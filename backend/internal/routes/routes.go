// Package routes monta o app Fiber e registra as rotas sob /api.
package routes

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/controllers"
	"github.com/willa/claude_tempplate/backend/internal/middleware"
)

type Deps struct {
	DB          controllers.Pinger
	Redis       controllers.Pinger
	CORSOrigins []string
	GORM        *gorm.DB               // nil desliga as rotas CS2
	Chat        controllers.ChatRunner // nil = POST /conversations/:id/messages responde 503
	RateLimit   fiber.Handler          // nil = /messages responde 503 RATE_LIMIT_UNAVAILABLE (fail-closed)
}

func New(d Deps) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		// Cobre o stream do chat (60s de pergunta + 5s de gravação): cliente que para de ler não segura a goroutine para sempre.
		WriteTimeout: 70 * time.Second,
	})
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{AllowOrigins: d.CORSOrigins, ExposeHeaders: []string{fiber.HeaderRetryAfter}}))

	api := app.Group("/api")

	health := &controllers.HealthController{DB: d.DB, Redis: d.Redis}
	api.Get("/health", health.Show)

	if d.GORM != nil {
		cs2 := &controllers.CS2Controller{DB: d.GORM}
		api.Get("/events", cs2.Events)
		api.Get("/events/:slug/standings", cs2.Standings)
		api.Get("/matches", cs2.Matches)
		api.Get("/teams/:slug", cs2.Team)

		conv := &controllers.ConversationController{DB: d.GORM, Agent: d.Chat}
		api.Get("/conversations", conv.Index)
		api.Post("/conversations", conv.Create)
		api.Get("/conversations/:id", conv.Show)
		api.Delete("/conversations/:id", conv.Delete)
		limit := d.RateLimit
		if limit == nil {
			limit = middleware.RateLimitUnavailable()
		}
		api.Post("/conversations/:id/messages", limit, conv.SendMessage)
	}

	// Qualquer rota não registrada cai aqui e sai no formato de erro padrão.
	app.Use(func(fiber.Ctx) error { return fiber.ErrNotFound })

	return app
}
