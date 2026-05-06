package cli

import (
	"context"
	"fmt"
	"time"

	fbdb "first-brick/internal/db"

	"github.com/spf13/cobra"
)

var protectedDatabaseNames = map[string]bool{
	"postgres":            true,
	"template0":           true,
	"template1":           true,
	"first_brick_control": true,
}

func newDBCommand(opts *Options) *cobra.Command {
	dbCmd := &cobra.Command{
		Use:   "db",
		Short: "Database helper commands",
	}

	dbCmd.AddCommand(&cobra.Command{
		Use:   "setup",
		Short: "Alias for setup",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSetup(cmd, opts)
		},
	})

	dbCmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Alias for status",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runStatus(cmd, opts)
		},
	})

	dbCmd.AddCommand(&cobra.Command{
		Use:   "create <database_name>",
		Short: "Create a PostgreSQL database if it does not exist",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDBCreate(cmd, opts, args[0])
		},
	})

	dropCmd := &cobra.Command{
		Use:   "drop <database_name>",
		Short: "Drop a PostgreSQL database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			return runDBDrop(cmd, opts, args[0], yes)
		},
	}
	dropCmd.Flags().Bool("yes", false, "Confirm database drop")
	dbCmd.AddCommand(dropCmd)

	dbCmd.AddCommand(&cobra.Command{
		Use:   "exists <database_name>",
		Short: "Check whether a PostgreSQL database exists",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDBExists(cmd, opts, args[0])
		},
	})

	return dbCmd
}

func runDBCreate(cmd *cobra.Command, opts *Options, dbName string) error {
	if err := fbdb.ValidateDatabaseName(dbName); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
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
		fmt.Fprintf(cmd.OutOrStdout(), "Database %s already exists\n", dbName)
		return nil
	}

	if err := fbdb.CreateDatabase(ctx, admin, dbName); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Database %s created\n", dbName)
	return nil
}

func runDBDrop(cmd *cobra.Command, opts *Options, dbName string, yes bool) error {
	if !yes {
		return fmt.Errorf("refusing to drop database without --yes")
	}
	if protectedDatabaseNames[dbName] {
		return fmt.Errorf("refusing to drop protected database %s", dbName)
	}
	if err := fbdb.ValidateDatabaseName(dbName); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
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
	if !exists {
		fmt.Fprintf(cmd.OutOrStdout(), "Database %s does not exist\n", dbName)
		return nil
	}

	if err := fbdb.DropDatabase(ctx, admin, dbName); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Database %s dropped\n", dbName)
	return nil
}

func runDBExists(cmd *cobra.Command, opts *Options, dbName string) error {
	if err := fbdb.ValidateDatabaseName(dbName); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
		fmt.Fprintf(cmd.OutOrStdout(), "Database %s exists\n", dbName)
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "Database %s does not exist\n", dbName)
	}

	return nil
}
