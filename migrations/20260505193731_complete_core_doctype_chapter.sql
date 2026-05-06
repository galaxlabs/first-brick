-- +goose Up

CREATE TABLE IF NOT EXISTS core_doctype_link (
    id BIGSERIAL PRIMARY KEY,
    doctype TEXT NOT NULL,
    link_doctype TEXT NOT NULL,
    link_fieldname TEXT NOT NULL,
    parent_doctype TEXT,
    table_fieldname TEXT,
    group_name TEXT,
    hidden BOOLEAN NOT NULL DEFAULT FALSE,
    is_child_table BOOLEAN NOT NULL DEFAULT FALSE,
    custom BOOLEAN NOT NULL DEFAULT FALSE,
    idx INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (doctype, link_doctype, link_fieldname)
);

CREATE TABLE IF NOT EXISTS core_docperm (
    id BIGSERIAL PRIMARY KEY,
    doctype TEXT NOT NULL,
    role TEXT NOT NULL,
    permlevel INT NOT NULL DEFAULT 0,
    if_owner BOOLEAN NOT NULL DEFAULT FALSE,

    read BOOLEAN NOT NULL DEFAULT FALSE,
    write BOOLEAN NOT NULL DEFAULT FALSE,
    create_perm BOOLEAN NOT NULL DEFAULT FALSE,
    delete_perm BOOLEAN NOT NULL DEFAULT FALSE,
    submit BOOLEAN NOT NULL DEFAULT FALSE,
    cancel BOOLEAN NOT NULL DEFAULT FALSE,
    amend BOOLEAN NOT NULL DEFAULT FALSE,

    report BOOLEAN NOT NULL DEFAULT FALSE,
    export BOOLEAN NOT NULL DEFAULT FALSE,
    import BOOLEAN NOT NULL DEFAULT FALSE,
    share BOOLEAN NOT NULL DEFAULT FALSE,
    print BOOLEAN NOT NULL DEFAULT FALSE,
    email BOOLEAN NOT NULL DEFAULT FALSE,
    select_perm BOOLEAN NOT NULL DEFAULT FALSE,
    mask BOOLEAN NOT NULL DEFAULT FALSE,

    idx INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (doctype, role, permlevel, if_owner)
);

CREATE TABLE IF NOT EXISTS core_doctype_state (
    id BIGSERIAL PRIMARY KEY,
    doctype TEXT NOT NULL,
    title TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT 'Blue',
    custom BOOLEAN NOT NULL DEFAULT FALSE,
    idx INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (doctype, title)
);

CREATE TABLE IF NOT EXISTS core_site_installation (
    id BIGSERIAL PRIMARY KEY,
    site_name TEXT NOT NULL UNIQUE,
    database_name TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL DEFAULT 'active',
    installed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS core_installed_module (
    id BIGSERIAL PRIMARY KEY,
    site_name TEXT NOT NULL,
    module_name TEXT NOT NULL,
    module_version TEXT NOT NULL DEFAULT '0.0.1',
    installed BOOLEAN NOT NULL DEFAULT TRUE,
    installed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (site_name, module_name)
);

CREATE TABLE IF NOT EXISTS core_migration_log (
    id BIGSERIAL PRIMARY KEY,
    site_name TEXT,
    module_name TEXT,
    doctype TEXT,
    migration_name TEXT NOT NULL,
    migration_type TEXT NOT NULL,
    status TEXT NOT NULL,
    message TEXT,
    json_hash TEXT,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_core_doctype_link_doctype
    ON core_doctype_link(doctype);

CREATE INDEX IF NOT EXISTS idx_core_docperm_doctype
    ON core_docperm(doctype);

CREATE INDEX IF NOT EXISTS idx_core_doctype_state_doctype
    ON core_doctype_state(doctype);

CREATE INDEX IF NOT EXISTS idx_core_migration_log_site
    ON core_migration_log(site_name);

CREATE INDEX IF NOT EXISTS idx_core_migration_log_doctype
    ON core_migration_log(doctype);

-- +goose Down

DROP TABLE IF EXISTS core_migration_log;
DROP TABLE IF EXISTS core_installed_module;
DROP TABLE IF EXISTS core_site_installation;
DROP TABLE IF EXISTS core_doctype_state;
DROP TABLE IF EXISTS core_docperm;
DROP TABLE IF EXISTS core_doctype_link;