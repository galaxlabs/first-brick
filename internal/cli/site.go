package cli

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"first-brick/internal/control"
	fbdb "first-brick/internal/db"

	"github.com/spf13/cobra"
)

var siteSlugPattern = regexp.MustCompile(`[^a-z0-9]+`)

func newSiteCommand(opts *Options) *cobra.Command {
	siteCmd := &cobra.Command{
		Use:   "site",
		Short: "Site database commands",
	}

	siteCmd.AddCommand(&cobra.Command{
		Use:   "create <site_name>",
		Short: "Create and setup a site database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSiteCreate(cmd, opts, args[0])
		},
	})

	siteCmd.AddCommand(&cobra.Command{
		Use:   "setup <site_name>",
		Short: "Create and setup a site database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSiteCreate(cmd, opts, args[0])
		},
	})

	siteCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List registered sites",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSiteList(cmd, opts)
		},
	})

	siteCmd.AddCommand(&cobra.Command{
		Use:   "migrate <site_name>",
		Short: "Run migrations for a registered site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSiteMigrate(cmd, opts, args[0])
		},
	})

	siteCmd.AddCommand(&cobra.Command{
		Use:   "sync <site_name>",
		Short: "Sync DocTypes for a registered site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSiteSync(cmd, opts, args[0])
		},
	})

	siteCmd.AddCommand(newSiteDomainCommand(opts))

	return siteCmd
}

func runSiteCreate(cmd *cobra.Command, opts *Options, siteName string) error {
	dbName := siteDatabaseName(siteName)
	if err := fbdb.ValidateDatabaseName(dbName); err != nil {
		return err
	}

	if err := ensureControlReady(cmd, opts); err != nil {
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
		fmt.Fprintf(cmd.OutOrStdout(), "Site database %s already exists\n", dbName)
	} else {
		if err := fbdb.CreateDatabase(ctx, admin, dbName); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Site database %s created\n", dbName)
	}

	siteURL, err := fbdb.BuildDatabaseURLFromBase(opts.PostgresAdminURL, dbName)
	if err != nil {
		return err
	}

	if err := RunMigrations(siteURL, opts.MigrationsPath, "up", cmd.OutOrStdout()); err != nil {
		return err
	}

	_, failed, err := SyncDocTypes(siteURL, opts.ModulesPath, cmd.OutOrStdout())
	if err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d doctypes failed to sync", failed)
	}

	if err := control.RegisterSite(opts.ControlDatabaseURL, siteName, dbName); err != nil {
		return err
	}
	defaultDomain := control.DefaultDomainForSite(siteName)
	if err := control.RegisterDomain(opts.ControlDatabaseURL, siteName, defaultDomain, true); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Site %s registered\n", siteName)
	fmt.Fprintf(cmd.OutOrStdout(), "Default domain %s registered\n", defaultDomain)
	fmt.Fprintf(cmd.OutOrStdout(), "Site database URL: %s\n", siteURL)
	return nil
}

func newSiteDomainCommand(opts *Options) *cobra.Command {
	domainCmd := &cobra.Command{
		Use:   "domain",
		Short: "Manage site domains",
	}

	domainCmd.AddCommand(&cobra.Command{
		Use:   "add <site_name> <domain>",
		Short: "Register a domain for a site",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			site, err := lookupSite(opts, args[0])
			if err != nil {
				return err
			}
			normalized, err := control.NormalizeDomain(args[1])
			if err != nil {
				return err
			}
			if err := control.RegisterDomain(opts.ControlDatabaseURL, site.SiteName, normalized, false); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Domain %s registered for %s\n", normalized, site.SiteName)
			return nil
		},
	})

	domainCmd.AddCommand(&cobra.Command{
		Use:   "list <site_name>",
		Short: "List domains for a site",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			domains, err := control.ListDomains(opts.ControlDatabaseURL, args[0])
			if err != nil {
				return err
			}
			if len(domains) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No domains registered")
				return nil
			}
			for _, domain := range domains {
				primary := ""
				if domain.IsPrimary {
					primary = "primary"
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", domain.Domain, domain.Status, primary)
			}
			return nil
		},
	})

	domainCmd.AddCommand(&cobra.Command{
		Use:   "remove <domain>",
		Short: "Remove a site domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			normalized, err := control.NormalizeDomain(args[0])
			if err != nil {
				return err
			}
			if err := control.RemoveDomain(opts.ControlDatabaseURL, normalized); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Domain %s removed\n", normalized)
			return nil
		},
	})

	return domainCmd
}

func runSiteList(cmd *cobra.Command, opts *Options) error {
	sites, err := control.ListSites(opts.ControlDatabaseURL)
	if err != nil {
		return err
	}

	if len(sites) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No sites registered")
		return nil
	}

	for _, site := range sites {
		fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", site.SiteName, site.DatabaseName, site.Status)
	}

	return nil
}

func runSiteMigrate(cmd *cobra.Command, opts *Options, siteName string) error {
	site, err := lookupSite(opts, siteName)
	if err != nil {
		return err
	}

	siteURL, err := fbdb.BuildDatabaseURLFromBase(opts.PostgresAdminURL, site.DatabaseName)
	if err != nil {
		return err
	}

	return RunMigrations(siteURL, opts.MigrationsPath, "up", cmd.OutOrStdout())
}

func runSiteSync(cmd *cobra.Command, opts *Options, siteName string) error {
	site, err := lookupSite(opts, siteName)
	if err != nil {
		return err
	}

	siteURL, err := fbdb.BuildDatabaseURLFromBase(opts.PostgresAdminURL, site.DatabaseName)
	if err != nil {
		return err
	}

	_, failed, err := SyncDocTypes(siteURL, opts.ModulesPath, cmd.OutOrStdout())
	if err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d doctypes failed to sync", failed)
	}

	return nil
}

func lookupSite(opts *Options, siteName string) (control.Site, error) {
	sites, err := control.ListSites(opts.ControlDatabaseURL)
	if err != nil {
		return control.Site{}, err
	}

	for _, site := range sites {
		if site.SiteName == siteName {
			return site, nil
		}
	}

	return control.Site{}, fmt.Errorf("site %s is not registered", siteName)
}

func siteDatabaseName(siteName string) string {
	slug := strings.ToLower(strings.TrimSpace(siteName))
	slug = siteSlugPattern.ReplaceAllString(slug, "_")
	slug = strings.Trim(slug, "_")
	if slug == "" {
		slug = "site"
	}
	return "fb_site_" + slug
}
