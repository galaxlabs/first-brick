package cli

import (
	"fmt"

	"first-brick/internal/control"
	coremodule "first-brick/internal/core/module"
	fbdb "first-brick/internal/db"

	"github.com/spf13/cobra"
)

func newModuleCommand(opts *Options) *cobra.Command {
	moduleCmd := &cobra.Command{
		Use:   "module",
		Short: "Local module install and sync commands",
	}

	moduleCmd.AddCommand(newModuleListCommand(opts))
	moduleCmd.AddCommand(newModuleInstallCommand(opts))
	moduleCmd.AddCommand(newModuleSyncCommand(opts))
	moduleCmd.AddCommand(newModuleInstalledCommand(opts))

	return moduleCmd
}

func newModuleListCommand(opts *Options) *cobra.Command {
	var siteName string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List local modules",
		RunE: func(cmd *cobra.Command, args []string) error {
			modules, err := coremodule.FindModules(opts.ModulesPath)
			if err != nil {
				return err
			}

			installed := map[string]coremodule.InstalledModule{}
			if siteName != "" {
				siteURL, err := siteDatabaseURL(opts, siteName)
				if err != nil {
					return err
				}
				installed, err = coremodule.InstalledModuleNames(siteURL)
				if err != nil {
					return err
				}
			}

			for _, module := range modules {
				status := "local"
				if installedModule, ok := installed[module.Module.Name]; ok && installedModule.Installed {
					status = "installed"
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\n", module.Slug, module.Module.Name, module.Module.Version, status)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&siteName, "site", "", "Registered site name")
	return cmd
}

func newModuleInstallCommand(opts *Options) *cobra.Command {
	var siteName string

	cmd := &cobra.Command{
		Use:   "install <module_slug>",
		Short: "Install a local module into a site database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if siteName == "" {
				return fmt.Errorf("--site is required")
			}
			site, siteURL, err := siteAndDatabaseURL(opts, siteName)
			if err != nil {
				return err
			}
			if err := coremodule.InstallModule(siteURL, site.SiteName, opts.ModulesPath, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Module %s installed on %s\n", args[0], site.SiteName)
			return nil
		},
	}

	cmd.Flags().StringVar(&siteName, "site", "", "Registered site name")
	return cmd
}

func newModuleSyncCommand(opts *Options) *cobra.Command {
	var siteName string

	cmd := &cobra.Command{
		Use:   "sync <module_slug>",
		Short: "Sync one local module into a site database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if siteName == "" {
				return fmt.Errorf("--site is required")
			}
			_, siteURL, err := siteAndDatabaseURL(opts, siteName)
			if err != nil {
				return err
			}
			if err := coremodule.SyncModule(siteURL, opts.ModulesPath, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Module %s synced on %s\n", args[0], siteName)
			return nil
		},
	}

	cmd.Flags().StringVar(&siteName, "site", "", "Registered site name")
	return cmd
}

func newModuleInstalledCommand(opts *Options) *cobra.Command {
	var siteName string

	cmd := &cobra.Command{
		Use:   "installed",
		Short: "List installed modules for a site",
		RunE: func(cmd *cobra.Command, args []string) error {
			if siteName == "" {
				return fmt.Errorf("--site is required")
			}
			siteURL, err := siteDatabaseURL(opts, siteName)
			if err != nil {
				return err
			}
			modules, err := coremodule.ListInstalledModules(siteURL)
			if err != nil {
				return err
			}
			if len(modules) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No modules installed")
				return nil
			}
			for _, module := range modules {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%t\n", module.ModuleName, module.ModuleVersion, module.Installed)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&siteName, "site", "", "Registered site name")
	return cmd
}

func siteDatabaseURL(opts *Options, siteName string) (string, error) {
	_, siteURL, err := siteAndDatabaseURL(opts, siteName)
	return siteURL, err
}

func siteAndDatabaseURL(opts *Options, siteName string) (control.Site, string, error) {
	site, err := control.GetSite(opts.ControlDatabaseURL, siteName)
	if err != nil {
		return control.Site{}, "", err
	}
	if site.Status != "active" {
		return control.Site{}, "", fmt.Errorf("site %s is not active (status: %s)", site.SiteName, site.Status)
	}
	siteURL, err := fbdb.BuildDatabaseURLFromBase(opts.PostgresAdminURL, site.DatabaseName)
	if err != nil {
		return control.Site{}, "", err
	}
	return site, siteURL, nil
}
