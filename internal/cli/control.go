package cli

import (
	"context"
	"fmt"
	"time"

	"first-brick/internal/control"
	fbdb "first-brick/internal/db"

	"github.com/spf13/cobra"
)

func newControlCommand(opts *Options) *cobra.Command {
	controlCmd := &cobra.Command{
		Use:   "control",
		Short: "Control database commands",
	}

	controlCmd.AddCommand(&cobra.Command{
		Use:   "setup",
		Short: "Create and bootstrap the First Brick control database",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runControlSetup(cmd, opts)
		},
	})

	return controlCmd
}

func runControlSetup(cmd *cobra.Command, opts *Options) error {
	dbName, err := fbdb.DatabaseNameFromURL(opts.ControlDatabaseURL)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	admin, err := fbdb.ConnectAdmin(opts.PostgresAdminURL)
	if err != nil {
		return err
	}
	defer admin.Close()

	exists, err := fbdb.DatabaseExists(ctx, admin, dbName)
	if err != nil {
		return err
	}
	if exists {
		fmt.Fprintf(cmd.OutOrStdout(), "Control database %s already exists\n", dbName)
	} else {
		if err := fbdb.CreateDatabase(ctx, admin, dbName); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Control database %s created\n", dbName)
	}

	if err := control.BootstrapControlDB(opts.ControlDatabaseURL); err != nil {
		return err
	}

	fmt.Fprintln(cmd.OutOrStdout(), "Control database bootstrapped")
	return nil
}

func ensureControlReady(cmd *cobra.Command, opts *Options) error {
	return runControlSetup(cmd, opts)
}
