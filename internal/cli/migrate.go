package cli

import (
	"io"

	"github.com/spf13/cobra"
)

func newMigrateCommand(opts *Options) *cobra.Command {
	migrateCmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMigration(opts, "up", cmd.OutOrStdout())
		},
	}

	migrateCmd.AddCommand(&cobra.Command{
		Use:   "up",
		Short: "Apply pending migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMigration(opts, "up", cmd.OutOrStdout())
		},
	})

	migrateCmd.AddCommand(&cobra.Command{
		Use:   "down",
		Short: "Roll back one migration",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMigration(opts, "down", cmd.OutOrStdout())
		},
	})

	migrateCmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show migration status",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMigration(opts, "status", cmd.OutOrStdout())
		},
	})

	return migrateCmd
}

func runMigration(opts *Options, action string, out io.Writer) error {
	return RunMigrations(opts.DatabaseURL, opts.MigrationsPath, action, out)
}
