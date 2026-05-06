# Next CLI Setup Plan

This is a planning note only. No setup commands are implemented in this chapter.

## 1. Project Setup Command

Future entry points:

- `cmd/setup`
- Later CLI form: `first-brick setup`

Planned responsibilities:

- Read project configuration and environment.
- Check required services and credentials.
- Initialize expected folders and baseline metadata if missing.
- Confirm target database/site settings before doing any write operation.
- Print a clear installation summary and next commands.

## 2. Database Setup Command

Planned responsibilities:

- Create the control/project database when requested.
- Run bootstrap migrations.
- Sync the Core module DocType metadata.
- Record installation metadata and migration state.
- Avoid physical business DocType table creation until the Schema Migration Planner is implemented.

## 3. Site Setup Command

Planned responsibilities:

- Create a site database.
- Run site migrations.
- Sync installed modules for that site.
- Record site installation and installed module versions.
- Prepare future multi-site boundaries without changing the current backend architecture yet.

## Guardrails

- Commands should be explicit and reviewable.
- Database creation and destructive operations should require clear confirmation.
- Metadata sync and schema migration should stay separate concerns.
- The Schema Migration Planner should be introduced before commands can create or alter business tables.
