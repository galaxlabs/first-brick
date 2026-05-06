package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

func newSyncDocTypesCommand(opts *Options) *cobra.Command {
	return &cobra.Command{
		Use:   "sync-doctypes",
		Short: "Sync DocType JSON metadata into the database",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, failed, err := runDocTypeSync(opts, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			if failed > 0 {
				return fmt.Errorf("%d doctypes failed to sync", failed)
			}
			return nil
		},
	}
}

func runDocTypeSync(opts *Options, out io.Writer) (int, int, error) {
	return SyncDocTypes(opts.DatabaseURL, opts.ModulesPath, out)
}
