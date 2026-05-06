package control

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Site struct {
	SiteName     string    `json:"site_name"`
	DatabaseName string    `json:"database_name"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type SiteDomain struct {
	SiteName  string    `json:"site_name"`
	Domain    string    `json:"domain"`
	IsPrimary bool      `json:"is_primary"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func GetSite(controlURL string, siteName string) (Site, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, controlURL)
	if err != nil {
		return Site{}, err
	}
	defer pool.Close()

	var site Site
	err = pool.QueryRow(ctx, `
		SELECT site_name, database_name, status, created_at, updated_at
		FROM fb_sites
		WHERE site_name = $1
	`, siteName).Scan(&site.SiteName, &site.DatabaseName, &site.Status, &site.CreatedAt, &site.UpdatedAt)
	if err != nil {
		return Site{}, fmt.Errorf("site %s not found", siteName)
	}

	return site, nil
}

func RegisterSite(controlURL, siteName, dbName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, controlURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	_, err = tx.Exec(ctx, `
		INSERT INTO fb_sites (site_name, database_name, status)
		VALUES ($1, $2, 'active')
		ON CONFLICT (site_name)
		DO UPDATE SET
			database_name = EXCLUDED.database_name,
			status = 'active',
			updated_at = NOW()
	`, siteName, dbName)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO fb_installation_log (site_name, database_name, action, status, message)
		VALUES ($1, $2, 'register_site', 'success', 'Site registered')
	`, siteName, dbName)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func RegisterDomain(controlURL, siteName, domain string, isPrimary bool) error {
	normalized, err := NormalizeDomain(domain)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, controlURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		INSERT INTO fb_site_domains (site_name, domain, is_primary, status)
		VALUES ($1, $2, $3, 'active')
		ON CONFLICT (domain)
		DO UPDATE SET
			site_name = EXCLUDED.site_name,
			is_primary = EXCLUDED.is_primary,
			status = 'active',
			updated_at = NOW()
	`, siteName, normalized, isPrimary)

	return err
}

func ListDomains(controlURL, siteName string) ([]SiteDomain, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, controlURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()

	rows, err := pool.Query(ctx, `
		SELECT site_name, domain, is_primary, status, created_at, updated_at
		FROM fb_site_domains
		WHERE site_name = $1
		ORDER BY is_primary DESC, domain
	`, siteName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []SiteDomain
	for rows.Next() {
		var domain SiteDomain
		if err := rows.Scan(&domain.SiteName, &domain.Domain, &domain.IsPrimary, &domain.Status, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
			return nil, err
		}
		domains = append(domains, domain)
	}

	return domains, rows.Err()
}

func RemoveDomain(controlURL, domain string) error {
	normalized, err := NormalizeDomain(domain)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, controlURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `DELETE FROM fb_site_domains WHERE domain = $1`, normalized)
	return err
}

func NormalizeDomain(domain string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(domain))
	if value == "" {
		return "", fmt.Errorf("domain is required")
	}
	if strings.Contains(value, "://") {
		return "", fmt.Errorf("domain must not include protocol")
	}
	if strings.ContainsAny(value, " \t\r\n") {
		return "", fmt.Errorf("domain must not contain spaces")
	}
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	} else if strings.Count(value, ":") == 1 {
		if host, _, err := net.SplitHostPort(value); err == nil {
			value = host
		}
	}
	value = strings.Trim(value, ".")
	if value == "" {
		return "", fmt.Errorf("domain is required")
	}
	return value, nil
}

func DefaultDomainForSite(siteName string) string {
	name := strings.ToLower(strings.TrimSpace(siteName))
	if strings.HasSuffix(name, ".local") {
		return name + "host"
	}
	return name + ".localhost"
}

func ListSites(controlURL string) ([]Site, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, controlURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()

	rows, err := pool.Query(ctx, `
		SELECT site_name, database_name, status, created_at, updated_at
		FROM fb_sites
		ORDER BY site_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sites []Site
	for rows.Next() {
		var site Site
		if err := rows.Scan(&site.SiteName, &site.DatabaseName, &site.Status, &site.CreatedAt, &site.UpdatedAt); err != nil {
			return nil, err
		}
		sites = append(sites, site)
	}

	return sites, rows.Err()
}
