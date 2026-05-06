package tenant

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	fbdb "first-brick/internal/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TenantInfo struct {
	SiteName     string
	Domain       string
	DatabaseName string
	DatabaseURL  string
}

type Resolver struct {
	controlPool      *pgxpool.Pool
	postgresAdminURL string
}

func NewResolver(controlURL string, postgresAdminURL string) (*Resolver, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, controlURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return &Resolver{
		controlPool:      pool,
		postgresAdminURL: postgresAdminURL,
	}, nil
}

func (r *Resolver) Close() {
	if r.controlPool != nil {
		r.controlPool.Close()
	}
}

func (r *Resolver) ResolveHost(hostHeader string) (TenantInfo, error) {
	host := normalizeHost(hostHeader)
	if host == "" {
		return TenantInfo{}, fmt.Errorf("host is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var info TenantInfo
	var siteStatus string
	var domainStatus string
	err := r.controlPool.QueryRow(ctx, `
		SELECT s.site_name, d.domain, s.database_name, s.status, d.status
		FROM fb_site_domains d
		JOIN fb_sites s ON s.site_name = d.site_name
		WHERE d.domain = $1
	`, host).Scan(&info.SiteName, &info.Domain, &info.DatabaseName, &siteStatus, &domainStatus)
	if err != nil {
		return TenantInfo{}, fmt.Errorf("site not found for host")
	}

	if siteStatus != "active" {
		return TenantInfo{}, fmt.Errorf("site is not active")
	}
	if domainStatus != "active" {
		return TenantInfo{}, fmt.Errorf("site domain is not active")
	}

	databaseURL, err := fbdb.BuildDatabaseURLFromBase(r.postgresAdminURL, info.DatabaseName)
	if err != nil {
		return TenantInfo{}, err
	}
	info.DatabaseURL = databaseURL

	return info, nil
}

func normalizeHost(hostHeader string) string {
	host := strings.ToLower(strings.TrimSpace(hostHeader))
	if host == "" {
		return ""
	}
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		host = parsedHost
	}
	return strings.Trim(host, ".")
}
