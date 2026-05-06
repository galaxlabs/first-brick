package tenant

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	LocalSiteName     = "site_name"
	LocalSiteDomain   = "site_domain"
	LocalSiteDatabase = "site_database"
	LocalDB           = "db"
)

func Middleware(resolver *Resolver, pools *PoolManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		info, err := resolver.ResolveHost(c.Hostname())
		if err != nil {
			return c.Status(404).JSON(fiber.Map{
				"error": "Site not found for host",
				"host":  c.Hostname(),
			})
		}

		pool, err := pools.GetPool(info.DatabaseURL)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Failed to connect to site database",
				"site":  info.SiteName,
			})
		}

		c.Locals(LocalSiteName, info.SiteName)
		c.Locals(LocalSiteDomain, info.Domain)
		c.Locals(LocalSiteDatabase, info.DatabaseName)
		c.Locals(LocalDB, pool)

		return c.Next()
	}
}

func GetDB(c *fiber.Ctx, fallback *pgxpool.Pool) (*pgxpool.Pool, error) {
	if value := c.Locals(LocalDB); value != nil {
		if pool, ok := value.(*pgxpool.Pool); ok && pool != nil {
			return pool, nil
		}
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, fiber.NewError(fiber.StatusInternalServerError, "database connection is not available")
}
