# Frappe-Go Core DocType Chapter Report + Codex Prompt

## 1. Project Goal

Build a Frappe-like framework foundation in Go, but not a blind clone.

The current target is to complete the **Core metadata engine** first:

- Module definitions
- DocType definitions
- DocField definitions
- DocType actions
- DocType links
- DocPerm permissions
- DocType states
- JSON based metadata sync
- UI based DocType builder later
- Per-site database creation later
- Migration planner and migration logs

The system should support this flow:

```text
Core bootstrap migrations
  ↓
Core JSON metadata files
  ↓
Sync JSON into metadata tables
  ↓
Builder reads Core model
  ↓
Builder creates new module/doctype JSON files
  ↓
Sync metadata
  ↓
Migration planner creates/updates actual data tables
  ↓
Migration/installation records are saved
```

---

## 2. Current Project Context

Current local project folder:

```text
E:\dev\first-brick
```

Current Go module name:

```text
first-brick
```

Current dev database connection:

```text
postgres://door:door@localhost:5432/door_app?sslmode=disable
```

Current database is temporary/dev site database. It should not be treated as the final global/control database.

Future SaaS architecture should have:

```text
Control database
  ├─ installations
  ├─ sites
  ├─ site database names
  ├─ installed apps/modules
  └─ global migration records

Each site database
  ├─ core_module_def
  ├─ core_doctype
  ├─ core_docfield
  ├─ core_doctype_action
  ├─ core_doctype_link
  ├─ core_docperm
  ├─ core_doctype_state
  ├─ business tables
  └─ site migration logs
```

---

## 3. Completed So Far

### 3.1 Go API foundation

Completed:

- Go project initialized.
- Fiber API server running.
- Clean folder structure started.
- `/health` route created.
- `/api`, `/api/health`, `/api/version` routes created.

Expected files:

```text
cmd/server/main.go
internal/config/config.go
internal/db/db.go
internal/http/server.go
internal/http/routes.go
```

### 3.2 Auth foundation

Completed:

- Dummy auth routes created first.
- Then auth moved to service/handler pattern.
- PostgreSQL connection added.
- User table migration added using Goose.
- Signup/login now persist in PostgreSQL.

Expected routes:

```text
POST /api/auth/signup
POST /api/auth/login
GET  /api/auth/me
```

Expected files:

```text
internal/auth/handler.go
internal/auth/service.go
internal/auth/routes.go
internal/auth/token.go
internal/auth/middleware.go
```

### 3.3 Migration tool

Completed:

- Goose CLI introduced.
- `migrations` folder exists.
- Users table created through migration.
- Core metadata migrations started.

Useful commands:

```powershell
goose -dir migrations create migration_name sql

goose -dir migrations postgres "postgres://door:door@localhost:5432/door_app?sslmode=disable" up

goose -dir migrations postgres "postgres://door:door@localhost:5432/door_app?sslmode=disable" down

goose -dir migrations postgres "postgres://door:door@localhost:5432/door_app?sslmode=disable" status
```

### 3.4 Core metadata tables

Completed or planned through migrations:

```text
core_module_def
core_doctype
core_docfield
core_doctype_action
core_doctype_link
core_docperm
core_doctype_state
core_site_installation
core_installed_module
core_migration_log
core_doctype_migration_log
```

Important architectural decision:

Core metadata tables are bootstrap engine tables. They are not normal generated business DocTypes.

Example:

```text
Core Module → DocField DocType → stored in core_docfield
```

This is correct.

Business DocTypes later will be generated from UI builder and may create actual record tables.

Example:

```text
modules/selling/doctype/customer/customer.json
  ↓
core_doctype record: Customer
  ↓
actual physical table: customer or tab_customer
```

### 3.5 Core JSON metadata files

Started:

```text
modules/core/doctype/module_def/module_def.json
modules/core/doctype/doctype/doctype.json
modules/core/doctype/docfield/docfield.json
modules/core/doctype/doctype_action/doctype_action.json
modules/core/doctype/doctype_link/doctype_link.json
modules/core/doctype/docperm/docperm.json
modules/core/doctype/doctype_state/doctype_state.json
```

