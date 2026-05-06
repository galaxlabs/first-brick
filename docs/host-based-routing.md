# Host-Based Site Routing

First Brick now has a first host-based routing foundation for local multi-site development.

This is not production SaaS routing yet. It selects a site database per request by looking at the HTTP `Host` header.

## Concept

In multi-site mode:

1. The server reads the request host.
2. The host is normalized to lowercase and any port is stripped.
3. The host is looked up in the control database table `fb_site_domains`.
4. The domain is joined with `fb_sites`.
5. The matching site database URL is built from `POSTGRES_ADMIN_URL` and the registered database name.
6. A cached PostgreSQL pool is reused for that site database.
7. Request handlers use that site database through request-local context.

Example:

```text
Host: dev.localhost:8080
Site: dev.local
Database: fb_site_dev_local
```

## Control Table

The control database bootstrap now creates:

```text
fb_site_domains
```

Columns:

- `site_name`
- `domain`
- `is_primary`
- `status`
- timestamps

## Commands

Bootstrap control database:

```powershell
go run .\cmd\first-brick control setup
```

Create a site:

```powershell
go run .\cmd\first-brick site create dev.local
```

Site creation auto-registers a default domain:

```text
dev.local -> dev.localhost
demo.local -> demo.localhost
demo_site -> demo_site.localhost
```

Manage domains:

```powershell
go run .\cmd\first-brick site domain add dev.local dev.localhost
go run .\cmd\first-brick site domain list dev.local
go run .\cmd\first-brick site domain remove dev.localhost
```

Run multi-site server mode:

```powershell
go run .\cmd\first-brick serve --multi-site
```

Open:

```text
http://dev.localhost:8080/desk
http://dev.localhost:8080/api/site-info
```

## Windows Hosts File

If your browser does not resolve `.localhost` names as expected, add entries to:

```text
C:\Windows\System32\drivers\etc\hosts
```

Example:

```text
127.0.0.1 dev.localhost
127.0.0.1 demo.localhost
```

## Current Limitations

- No wildcard domains yet.
- No SSL/TLS automation.
- No production load balancing.
- No tenant-aware background jobs.
- No app install/uninstall.
- `localhost` and `127.0.0.1` return a clear 404 in multi-site mode unless explicitly registered as domains.
- Database pools are cached by database URL and reused, but there is no admin UI for inspecting pool state yet.
