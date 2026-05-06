# Module Install System

First Brick now has a first local module install and sync system.

This is local-only. It does not download packages, use a marketplace, or install remote apps.

## Module Folder Structure

Modules live under:

```text
modules/<module_slug>
```

Example:

```text
modules/core
modules/selling
modules/buying
modules/transport
```

Each module has:

```text
modules/<module_slug>/module.json
modules/<module_slug>/doctype/<doctype_slug>/<doctype_slug>.json
```

## module.json

Example:

```json
{
  "name": "Selling",
  "label": "Selling",
  "description": "Selling module",
  "version": "0.0.1",
  "is_core": false,
  "enabled": true
}
```

Loader rules:

- `name` is required.
- `label` defaults to `name`.
- `version` defaults to `0.0.1`.
- Only direct folders under `modules` are scanned.
- Folders without `module.json` are ignored.

## Commands

List local modules:

```powershell
go run .\cmd\first-brick module list
```

List local modules with install status for a site:

```powershell
go run .\cmd\first-brick module list --site dev.local
```

Install a module into a site database:

```powershell
go run .\cmd\first-brick module install selling --site dev.local
```

Sync one module into a site database:

```powershell
go run .\cmd\first-brick module sync selling --site dev.local
```

List installed modules for a site:

```powershell
go run .\cmd\first-brick module installed --site dev.local
```

## Install Flow

`module install`:

1. Resolves the registered site from the control database.
2. Builds the site database URL from `POSTGRES_ADMIN_URL`.
3. Loads `modules/<module_slug>/module.json`.
4. Upserts module metadata into `core_module_def`.
5. Syncs only DocTypes under that module.
6. Upserts `core_installed_module`.
7. Records a `module_install` row in `core_migration_log`.

## Sync Flow

`module sync`:

1. Resolves the registered site.
2. Loads the selected local module.
3. Syncs only that module's DocTypes.
4. Records a `module_sync` row in `core_migration_log`.

It does not mark an uninstalled module as installed.

## Demo Module

The first demo module is:

```text
modules/selling
```

It includes:

```text
Customer Group
```

Installing it adds the Selling module metadata and Customer Group DocType metadata to the selected site database.

## Current Limitations

- No remote app downloads.
- No marketplace.
- No dependency resolution between modules.
- No install/uninstall hooks.
- No physical business table creation during module install.
- Schema Migration Planner remains a separate explicit flow.

## Future App Marketplace Idea

Future app support can build on this local module installer:

- app manifest
- module dependencies
- semantic version checks
- install hooks
- package download and verification
- app install/uninstall commands
