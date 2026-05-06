package cli

import (
	"context"
	"fmt"
	"time"

	"first-brick/internal/config"
	"first-brick/internal/control"
	fbdb "first-brick/internal/db"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"
)

func newStatusCommand(opts *Options) *cobra.Command {
	var siteName string

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show First Brick project status",
		RunE: func(cmd *cobra.Command, args []string) error {
			if siteName != "" {
				return runSiteStatus(cmd, opts, siteName)
			}
			return runStatus(cmd, opts)
		},
	}

	statusCmd.Flags().StringVar(&siteName, "site", "", "Registered site name to inspect")

	return statusCmd
}

func runStatus(cmd *cobra.Command, opts *Options) error {
	out := cmd.OutOrStdout()
	cfg := config.Load()

	fmt.Fprintf(out, "App: %s\n", cfg.AppName)
	fmt.Fprintf(out, "Port: %s\n", opts.AppPort)
	fmt.Fprintf(out, "Modules path: %s (%s)\n", opts.ModulesPath, existsLabel(opts.ModulesPath))
	fmt.Fprintf(out, "Migrations path: %s (%s)\n", opts.MigrationsPath, existsLabel(opts.MigrationsPath))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, opts.DatabaseURL)
	if err != nil {
		fmt.Fprintf(out, "Database: failed (%s)\n", err)
		return nil
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		fmt.Fprintf(out, "Database: failed (%s)\n", err)
		return nil
	}

	fmt.Fprintln(out, "Database: OK")

	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM core_doctype WHERE module = 'Core'`).Scan(&count); err != nil {
		fmt.Fprintf(out, "Core DocTypes synced: unavailable (%s)\n", err)
	} else {
		fmt.Fprintf(out, "Core DocTypes synced: %d\n", count)
	}

	if err := runMigration(opts, "status", out); err != nil {
		fmt.Fprintf(out, "Migration status: unavailable (%s)\n", err)
	}

	return nil
}

func runSiteStatus(cmd *cobra.Command, opts *Options, siteName string) error {
	out := cmd.OutOrStdout()
	cfg := config.Load()

	fmt.Fprintf(out, "App: %s\n", cfg.AppName)
	fmt.Fprintf(out, "Port: %s\n", opts.AppPort)
	fmt.Fprintf(out, "Site: %s\n", siteName)
	fmt.Fprintf(out, "Control database: ")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	controlPool, err := pgxpool.New(ctx, opts.ControlDatabaseURL)
	if err != nil {
		fmt.Fprintf(out, "failed (%s)\n", err)
		return nil
	}
	defer controlPool.Close()

	if err := controlPool.Ping(ctx); err != nil {
		fmt.Fprintf(out, "failed (%s)\n", err)
		return nil
	}
	fmt.Fprintln(out, "OK")

	site, err := control.GetSite(opts.ControlDatabaseURL, siteName)
	if err != nil {
		fmt.Fprintf(out, "Site registry: not found (%s)\n", err)
		return nil
	}

	fmt.Fprintf(out, "Site registry: found\n")
	fmt.Fprintf(out, "Site status: %s\n", site.Status)
	fmt.Fprintf(out, "Site database name: %s\n", site.DatabaseName)

	siteURL, err := fbdb.BuildDatabaseURLFromBase(opts.PostgresAdminURL, site.DatabaseName)
	if err != nil {
		fmt.Fprintf(out, "Site database: failed (%s)\n", err)
		return nil
	}

	sitePool, err := pgxpool.New(ctx, siteURL)
	if err != nil {
		fmt.Fprintf(out, "Site database: failed (%s)\n", err)
		return nil
	}
	defer sitePool.Close()

	if err := sitePool.Ping(ctx); err != nil {
		fmt.Fprintf(out, "Site database: failed (%s)\n", err)
		return nil
	}

	fmt.Fprintln(out, "Site database: OK")

	var count int
	if err := sitePool.QueryRow(ctx, `SELECT COUNT(*) FROM core_doctype`).Scan(&count); err != nil {
		fmt.Fprintf(out, "Site DocTypes synced: unavailable (%s)\n", err)
	} else {
		fmt.Fprintf(out, "Site DocTypes synced: %d\n", count)
	}

	return nil
}

func existsLabel(path string) string {
	if pathExists(path) {
		return "exists"
	}
	return "missing"
}
