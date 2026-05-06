package config

import "os"

type Config struct {
	AppName            string
	AppPort            string
	DatabaseURL        string
	PostgresAdminURL   string
	PostgresHost       string
	PostgresPort       string
	PostgresAdminUser  string
	PostgresAdminPass  string
	ControlDatabaseURL string
	DatabaseMode       string
	SiteName           string
	SiteDatabaseName   string
}

func Load() Config {
	return Config{
		AppName: "First Brick API",
		AppPort: getEnv("APP_PORT", "8080"),
		DatabaseURL: getEnv(
			"DATABASE_URL",
			"postgres://door:door@localhost:5432/door_app?sslmode=disable",
		),
		PostgresAdminURL: getEnv(
			"POSTGRES_ADMIN_URL",
			"postgres://door:door@localhost:5432/postgres?sslmode=disable",
		),
		PostgresHost:      getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:      getEnv("POSTGRES_PORT", "5432"),
		PostgresAdminUser: getEnv("POSTGRES_ADMIN_USER", "door"),
		PostgresAdminPass: getEnv("POSTGRES_ADMIN_PASSWORD", "door"),
		ControlDatabaseURL: getEnv(
			"CONTROL_DATABASE_URL",
			"postgres://door:door@localhost:5432/first_brick_control?sslmode=disable",
		),
		DatabaseMode: "default",
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
