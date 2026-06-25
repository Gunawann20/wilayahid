package api

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"wilayahid/internal/api/handlers"
	"wilayahid/internal/config"
	"wilayahid/internal/services"
)

func NewRouter(cfg *config.Config, service *services.Service) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "WilayahID API",
	})

	app.Use(recover.New())
	app.Use(requestid.New())

	if cfg.API.RateLimit > 0 {
		app.Use(limiter.New(limiter.Config{
			Max:        cfg.API.RateLimit,
			Expiration: time.Minute,
		}))
	}

	h := handlers.New(service)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	v1 := app.Group("/v1")
	v1.Get("/provinces", h.Provinces)
	v1.Get("/provinces/:id/regencies", h.Regencies)
	v1.Get("/regencies/:id/districts", h.Districts)
	v1.Get("/districts/:id/villages", h.Villages)
	v1.Get("/search", h.Search)
	v1.Get("/version", h.Version)
	v1.Get("/tree", h.Tree)
	v1.Get("/ancestors", h.Ancestors)
	v1.Get("/openapi.json", h.OpenAPI)
	v1.Get("/docs", h.Docs)

	return app
}
