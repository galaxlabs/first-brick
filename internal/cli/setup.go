package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newSetupCommand(opts *Options) *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "Run local development setup",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSetup(cmd, opts)
		},
	}
}

func runSetup(cmd *cobra.Command, opts *Options) error {
	out := cmd.OutOrStdout()

	fmt.Fprintln(out, "Checking database connection...")
	database, err := openGooseDB(opts.DatabaseURL)
	if err != nil {
		return err
	}
	_ = database.Close()
	fmt.Fprintln(out, "Database connection OK")

	if err := runMigration(opts, "up", out); err != nil {
		return err
	}

	_, failed, err := runDocTypeSync(opts, out)
	if err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d doctypes failed to sync", failed)
	}

	fmt.Fprintln(out, "Setup complete")
	fmt.Fprintln(out, "Next: first-brick serve")
	return nil
}
