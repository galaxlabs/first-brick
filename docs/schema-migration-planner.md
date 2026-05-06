# Schema Migration Planner

The Schema Migration Planner creates an explicit preview/apply flow for physical DocType tables. Saving a DocType still only writes JSON and syncs metadata; it never creates or alters physical business tables automatically.

## Safe Rules

- Physical table names use `tab_<slug>`, for example `Customer Group` becomes `tab_customer_group`.
- The planner reads from `core_doctype` and `core_docfield`.
- Preview checks `information_schema` and returns planned operations plus warnings.
- Apply runs only v1-safe `create_table` and `add_column` operations.
- Existing columns are never dropped, renamed, or altered.
- Type mismatches are reported as unsupported changes.
- Index SQL is previewed for unique/search fields, but v1 apply does not execute index operations.

## System Columns

All physical DocType tables include:

```sql
id BIGSERIAL PRIMARY KEY
name TEXT NOT NULL UNIQUE
owner TEXT
creation TIMESTAMPTZ NOT NULL DEFAULT NOW()
modified TIMESTAMPTZ NOT NULL DEFAULT NOW()
modified_by TEXT
docstatus INT NOT NULL DEFAULT 0
idx INT NOT NULL DEFAULT 0
```

Child tables also include:

```sql
parent TEXT
parentfield TEXT
parenttype TEXT
```

DocFields using these reserved names are skipped with a warning.

## Field Mapping

| DocField type | PostgreSQL type |
| --- | --- |
| Data, Text, Small Text, Long Text, Code | TEXT |
| JSON | JSONB |
| Int | INTEGER |
| Float | DOUBLE PRECISION |
| Currency | NUMERIC(18, 6) |
| Check | BOOLEAN NOT NULL DEFAULT FALSE |
| Date | DATE |
| Datetime | TIMESTAMPTZ |
| Time | TIME |
| Select, Link, Attach | TEXT |
| Table | skipped for v1 |

Unsupported fieldtypes create warnings and make the plan unsafe to apply.

## API

- `GET /api/core/doctypes/:name/migration-plan`
- `POST /api/core/doctypes/:name/apply-migration`

Successful apply records a `schema` row in `core_migration_log`.

## Current Limitations

- No drop-column, rename-column, or alter-column behavior.
- No foreign keys for Link fields.
- No child relationship migration beyond child table system columns.
- No automatic migration on DocType save.
- No rollback generation yet.
