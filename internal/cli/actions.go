package cli

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"time"

	"first-brick/internal/core/doctype"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func RunMigrations(databaseURL, migrationsPath, direction string, out io.Writer) error {
	database, err := openGooseDB(databaseURL)
	if err != nil {
		return err
	}
	defer database.Close()

	goose.SetBaseFS(nil)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	switch direction {
	case "up":
		fmt.Fprintf(out, "Running migrations up from %s\n", migrationsPath)
		return goose.Up(database, migrationsPath)
	case "down":
		fmt.Fprintf(out, "Rolling back one migration from %s\n", migrationsPath)
		return goose.Down(database, migrationsPath)
	case "status":
		fmt.Fprintf(out, "Migration status for %s\n", migrationsPath)
		return goose.Status(database, migrationsPath)
	default:
		return fmt.Errorf("unknown migration action %q", direction)
	}
}

func SyncDocTypes(databaseURL, modulesPath string, out io.Writer) (int, int, error) {
	database, err := connectPool(databaseURL)
	if err != nil {
		return 0, 0, err
	}
	defer database.Close()

	syncer := doctype.NewSyncer(database)
	results, err := syncer.SyncAll(modulesPath)
	if err != nil {
		return 0, 0, err
	}

	successCount := 0
	failedCount := 0

	fmt.Fprintln(out, "DocType Sync Results")
	fmt.Fprintln(out, "--------------------")

	for _, result := range results {
		fmt.Fprintf(out, "[%s] %s - %s\n", result.Status, result.DocType, result.FilePath)
		if result.Message != "" {
			fmt.Fprintf(out, "      %s\n", result.Message)
		}

		if result.Status == "success" {
			successCount++
		} else {
			failedCount++
		}
	}

	fmt.Fprintln(out, "--------------------")
	fmt.Fprintf(out, "Success: %d\n", successCount)
	fmt.Fprintf(out, "Failed:  %d\n", failedCount)

	return successCount, failedCount, nil
}

func openGooseDB(databaseURL string) (*sql.DB, error) {
	database, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}

	if err := database.Ping(); err != nil {
		_ = database.Close()
		return nil, err
	}

	return database, nil
}

func connectPool(databaseURL string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
