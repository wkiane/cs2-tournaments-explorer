// Package routes monta o app Fiber e registra as rotas sob /api.
package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/willa/claude_tempplate/backend/internal/controllers"
	"github.com/willa/claude_tempplate/backend/internal/middleware"
)

type Deps struct {
	DB          controllers.Pinger
	Redis       controllers.Pinger
	CORSOrigins []string
}

func New(d Deps) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{AllowOrigins: d.CORSOrigins}))

	api := app.Group("/api")

	health := &controllers.HealthController{DB: d.DB, Redis: d.Redis}
	api.Get("/health", health.Show)

	// Qualquer rota não registrada cai aqui e sai no formato de erro padrão.
	app.Use(func(fiber.Ctx) error { return fiber.ErrNotFound })

	return app
}
