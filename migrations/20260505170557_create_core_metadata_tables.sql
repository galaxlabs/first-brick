-- +goose Up

CREATE TABLE IF NOT EXISTS core_module_def (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    label TEXT NOT NULL,
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    is_core BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS core_doctype (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    module TEXT NOT NULL,
    label TEXT NOT NULL,
    table_name TEXT NOT NULL UNIQUE,
    is_single BOOLEAN NOT NULL DEFAULT FALSE,
    is_submittable BOOLEAN NOT NULL DEFAULT FALSE,
    is_tree BOOLEAN NOT NULL DEFAULT FALSE,
    is_child_table BOOLEAN NOT NULL DEFAULT FALSE,
    allow_import BOOLEAN NOT NULL DEFAULT FALSE,
    allow_export BOOLEAN NOT NULL DEFAULT TRUE,
    track_changes BOOLEAN NOT NULL DEFAULT TRUE,
    controller TEXT,
    route TEXT,
    naming_rule TEXT NOT NULL DEFAULT 'autoname',
    json_hash TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS core_docfield (
    id BIGSERIAL PRIMARY KEY,
    doctype TEXT NOT NULL,
    fieldname TEXT NOT NULL,
    label TEXT NOT NULL,
    fieldtype TEXT NOT NULL,
    options TEXT,
    required BOOLEAN NOT NULL DEFAULT FALSE,
    unique_field BOOLEAN NOT NULL DEFAULT FALSE,
    read_only BOOLEAN NOT NULL DEFAULT FALSE,
    hidden BOOLEAN NOT NULL DEFAULT FALSE,
    in_list_view BOOLEAN NOT NULL DEFAULT FALSE,
    in_standard_filter BOOLEAN NOT NULL DEFAULT FALSE,
    idx INT NOT NULL DEFAULT 0,
    default_value TEXT,
    description TEXT,
    depends_on TEXT,
    validation_rule TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (doctype, fieldname)
);

CREATE TABLE IF NOT EXISTS core_doctype_action (
    id BIGSERIAL PRIMARY KEY,
    doctype TEXT NOT NULL,
    action_name TEXT NOT NULL,
    label TEXT NOT NULL,
    action_type TEXT NOT NULL DEFAULT 'server',
    handler TEXT,
    route TEXT,
    method TEXT DEFAULT 'POST',
    permission TEXT,
    visible_when TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    idx INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (doctype, action_name)
);

CREATE TABLE IF NOT EXISTS core_doctype_migration_log (
    id BIGSERIAL PRIMARY KEY,
    doctype TEXT NOT NULL,
    json_path TEXT NOT NULL,
    json_hash TEXT NOT NULL,
    migration_type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'success',
    message TEXT,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_core_doctype_module ON core_doctype(module);
CREATE INDEX IF NOT EXISTS idx_core_docfield_doctype ON core_docfield(doctype);
CREATE INDEX IF NOT EXISTS idx_core_doctype_action_doctype ON core_doctype_action(doctype);

-- +goose Down

DROP TABLE IF EXISTS core_doctype_migration_log;
DROP TABLE IF EXISTS core_doctype_action;
DROP TABLE IF EXISTS core_docfield;
DROP TABLE IF EXISTS core_doctype;
DROP TABLE IF EXISTS core_module_def;