Correct final structure:

```text
modules/
  core/
    module.json
    doctype/
      module_def/
        module_def.json
      doctype/
        doctype.json
      docfield/
        docfield.json
      doctype_action/
        doctype_action.json
      doctype_link/
        doctype_link.json
      docperm/
        docperm.json
      doctype_state/
        doctype_state.json
```

Rule:

Each DocType must have its own folder and its own JSON file. Do not use one all-in-one schema file.

### 3.6 JSON sync engine

Started:

Expected files:

```text
internal/core/doctype/schema.go
internal/core/doctype/sync.go
cmd/sync-doctypes/main.go
```

Current intended behavior:

```text
Read modules/**/*.json
  ↓
Parse DocType JSON
  ↓
Calculate JSON hash
  ↓
Upsert core_module_def
  ↓
Upsert core_doctype
  ↓
Delete/reinsert core_docfield rows
  ↓
Delete/reinsert core_doctype_action rows
  ↓
Delete/reinsert core_doctype_link rows
  ↓
Delete/reinsert core_docperm rows
  ↓
Delete/reinsert core_doctype_state rows
  ↓
Insert migration log
```

Current sync command:

```powershell
go run .\cmd\sync-doctypes
```

### 3.7 Core metadata API

Started:

Expected routes:

```text
GET  /api/core/doctypes
POST /api/core/doctypes
GET  /api/core/doctypes/:name
GET  /api/core/doctypes/:name/fields
GET  /api/core/doctypes/:name/actions
```

Need to add later:

```text
GET /api/core/doctypes/:name/links
GET /api/core/doctypes/:name/permissions
GET /api/core/doctypes/:name/states
```

Expected files:

```text
internal/core/api/handler.go
internal/core/api/routes.go
internal/core/api/save.go
```

### 3.8 Vanilla JS UI shell

Started:

Expected files:

```text
public/index.html
public/app.js
public/styles.css
```

Expected route:

```text
GET /desk
```

Expected static route:

```text
/public/*
```

Current UI behavior:

- Shows DocType list.
- Opens DocType JSON.
- Allows editing JSON.
- Saves JSON to `POST /api/core/doctypes`.
- Save syncs metadata to database.

Important: this only syncs metadata. It should not blindly create physical business tables yet.

---

## 4. Important Design Decisions Already Made

### 4.1 Metadata sync vs physical table migration

Metadata sync is safe to auto-run:

```text
Save DocType JSON
  ↓
Update core_doctype/core_docfield/etc.
```

Physical table migration should be controlled:

```text
Save DocType JSON
  ↓
Build migration plan
  ↓
Show plan in UI
  ↓
User clicks Apply Migration
  ↓
Create/alter physical table
  ↓
Record migration log
```

Do not run destructive `ALTER TABLE` blindly on every save.

### 4.2 Core DocTypes should not be manually created from UI

These are framework bootstrapping DocTypes:

```text
Module Def
DocType
DocField
DocType Action
DocType Link
DocPerm
DocType State
```

They must be defined by JSON files and synced during installation/migration.

### 4.3 Builder output rule

The UI builder must generate files like:

```text
modules/{module_name}/doctype/{doctype_slug}/{doctype_slug}.json
```

Examples:

```text
modules/core/doctype/docfield/docfield.json
modules/selling/doctype/customer/customer.json
modules/transport/doctype/builty/builty.json
```

### 4.4 Site installation rule

Later, creating a site should do this:

```text
Create database
  ↓
Run bootstrap migrations
  ↓
Sync Core JSON
  ↓
Sync installed modules
  ↓
Record site installation
  ↓
Record installed modules
```

Current `door_app` database is only a dev site.

---

## 5. What Is Missing / Must Be Inspected

### 5.1 Check actual repo files

Codex must inspect whether these exist and compile:

