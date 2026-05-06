package db

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var databaseNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func ConnectAdmin(adminURL string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultConnectTimeout)
	defer cancel()

	pool, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func DatabaseExists(ctx context.Context, adminPool *pgxpool.Pool, dbName string) (bool, error) {
	if err := ValidateDatabaseName(dbName); err != nil {
		return false, err
	}

	var exists bool
	err := adminPool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, dbName).Scan(&exists)
	return exists, err
}

func CreateDatabase(ctx context.Context, adminPool *pgxpool.Pool, dbName string) error {
	if err := ValidateDatabaseName(dbName); err != nil {
		return err
	}

	_, err := adminPool.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{dbName}.Sanitize())
	return err
}

func DropDatabase(ctx context.Context, adminPool *pgxpool.Pool, dbName string) error {
	if err := ValidateDatabaseName(dbName); err != nil {
		return err
	}

	_, err := adminPool.Exec(ctx, "DROP DATABASE "+pgx.Identifier{dbName}.Sanitize())
	return err
}

func ValidateDatabaseName(name string) error {
	if !databaseNamePattern.MatchString(name) {
		return fmt.Errorf("database name must use lowercase letters, numbers, and underscores, and cannot start with a number")
	}

	return nil
}

func BuildDatabaseURLFromBase(adminURL string, databaseName string) (string, error) {
	if err := ValidateDatabaseName(databaseName); err != nil {
		return "", err
	}

	parsed, err := url.Parse(adminURL)
	if err != nil {
		return "", err
	}

	parsed.Path = "/" + databaseName
	return parsed.String(), nil
}

func DatabaseNameFromURL(databaseURL string) (string, error) {
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		return "", err
	}

	name := strings.TrimPrefix(parsed.Path, "/")
	if name == "" {
		return "", fmt.Errorf("database URL does not include a database name")
	}

	if err := ValidateDatabaseName(name); err != nil {
		return "", err
	}

	return name, nil
}
