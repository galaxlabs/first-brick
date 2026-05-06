package http

import (
	"first-brick/internal/auth"
	"first-brick/internal/config"
	coreapi "first-brick/internal/core/api"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterRoutes(app *fiber.App, database *pgxpool.Pool, cfg config.Config) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"app":     "first-brick",
			"message": "API server is running",
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	app.Static("/public", "./public")

	app.Get("/desk", func(c *fiber.Ctx) error {
		return c.SendFile("./public/index.html")
	})

	api := app.Group("/api")

	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "API root is working",
		})
	})

	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"scope":  "api",
		})
	})

	api.Get("/version", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":    "first-brick",
			"version": "0.0.1",
			"stage":   "foundation",
		})
	})

	api.Get("/site-info", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"mode":          cfg.DatabaseMode,
			"site_name":     firstString(c.Locals("site_name"), cfg.SiteName),
			"domain":        firstString(c.Locals("site_domain"), ""),
			"database_name": firstString(c.Locals("site_database"), cfg.SiteDatabaseName),
		})
	})

	authService := auth.NewService(database)
	authHandler := auth.NewHandler(authService)

	authGroup := api.Group("/auth")
	auth.RegisterRoutes(authGroup, authHandler)

	coreHandler := coreapi.NewHandler(database)

	coreGroup := api.Group("/core")
	coreapi.RegisterRoutes(coreGroup, coreHandler)
}

func firstString(value any, fallback string) string {
	if text, ok := value.(string); ok && text != "" {
		return text
	}
	return fallback
}