```text
cmd/server/main.go
cmd/sync-doctypes/main.go
internal/config/config.go
internal/db/db.go
internal/http/routes.go
internal/http/server.go
internal/auth/*.go
internal/core/doctype/schema.go
internal/core/doctype/sync.go
internal/core/api/*.go
public/index.html
public/app.js
public/styles.css
modules/core/**/*.json
migrations/*.sql
```

### 5.2 Check compile errors

Run:

```powershell
go test ./...
```

and:

```powershell
go run .\cmd\sync-doctypes
```

and:

```powershell
go run .\cmd\server
```

Fix compile errors carefully.

### 5.3 Check mismatch between DocField schema and sync insert

The expanded `core_docfield` table has many columns.

Codex must verify:

- `DocFieldJSON` struct contains matching fields.
- `sync.go` inserts all needed fields.
- Old columns still work:
  - `required`
  - `unique_field`
  - `default_value`
  - `depends_on`
  - `validation_rule`
- New columns work:
  - `reqd`
  - `columns`
  - `length`
  - `precision_value`
  - `search_index`
  - `in_filter`
  - `in_global_search`
  - `fetch_from`
  - `mandatory_depends_on`
  - `read_only_depends_on`
  - `permlevel`
  - `print_width`
  - `width`
  - `link_filters`
  - etc.

### 5.4 Add FlexBool support

Frappe-style JSON often uses:

```json
"reqd": 1,
"hidden": 1,
"in_list_view": 1
```

Go normal bool expects:

```json
"reqd": true
```

Missing feature:

```text
FlexBool type that accepts true/false, 1/0, "1"/"0", "true"/"false"
```

This is important before importing real Frappe-like JSON.

### 5.5 Add links/permissions/states API

Missing endpoints:

```text
GET /api/core/doctypes/:name/links
GET /api/core/doctypes/:name/permissions
GET /api/core/doctypes/:name/states
```

The UI should eventually show these sections.

### 5.6 Add module-level JSON

Missing:

```text
modules/core/module.json
```

Suggested format:

```json
{
  "name": "Core",
  "label": "Core",
  "version": "0.0.1",
  "is_core": true,
  "enabled": true,
  "description": "Framework core metadata module"
}
```

Sync engine should read module.json before doctype JSON files.

### 5.7 Save UI DocType JSON to disk

Currently `POST /api/core/doctypes` syncs JSON into DB but may not save file.

Missing rule:

```text
POST /api/core/doctypes
  ↓
Validate JSON
  ↓
Write to modules/{module}/doctype/{slug}/{slug}.json
  ↓
Sync into metadata tables
  ↓
Log source path
```

This is important because file JSON is source of truth.

### 5.8 Migration planner missing

Need future engine:

```text
internal/core/migrate/planner.go
internal/core/migrate/apply.go
```

Routes later:

```text
POST /api/core/doctypes/:name/migration-plan
POST /api/core/doctypes/:name/apply-migration
```

Planner should compare:

```text
core_docfield metadata
vs
information_schema.columns
```

Then show:

```text
create_table
add_column
alter_column
create_index
manual_review_required
```

### 5.9 Installation/site manager missing

Need future structure:

```text
internal/site/manager.go
internal/site/migrate.go
internal/site/install.go
```

Need control DB later, but not urgent for current single dev database.

### 5.10 Naming cleanup later

Current module is `first-brick`.

Later final name can change.

For now do not rename unless user requests.

---

## 6. Recommended Next Development Order

### Phase A: Finish Core metadata chapter

1. Make sync engine compile.
2. Add FlexBool.
3. Add module.json support.
4. Add links/permissions/states sync.
5. Add links/permissions/states GET APIs.
6. Add UI display tabs for fields/actions/links/permissions/states.
7. Add save-to-disk for UI-created DocTypes.

### Phase B: Migration planner

1. Build table-name safe rules.
2. Build fieldtype-to-Postgres mapping.
3. Build migration plan endpoint.
4. Build migration apply endpoint.
5. Record migration in `core_migration_log`.
6. Do not allow destructive operations without explicit confirmation.

### Phase C: Builder

