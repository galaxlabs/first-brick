package control

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func BootstrapControlDB(controlURL string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, controlURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return err
	}

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS fb_sites (
			id BIGSERIAL PRIMARY KEY,
			site_name TEXT NOT NULL UNIQUE,
			database_name TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS fb_installation_log (
			id BIGSERIAL PRIMARY KEY,
			site_name TEXT,
			database_name TEXT,
			action TEXT NOT NULL,
			status TEXT NOT NULL,
			message TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS fb_site_domains (
			id BIGSERIAL PRIMARY KEY,
			site_name TEXT NOT NULL,
			domain TEXT NOT NULL UNIQUE,
			is_primary BOOLEAN NOT NULL DEFAULT FALSE,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)

	return err
}
