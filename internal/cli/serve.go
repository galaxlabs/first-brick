package cli

import (
	"fmt"
	"log"

	"first-brick/internal/control"
	"first-brick/internal/db"
	apphttp "first-brick/internal/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"
)

func newServeCommand(opts *Options) *cobra.Command {
	var siteName string
	var multiSite bool

	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the First Brick HTTP server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := configFromOptions(opts)
			mode := "default database"
			databaseName := ""
			var databasePool *pgxpool.Pool

			if cmd.Root().PersistentFlags().Changed("database-url") {
				cfg.DatabaseMode = "direct"
				mode = "direct database"
			} else if multiSite {
				if _, err := control.ListSites(opts.ControlDatabaseURL); err != nil {
					return fmt.Errorf("control database is not available: %w", err)
				}
				cfg.DatabaseMode = "multi_site"
				mode = "multi-site"
			} else if siteName != "" {
				site, err := control.GetSite(opts.ControlDatabaseURL, siteName)
				if err != nil {
					return err
				}
				if site.Status != "active" {
					return fmt.Errorf("site %s is not active (status: %s)", site.SiteName, site.Status)
				}

				siteURL, err := db.BuildDatabaseURLFromBase(opts.PostgresAdminURL, site.DatabaseName)
				if err != nil {
					return err
				}

				cfg.DatabaseURL = siteURL
				cfg.DatabaseMode = "site"
				cfg.SiteName = site.SiteName
				cfg.SiteDatabaseName = site.DatabaseName
				mode = "site database"
				databaseName = site.DatabaseName
			} else {
				cfg.DatabaseMode = "default"
			}

			if cfg.DatabaseMode != "multi_site" {
				databasePool = db.Connect(cfg.DatabaseURL)
				defer databasePool.Close()
			}

			server := apphttp.NewServer(cfg, databasePool)
			defer server.Close()
			log.Println("Database mode: " + mode)
			if cfg.SiteName != "" {
				log.Println("Site: " + cfg.SiteName)
			}
			if databaseName != "" {
				log.Println("Database: " + databaseName)
			}
			log.Println("Port: " + cfg.AppPort)
			if cfg.DatabaseMode == "multi_site" {
				log.Println("Control DB: configured")
				log.Println("Example Desk: http://dev.localhost:" + cfg.AppPort + "/desk")
			} else {
				log.Println("Desk: http://127.0.0.1:" + cfg.AppPort + "/desk")
			}
			return server.App.Listen(":" + cfg.AppPort)
		},
	}

	serveCmd.Flags().StringVar(&siteName, "site", "", "Registered site name to serve")
	serveCmd.Flags().StringVar(&opts.AppPort, "port", opts.AppPort, "HTTP server port")
	serveCmd.Flags().BoolVar(&multiSite, "multi-site", false, "Resolve site database by HTTP Host header")

	return serveCmd
}