1. Form builder reads DocField schema.
2. Field editor UI.
3. Child table editor UI.
4. Permissions editor UI.
5. Actions/links/states editor UI.
6. Save builder output as JSON file.

### Phase D: Site installation

1. Control database.
2. Create site database.
3. Bootstrap migrations.
4. Sync core module.
5. Install selected modules.
6. Record installation.

---

## 7. Complete Codex Prompt

Use this prompt in Codex from the repo root.

```text
You are working on a Go + PostgreSQL project at E:\dev\first-brick.

Goal:
Complete and stabilize the Core DocType metadata chapter of a Frappe-like framework written in Go. Do not build the full framework yet. Focus on making the current Core metadata engine correct, compiling, and ready for the next migration planner step.

Current architecture:
- Go backend uses Fiber.
- PostgreSQL driver uses pgx/pgxpool.
- Migrations use Goose.
- Current DB URL is postgres://door:door@localhost:5432/door_app?sslmode=disable.
- Current module name is first-brick.
- Core metadata is stored in fixed bootstrap tables:
  - core_module_def
  - core_doctype
  - core_docfield
  - core_doctype_action
  - core_doctype_link
  - core_docperm
  - core_doctype_state
  - core_doctype_migration_log
  - core_migration_log
  - core_site_installation
  - core_installed_module
- Core DocType JSON files should live under:
  modules/core/doctype/{doctype_slug}/{doctype_slug}.json
- Each DocType must have its own folder and JSON file.
- Do not create one giant all-in-one schema file.

Important design rules:
1. Core metadata tables are bootstrap engine tables, not normal generated business DocTypes.
2. Core DocTypes like DocField, DocType, DocPerm, DocType Link, etc. are represented as metadata records but physically stored in core_* tables.
3. UI save may auto-sync metadata into core_* tables.
4. UI save must NOT blindly create or alter physical business tables yet.
5. Physical schema changes need a future migration planner and explicit Apply Migration button.
6. JSON files should become the source of truth, so UI-created DocTypes should eventually be written to modules/{module}/doctype/{slug}/{slug}.json before syncing.

Your tasks:

Task 1: Inspect the repo
- List the relevant existing files.
- Inspect:
  - cmd/server/main.go
  - cmd/sync-doctypes/main.go
  - internal/config/config.go
  - internal/db/db.go
  - internal/http/routes.go
  - internal/http/server.go
  - internal/core/doctype/schema.go
  - internal/core/doctype/sync.go
  - internal/core/api/*.go
  - migrations/*.sql
  - modules/core/**/*.json
  - public/index.html
  - public/app.js
  - public/styles.css

Task 2: Make the project compile
- Run gofmt on edited Go files.
- Run go test ./...
- Fix compile errors.
- Do not introduce unrelated features.

Task 3: Stabilize DocField schema mapping
- Verify the latest core_docfield migration columns match DocFieldJSON and sync.go insert logic.
- Ensure sync.go saves all currently supported DocField properties.
- Preserve compatibility with both required and reqd, and both unique and unique_field.
- Ensure default_value maps from JSON key "default".
- Ensure precision maps to database column precision_value.
- Ensure link_filters is handled safely for JSONB. If raw text is invalid JSON, save null or {} rather than crashing unexpectedly.

Task 4: Add FlexBool support
- Implement a small type in internal/core/doctype/schema.go or a new file.
- It must unmarshal all of these as bool:
  - true / false
  - 1 / 0
  - "1" / "0"
  - "true" / "false"
  - "yes" / "no"
- Update structs where needed, or add a conversion method that returns normal bool values for sync.
- Keep API output simple and normal boolean where possible.

Task 5: Complete child metadata sync
- Ensure DocTypeJSON supports:
  - fields
  - actions
  - links
  - permissions
  - states
- Ensure sync.go deletes and reinserts child rows for:
  - core_docfield
  - core_doctype_action
  - core_doctype_link
  - core_docperm
  - core_doctype_state
- Use one transaction per DocType.
- Write success log into core_doctype_migration_log or core_migration_log consistently.
- Avoid partial sync.

Task 6: Add module.json support
- Add modules/core/module.json if missing.
- Format:
  {
    "name": "Core",
    "label": "Core",
    "version": "0.0.1",
    "is_core": true,
    "enabled": true,
    "description": "Framework core metadata module"
  }
- Update sync command to read module.json files before doctype JSON files.
- Upsert core_module_def from module.json.

Task 7: Complete missing Core API endpoints
- Existing endpoints likely include:
  GET /api/core/doctypes
  POST /api/core/doctypes
  GET /api/core/doctypes/:name
  GET /api/core/doctypes/:name/fields
  GET /api/core/doctypes/:name/actions
- Add if missing:
  GET /api/core/doctypes/:name/links
  GET /api/core/doctypes/:name/permissions
  GET /api/core/doctypes/:name/states
- Return JSON shape:
  {
    "doctype": "DocType Name",
    "data": [...]
  }

Task 8: Improve UI only minimally
- Do not rebuild UI fully.
- Ensure /desk works.
- Ensure public assets load.
- Ensure Save + Sync still works.
- If easy, display fields/actions/links/permissions/states counts in preview.

Task 9: Add safe save-to-disk helper if simple
- For POST /api/core/doctypes, after validating JSON:
  - slugify module and doctype name
  - write JSON to modules/{module_slug}/doctype/{doctype_slug}/{doctype_slug}.json
  - then sync from that saved JSON path
- If this is too much for this pass, add TODO comments and keep DB sync working.

Task 10: Add a report file
Create or update docs/core-doctype-status.md with:
- What exists
- What was fixed
- Remaining gaps
- Next recommended step: Schema Migration Planner

Validation commands:
1. gofmt edited files
2. go test ./...
3. go run .\cmd\sync-doctypes
4. go run .\cmd\server
5. Test endpoints:
   - http://127.0.0.1:8080/api/core/doctypes
   - http://127.0.0.1:8080/api/core/doctypes/DocType
   - http://127.0.0.1:8080/api/core/doctypes/DocType/fields
   - http://127.0.0.1:8080/api/core/doctypes/DocType/actions
   - http://127.0.0.1:8080/api/core/doctypes/DocType/links
   - http://127.0.0.1:8080/api/core/doctypes/DocType/permissions
   - http://127.0.0.1:8080/api/core/doctypes/DocType/states

Do not:
- Rename the project.
- Add React.
- Add HTMX/Tailwind yet.
- Build physical table migration yet.
- Change auth unless compile errors require it.
- Create business DocTypes yet.

Expected outcome:
A compiling repo where Core metadata JSON sync works reliably, Core APIs expose full DocType model, and the next step is clearly ready: Schema Migration Planner.
```

---

## 8. Next Human Step After Codex

After Codex finishes, run:

```powershell
go test ./...
```

Then:

```powershell
go run .\cmd\sync-doctypes
```

Then:

```powershell
go run .\cmd\server
```

Then open:

```text
http://127.0.0.1:8080/desk
```

And test:

```text
http://127.0.0.1:8080/api/core/doctypes
http://127.0.0.1:8080/api/core/doctypes/DocType/fields
http://127.0.0.1:8080/api/core/doctypes/DocType/actions
http://127.0.0.1:8080/api/core/doctypes/DocType/links
http://127.0.0.1:8080/api/core/doctypes/DocType/permissions
http://127.0.0.1:8080/api/core/doctypes/DocType/states
```

---

## 9. Next Chapter After This Report

The next technical chapter should be:

```text
Schema Migration Planner
```

It should not directly create tables. It should first generate a plan:

```text
DocType: Customer
Target table: customer

Plan:
- CREATE TABLE customer (...)
- ADD COLUMN customer_name TEXT NOT NULL
- ADD COLUMN email TEXT
- CREATE INDEX idx_customer_email
```

Then UI can show:

```text
Preview Migration
Apply Migration
```

Only then actual PostgreSQL DDL should run.
