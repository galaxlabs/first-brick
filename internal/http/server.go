package http

import (
	"first-brick/internal/config"
	"first-brick/internal/tenant"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	App            *fiber.App
	DB             *pgxpool.Pool
	Cfg            config.Config
	TenantResolver *tenant.Resolver
	TenantPools    *tenant.PoolManager
}

func NewServer(cfg config.Config, database *pgxpool.Pool) *Server {
	app := fiber.New(fiber.Config{
		AppName: cfg.AppName,
	})

	s := &Server{
		App: app,
		DB:  database,
		Cfg: cfg,
	}

	if cfg.DatabaseMode == "multi_site" {
		resolver, err := tenant.NewResolver(cfg.ControlDatabaseURL, cfg.PostgresAdminURL)
		if err == nil {
			pools := tenant.NewPoolManager()
			s.TenantResolver = resolver
			s.TenantPools = pools
			app.Use(tenant.Middleware(resolver, pools))
		} else {
			app.Use(func(c *fiber.Ctx) error {
				return c.Status(500).JSON(fiber.Map{
					"error": "Multi-site resolver is not available",
				})
			})
		}
	}

	RegisterRoutes(app, database, cfg)

	return s
}

func (s *Server) Close() {
	if s.TenantResolver != nil {
		s.TenantResolver.Close()
	}
	if s.TenantPools != nil {
		s.TenantPools.CloseAll()
	}
}
