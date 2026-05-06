package cli

import (
	"first-brick/internal/config"

	"github.com/spf13/cobra"
)

type Options struct {
	DatabaseURL        string
	PostgresAdminURL   string
	ControlDatabaseURL string
	AppPort            string
	ModulesPath        string
	MigrationsPath     string
}

func Execute() error {
	cfg := config.Load()
	opts := &Options{
		DatabaseURL:        cfg.DatabaseURL,
		PostgresAdminURL:   cfg.PostgresAdminURL,
		ControlDatabaseURL: cfg.ControlDatabaseURL,
		AppPort:            cfg.AppPort,
		ModulesPath:        "modules",
		MigrationsPath:     "migrations",
	}

	rootCmd := &cobra.Command{
		Use:   "first-brick",
		Short: "First Brick framework CLI",
		Long:  "First Brick framework CLI",
	}

	rootCmd.PersistentFlags().StringVar(&opts.DatabaseURL, "database-url", opts.DatabaseURL, "PostgreSQL database URL")
	rootCmd.PersistentFlags().StringVar(&opts.PostgresAdminURL, "postgres-admin-url", opts.PostgresAdminURL, "PostgreSQL admin database URL")
	rootCmd.PersistentFlags().StringVar(&opts.ControlDatabaseURL, "control-database-url", opts.ControlDatabaseURL, "First Brick control database URL")
	rootCmd.PersistentFlags().StringVar(&opts.AppPort, "app-port", opts.AppPort, "HTTP server port")
	rootCmd.PersistentFlags().StringVar(&opts.ModulesPath, "modules-path", opts.ModulesPath, "Path to modules directory")
	rootCmd.PersistentFlags().StringVar(&opts.MigrationsPath, "migrations-path", opts.MigrationsPath, "Path to migrations directory")

	rootCmd.AddCommand(newServeCommand(opts))
	rootCmd.AddCommand(newMigrateCommand(opts))
	rootCmd.AddCommand(newSyncDocTypesCommand(opts))
	rootCmd.AddCommand(newSetupCommand(opts))
	rootCmd.AddCommand(newStatusCommand(opts))
	rootCmd.AddCommand(newDBCommand(opts))
	rootCmd.AddCommand(newControlCommand(opts))
	rootCmd.AddCommand(newSiteCommand(opts))
	rootCmd.AddCommand(newModuleCommand(opts))

	return rootCmd.Execute()
}

func configFromOptions(opts *Options) config.Config {
	cfg := config.Load()
	cfg.DatabaseURL = opts.DatabaseURL
	cfg.AppPort = opts.AppPort
	return cfg
}
