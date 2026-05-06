# First Brick CLI Setup

First Brick now has a single CLI entrypoint:

```powershell
go run .\cmd\first-brick -- help
```

The old commands still work:

```powershell
go run .\cmd\server
go run .\cmd\sync-doctypes
```

Prefer the new CLI for local development.

## Global Flags

```text
--database-url      PostgreSQL database URL
--app-port          HTTP server port
--modules-path      modules directory, default: modules
--migrations-path   migrations directory, default: migrations
```

Defaults for database URL and app port come from `internal/config` and environment variables.

## Commands

Show project status:

```powershell
go run .\cmd\first-brick status
```

Run local setup:

```powershell
go run .\cmd\first-brick setup
```

Start the HTTP server:

```powershell
go run .\cmd\first-brick serve
go run .\cmd\first-brick serve --site dev.local
go run .\cmd\first-brick serve --multi-site
go run .\cmd\first-brick serve --database-url "postgres://door:door@localhost:5432/fb_site_dev_local?sslmode=disable"
```

Database selection order for `serve`:

1. Explicit `--database-url`, if provided.
2. `--multi-site`, if provided.
3. Registered `--site`, if provided.
4. Default `DATABASE_URL`.

Run migrations:

```powershell
go run .\cmd\first-brick migrate
go run .\cmd\first-brick migrate up
go run .\cmd\first-brick migrate down
go run .\cmd\first-brick migrate status
```

Sync DocTypes:

```powershell
go run .\cmd\first-brick sync-doctypes
```

Database aliases:

```powershell
go run .\cmd\first-brick db status
go run .\cmd\first-brick db setup
```

Database administration:

```powershell
go run .\cmd\first-brick control setup
go run .\cmd\first-brick db exists first_brick_control
go run .\cmd\first-brick db create fb_site_dev_local
go run .\cmd\first-brick db drop fb_site_dev_local --yes
```

Site foundation:

```powershell
go run .\cmd\first-brick site create dev.local
go run .\cmd\first-brick site list
go run .\cmd\first-brick site migrate dev.local
go run .\cmd\first-brick site sync dev.local
go run .\cmd\first-brick status --site dev.local
go run .\cmd\first-brick site domain add dev.local dev.localhost
go run .\cmd\first-brick site domain list dev.local
```

Local modules:

```powershell
go run .\cmd\first-brick module list
go run .\cmd\first-brick module list --site dev.local
go run .\cmd\first-brick module install selling --site dev.local
go run .\cmd\first-brick module installed --site dev.local
go run .\cmd\first-brick module sync selling --site dev.local
```

## Setup Flow

`setup` is intentionally small and idempotent:

1. Checks the configured PostgreSQL connection.
2. Runs Goose migrations up.
3. Syncs DocType JSON metadata from `modules`.
4. Prints the next command: `first-brick serve`.

It does not create databases, create sites, or ask interactive questions yet.

## Current Limitations

- No real multi-site setup yet.
- Host-based routing is first-version only; no wildcard domains or TLS automation yet.
- Module install is local-only; no remote app downloads or marketplace yet.
- No backup or restore command yet.
- Migration command applies existing Goose migrations only.
- DocType sync updates metadata tables; business table DDL belongs to the Schema Migration Planner flow.

## Future Commands

Planned future commands:

- `first-brick app install`
- `first-brick backup`
- `first-brick restore`
