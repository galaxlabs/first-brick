# Database And Site Setup

First Brick now has the first CLI foundation for separate control and site databases.

## Concepts

Control database:

- Stores system-level installation and site registry data.
- Default URL: `postgres://door:door@localhost:5432/first_brick_control?sslmode=disable`
- Bootstrapped tables:
  - `fb_sites`
  - `fb_installation_log`

Site database:

- One database per site.
- Contains core metadata tables, business tables, site migration logs, and synced modules.
- Created from a site name by generating a safe database name.

Examples:

```text
dev.local -> fb_site_dev_local
demo_site -> fb_site_demo_site
```

The current `DATABASE_URL` can still point to one development database. Site commands use `POSTGRES_ADMIN_URL` to create and address per-site databases.

## Environment

Supported environment variables:

```text
DATABASE_URL
POSTGRES_ADMIN_URL
POSTGRES_HOST
POSTGRES_PORT
POSTGRES_ADMIN_USER
POSTGRES_ADMIN_PASSWORD
CONTROL_DATABASE_URL
```

Defaults:

```text
POSTGRES_ADMIN_URL=postgres://door:door@localhost:5432/postgres?sslmode=disable
CONTROL_DATABASE_URL=postgres://door:door@localhost:5432/first_brick_control?sslmode=disable
```

## Commands

Create and bootstrap the control database:

```powershell
go run .\cmd\first-brick control setup
```

Database helpers:

```powershell
go run .\cmd\first-brick db exists first_brick_control
go run .\cmd\first-brick db create fb_site_dev_local
go run .\cmd\first-brick db drop fb_site_dev_local --yes
```

Protected databases cannot be dropped:

```text
postgres
template0
template1
first_brick_control
```

Site helpers:

```powershell
go run .\cmd\first-brick site create dev.local
go run .\cmd\first-brick site setup dev.local
go run .\cmd\first-brick site list
go run .\cmd\first-brick site migrate dev.local
go run .\cmd\first-brick site sync dev.local
```

Domain helpers:

```powershell
go run .\cmd\first-brick site domain add dev.local dev.localhost
go run .\cmd\first-brick site domain list dev.local
go run .\cmd\first-brick site domain remove dev.localhost
```

Serve a selected site database:

```powershell
go run .\cmd\first-brick serve --site dev.local
```

Server database modes:

- `go run .\cmd\first-brick serve` uses the normal `DATABASE_URL`.
- `go run .\cmd\first-brick serve --site dev.local` looks up `dev.local` in the control database and connects to that site's database.
- `go run .\cmd\first-brick serve --multi-site` resolves the site database on each request from the HTTP Host header.
- `go run .\cmd\first-brick serve --database-url <url>` uses the explicit URL and overrides `--site` if both are provided.

Check one site:

```powershell
go run .\cmd\first-brick status --site dev.local
```

The server exposes runtime database selection info at:

```text
GET /api/site-info
```

`site create` and `site setup` currently do the same thing:

1. Ensure the control database exists and is bootstrapped.
2. Generate the site database name.
3. Create the site database if missing.
4. Run project migrations into the site database.
5. Sync core DocTypes into the site database.
6. Register the site in the control database.
7. Print the site database URL.

## Current Limitations

- No host-based tenant routing yet; `serve --site` selects one site database at startup.
- Host-based routing exists in first-version `serve --multi-site` mode only.
- No web UI for site management yet.
- No app marketplace or install/uninstall command yet.
- No automated database user provisioning yet.
- No backup or restore commands yet.
- Database drop exists only as an explicit admin command and requires `--yes`.
- Site commands assume the admin URL has permission to create databases.

## Future SaaS Direction

Future layers can build on this foundation:

- `first-brick site create` with owner/admin user bootstrap.
- `first-brick app install`
- Tenant-aware HTTP routing.
- Control database audit trails.
- Site backup and restore.
- Database user/role isolation per site.
