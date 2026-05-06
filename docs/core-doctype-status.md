# Core DocType Status

## Current Architecture

First Brick uses fixed bootstrap tables for the framework metadata engine:

- core_module_def
- core_doctype
- core_docfield
- core_doctype_action
- core_doctype_link
- core_docperm
- core_doctype_state
- core_migration_log

Core DocType JSON files remain per DocType at:

```text
modules/{module}/doctype/{doctype_slug}/{doctype_slug}.json
```

Module metadata lives separately in:

```text
modules/{module}/module.json
```

Metadata sync updates the core tables only. It does not create or alter business DocType physical tables.

## Completed Features

- Core module metadata exists at `modules/core/module.json`.
- Core DocType JSON discovery is limited to the per-DocType folder layout.
- `module.json` and unrelated JSON files are ignored by DocType discovery.
- Core DocType sync supports fields, actions, links, permissions, and states.
- Child table sync runs atomically inside one transaction per DocType.
- Frappe-style boolean JSON can be imported with true/false, 1/0, "1"/"0", "true"/"false", "yes"/"no", and empty string as false.
- `link_filters` is validated before inserting into the JSONB column.
- The Core API exposes fields, actions, links, permissions, and states.
- The vanilla `/desk` UI loads the full DocType model into the JSON editor and previews section counts.

## Remaining Gaps

- Schema Migration Planner exists in v1 form only; it is intentionally limited to safe create-table and add-column application.
- Physical business DocType table creation is explicit through migration preview/apply, not automatic on save.
- User remains a conventional auth model and has not been moved into DocType metadata.
- Site creation and control database management are not implemented yet.

## DocType Builder UI

The vanilla `/desk` page now has a practical builder layout:

- Left sidebar with New DocType, search, refresh, and DocTypes grouped by module.
- Header actions for Save + Sync, Reload, Preview, and Advanced JSON.
- Tabs for General, Fields, Actions, Links, Permissions, States, Migration, and Advanced JSON.
- General tab edits the main DocType properties and boolean flags.
- Fields tab supports add, duplicate, delete, selected field editing, up/down movement, and HTML5 drag-and-drop ordering.
- Field detail editor covers basic properties, flags, layout settings, validation fields, and advanced metadata.
- Actions, Links, Permissions, and States tabs provide editable vanilla grids/cards.
- Advanced JSON remains available, can format JSON, and can apply valid JSON back into the builder.
- Preview shows section counts and a compact summary of the current in-memory model.
- Frappe-inspired UI redesign completed using local Frappe v16 assets as reference only.
- `/desk` now uses a light Desk-style shell with top navigation, breadcrumb, module-grouped sidebar, sticky tabs, main content card, and right context panel.
- The field builder now presents Frappe-like compact rows with drag handles, fieldtype/status badges, duplicate/delete, and move controls.

Save behavior:

- Save + Sync posts the current in-memory DocType JSON to `POST /api/core/doctypes`.
- Save validates required DocType properties, table name format, duplicate fieldnames, fieldname format, and required field metadata.
- Save recalculates indexes for fields, actions, links, permissions, and states before posting.
- Save syncs metadata to the database and writes the normalized DocType JSON file back to disk.

Known limitations:

- Migration apply only runs v1-safe `create_table` and `add_column` operations.
- The UI does not enforce server-side role permissions yet.
- The builder is intentionally vanilla JavaScript and CSS; no framework or package tooling has been added.
- Browser visual verification has not been recorded in this note unless explicitly run separately.

Files changed in the Frappe-inspired UI chapter:

- `public/index.html`
- `public/styles.css`
- `public/app.js`
- `docs/frappe-ui-reference-notes.md`
- `docs/next-cli-setup-plan.md`
- `docs/core-doctype-status.md`

What comes next:

- Continue expanding the Schema Migration Planner beyond the safe v1 surface.
- Then add CLI setup/database/site commands after migration planning is reviewable.

## Save DocType JSON to Disk

The DocType Builder now writes saved DocTypes back to the module folder layout:

```text
modules/{module_slug}/doctype/{doctype_slug}/{doctype_slug}.json
```

Examples:

```text
modules/core/doctype/docfield/docfield.json
modules/selling/doctype/customer_group/customer_group.json
modules/transport/doctype/builty/builty.json
```

Save behavior:

- `POST /api/core/doctypes` validates the incoming DocType JSON and normalizes missing labels and naming rules.
- Module and DocType names are slugified for the file path using lowercase letters, numbers, and underscores.
- The API syncs the DocType metadata to the database first using the real JSON path.
- If database sync succeeds, the API writes indented UTF-8 JSON to disk through a temporary file and rename.
- The API response includes `message`, `doctype`, `json_hash`, `source`, and `json_path`.
- The `/desk` UI shows the returned `json_path` after Save + Sync.

Current limitations:

- Database sync happens before disk write. If disk write fails afterward, the API returns an error but does not roll back the already-completed database sync.
- The writer only persists DocType JSON files. It does not modify `module.json`.
- Path guards reject writes outside the `modules` directory.
- Physical PostgreSQL business tables are now handled only through the explicit Schema Migration Planner v1 preview/apply flow.
- Schema Migration Planner v1 is intentionally conservative and does not drop, rename, or alter existing columns.

Next step:

- Extend the Schema Migration Planner after v1 manual testing.

## Schema Migration Planner v1

The first safe version of the Schema Migration Planner has been added under `internal/core/schema`.

What it can do:

- Build a migration plan for a DocType physical business table.
- Validate `table_name` and column names before SQL is generated.
- Refuse protected system tables.
- Detect whether the physical table already exists.
- For a missing table, plan `CREATE TABLE` with base columns: `id`, `name`, `owner`, `docstatus`, `idx`, `created_at`, and `updated_at`.
- Map simple DocField fieldtypes to PostgreSQL column types.
- Skip layout/control fields and skip DocField `name` because the base table already includes it.
- For an existing table, inspect `information_schema.columns` and plan missing columns with `ALTER TABLE ... ADD COLUMN`.
- Return warnings for unknown fieldtypes and existing column type mismatches.
- Show unique/search index SQL as planned `create_index` operations.
- Apply only v1-safe `create_table` and `add_column` operations.
- Record applied operations in `core_migration_log`.

What it cannot do yet:

- It does not drop columns.
- It does not rename columns.
- It does not alter existing column types.
- It does not create foreign keys for Link fields.
- It does not apply planned index operations yet.
- It does not generate rollback migrations.
- It does not migrate protected system tables.

Protected tables:

- `core_module_def`
- `core_doctype`
- `core_docfield`
- `core_doctype_action`
- `core_doctype_link`
- `core_docperm`
- `core_doctype_state`
- `core_migration_log`
- `core_doctype_migration_log`
- `core_site_installation`
- `core_installed_module`
- `users`

API routes:

- `GET /api/core/doctypes/:name/migration-plan`
- `POST /api/core/doctypes/:name/apply-migration`

Manual test steps:

```powershell
go run .\cmd\server
```

Then call:

```text
GET http://127.0.0.1:8080/api/core/doctypes/Customer%20Group/migration-plan
POST http://127.0.0.1:8080/api/core/doctypes/Customer%20Group/apply-migration
```

The `/desk` UI also has a Migration tab with Preview Migration and Apply Migration buttons.

## CLI Foundation

First Brick now has a single Cobra-based CLI entrypoint:

```powershell
go run .\cmd\first-brick -- help
```

Commands added:

- `first-brick serve`
- `first-brick migrate`
- `first-brick migrate up`
- `first-brick migrate down`
- `first-brick migrate status`
- `first-brick sync-doctypes`
- `first-brick setup`
- `first-brick status`
- `first-brick db setup`
- `first-brick db status`
- `first-brick db create <database_name>`
- `first-brick db exists <database_name>`
- `first-brick db drop <database_name> --yes`
- `first-brick control setup`
- `first-brick site create <site_name>`
- `first-brick site setup <site_name>`
- `first-brick site list`
- `first-brick site migrate <site_name>`
- `first-brick site sync <site_name>`
- `first-brick status --site <site_name>`
- `first-brick serve --site <site_name>`
- `first-brick serve --multi-site`
- `first-brick site domain add <site_name> <domain>`
- `first-brick site domain list <site_name>`
- `first-brick site domain remove <domain>`
- `first-brick module list`
- `first-brick module list --site <site_name>`
- `first-brick module install <module_slug> --site <site_name>`
- `first-brick module installed --site <site_name>`
- `first-brick module sync <module_slug> --site <site_name>`

Preferred local setup flow:

```powershell
go run .\cmd\first-brick status
go run .\cmd\first-brick setup
go run .\cmd\first-brick serve
go run .\cmd\first-brick serve --site dev.local
```

The older commands remain available:

```powershell
go run .\cmd\server
go run .\cmd\sync-doctypes
```

Current CLI limitations:

- Root `setup` still targets the configured development database and does not create sites.
- Site commands create and prepare site databases, and `serve --site` can select one site database at startup.
- `serve --multi-site` can resolve the site database per request from the HTTP Host header.
- No backup/restore commands exist yet.
- Schema Migration Planner remains a separate explicit flow.

## Database And Site Foundation

Control database support has been added for the first multi-site foundation.

Control DB:

- Created by `first-brick control setup`.
- Default URL comes from `CONTROL_DATABASE_URL`.
- Contains `fb_sites` and `fb_installation_log`.

Site DB:

- Created by `first-brick site create <site_name>`.
- Uses `POSTGRES_ADMIN_URL` to create a database.
- Database names are generated as `fb_site_<slug>`, for example `dev.local` becomes `fb_site_dev_local`.
- Migrations and core DocType sync run into the site database.
- The site is registered in the control database.
- The server can be started against a registered site with `first-brick serve --site <site_name>`.
- The server can be started in host-routing mode with `first-brick serve --multi-site`.
- `first-brick serve --database-url <url>` remains the highest-precedence database override.

Still not implemented:

- Production-grade tenant routing.
- Wildcard domains and TLS automation.
- Site users/admin bootstrap.
- App install/uninstall.
- Backup and restore.
- Web UI for site management.

## Module Install System

First Brick now supports local module discovery, install, and sync.

Local module structure:

```text
modules/<module_slug>/module.json
modules/<module_slug>/doctype/<doctype_slug>/<doctype_slug>.json
```

Implemented:

- Local module discovery from direct folders under `modules`.
- Module metadata loading with label/version defaults.
- Site-targeted module install with `core_module_def` sync.
- Site-targeted single-module DocType sync.
- `core_installed_module` upsert on install.
- `core_migration_log` entries for `module_install` and `module_sync`.
- Demo `modules/selling` module with `Customer Group`.

Not implemented:

- Remote downloads.
- Marketplace.
- Dependency resolution.
- Module uninstall.
- Physical business table creation during install.

## Run Migrations

```powershell
goose -dir migrations postgres "postgres://door:door@localhost:5432/door_app?sslmode=disable" up
```

## Sync DocTypes

```powershell
go run .\cmd\first-brick sync-doctypes
```

## Start Server

```powershell
go run .\cmd\first-brick serve
```

## Open Desk

```text
http://127.0.0.1:8080/desk
```

## Do Not Do Yet

- Do not create physical business tables from DocType definitions.
- Do not build destructive automatic schema changes on save.
- Do not move User into DocType metadata yet.
- Do not replace the vanilla JavaScript UI yet.
- Do not rename the Go module.
- Do not add site creation yet.

## Next Recommended Chapter

1. Expand save-to-disk workflows and review UX.
2. Extend the Schema Migration Planner with safe index application, nullable-to-required planning, and type-change warnings with recommended manual steps.
3. Add CLI setup/database/site commands after schema planning is explicit and safe.
