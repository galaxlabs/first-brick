package migrationplanner

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Planner struct {
	DB *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Planner {
	return &Planner{DB: db}
}

func (p *Planner) Build(ctx context.Context, doctypeName string) (MigrationPlan, error) {
	plan, _, err := p.build(ctx, doctypeName)
	return plan, err
}

func (p *Planner) build(ctx context.Context, doctypeName string) (MigrationPlan, docTypeMeta, error) {
	meta, err := p.loadDocType(ctx, doctypeName)
	if err != nil {
		return MigrationPlan{}, docTypeMeta{}, err
	}

	fields, err := p.loadFields(ctx, meta.Name)
	if err != nil {
		return MigrationPlan{}, docTypeMeta{}, err
	}

	tableName := PhysicalTableName(meta.Name)
	exists, err := p.tableExists(ctx, tableName)
	if err != nil {
		return MigrationPlan{}, docTypeMeta{}, err
	}

	plan := MigrationPlan{
		DocType:    meta.Name,
		TableName:  tableName,
		Exists:     exists,
		Safe:       true,
		Operations: []MigrationOperation{},
		Warnings:   []string{},
	}

	if exists {
		columns, err := p.columns(ctx, tableName)
		if err != nil {
			return MigrationPlan{}, docTypeMeta{}, err
		}
		for _, field := range fields {
			p.planExistingField(&plan, tableName, columns, field)
		}
		plan.Safe = planIsSafe(plan)
		return plan, meta, nil
	}

	p.planCreateTable(&plan, tableName, meta.IsChildTable, fields)
	plan.Safe = planIsSafe(plan)
	return plan, meta, nil
}

func (p *Planner) loadDocType(ctx context.Context, doctypeName string) (docTypeMeta, error) {
	var meta docTypeMeta
	err := p.DB.QueryRow(ctx, `
		SELECT name, module, COALESCE(json_hash, ''), is_child_table
		FROM core_doctype
		WHERE name = $1
	`, doctypeName).Scan(&meta.Name, &meta.Module, &meta.JSONHash, &meta.IsChildTable)
	if errors.Is(err, pgx.ErrNoRows) {
		return docTypeMeta{}, fmt.Errorf("DocType not found")
	}
	return meta, err
}

func (p *Planner) loadFields(ctx context.Context, doctypeName string) ([]docFieldMeta, error) {
	rows, err := p.DB.Query(ctx, `
		SELECT
			fieldname,
			fieldtype,
			required,
			reqd,
			unique_field,
			search_index,
			COALESCE(default_value, '')
		FROM core_docfield
		WHERE doctype = $1
		ORDER BY idx, id
	`, doctypeName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	fields := []docFieldMeta{}
	for rows.Next() {
		var field docFieldMeta
		if err := rows.Scan(
			&field.Fieldname,
			&field.Fieldtype,
			&field.Required,
			&field.Reqd,
			&field.UniqueField,
			&field.SearchIndex,
			&field.DefaultValue,
		); err != nil {
			return nil, err
		}
		fields = append(fields, field)
	}
	return fields, rows.Err()
}

func (p *Planner) planCreateTable(plan *MigrationPlan, tableName string, isChildTable bool, fields []docFieldMeta) {
	definitions := []string{
		"id BIGSERIAL PRIMARY KEY",
		"name TEXT NOT NULL UNIQUE",
		"owner TEXT",
		"creation TIMESTAMPTZ NOT NULL DEFAULT NOW()",
		"modified TIMESTAMPTZ NOT NULL DEFAULT NOW()",
		"modified_by TEXT",
		"docstatus INT NOT NULL DEFAULT 0",
		"idx INT NOT NULL DEFAULT 0",
	}
	if isChildTable {
		definitions = append(definitions, "parent TEXT", "parentfield TEXT", "parenttype TEXT")
	}

	for _, field := range fields {
		if !planColumn(plan, tableName, field, false) {
			continue
		}
		definition, _ := columnDefinition(field, false)
		definitions = append(definitions, definition)
	}

	plan.Operations = append(plan.Operations, MigrationOperation{
		Type:    "create_table",
		SQL:     fmt.Sprintf("CREATE TABLE %s (\n    %s\n);", quoteIdent(tableName), strings.Join(definitions, ",\n    ")),
		Safe:    true,
		Message: "Create physical table for DocType",
	})

	for _, field := range fields {
		planIndexOperations(plan, tableName, field)
	}
}

func (p *Planner) planExistingField(plan *MigrationPlan, tableName string, columns map[string]string, field docFieldMeta) {
	if !planColumn(plan, tableName, field, true) {
		return
	}

	existingType, exists := columns[field.Fieldname]
	if exists {
		_, expectedType := columnDefinition(field, true)
		if !compatibleType(existingType, expectedType) {
			message := fmt.Sprintf("Column exists with type %s; expected %s. Type changes are not planned in v1.", existingType, expectedType)
			plan.Warnings = append(plan.Warnings, message)
			plan.Operations = append(plan.Operations, MigrationOperation{
				Type:       "unsupported_change",
				Fieldname:  field.Fieldname,
				Fieldtype:  field.Fieldtype,
				ColumnName: field.Fieldname,
				Safe:       false,
				Message:    message,
			})
			return
		}

		plan.Operations = append(plan.Operations, MigrationOperation{
			Type:       "skip_existing_column",
			Fieldname:  field.Fieldname,
			Fieldtype:  field.Fieldtype,
			ColumnName: field.Fieldname,
			Safe:       true,
			Message:    "Column already exists",
		})
		return
	}

	definition, _ := columnDefinition(field, true)
	plan.Operations = append(plan.Operations, MigrationOperation{
		Type:       "add_column",
		Fieldname:  field.Fieldname,
		Fieldtype:  field.Fieldtype,
		ColumnName: field.Fieldname,
		SQL:        fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s;", quoteIdent(tableName), definition),
		Safe:       true,
		Message:    "Add missing DocField column",
	})

	planIndexOperations(plan, tableName, field)
}

func planColumn(plan *MigrationPlan, tableName string, field docFieldMeta, _ bool) bool {
	if reservedColumns[field.Fieldname] {
		message := fmt.Sprintf("Reserved/system field %q is managed by the physical table base columns.", field.Fieldname)
		plan.Warnings = append(plan.Warnings, message)
		plan.Operations = append(plan.Operations, MigrationOperation{
			Type:       "skip_existing_column",
			Fieldname:  field.Fieldname,
			Fieldtype:  field.Fieldtype,
			ColumnName: field.Fieldname,
			Safe:       true,
			Message:    message,
		})
		return false
	}

	if layoutFieldTypes[field.Fieldtype] {
		message := fmt.Sprintf("Layout/control fieldtype %q does not create a physical column.", field.Fieldtype)
		plan.Warnings = append(plan.Warnings, message)
		plan.Operations = append(plan.Operations, MigrationOperation{
			Type:      "skip_existing_column",
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Safe:      true,
			Message:   message,
		})
		return false
	}

	if field.Fieldtype == "Table" {
		message := "Table field migration will be handled by child table relationship later."
		plan.Warnings = append(plan.Warnings, message)
		plan.Operations = append(plan.Operations, MigrationOperation{
			Type:      "unsupported_change",
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Safe:      true,
			Message:   message,
		})
		return false
	}

	if _, ok := fieldTypeSQL[field.Fieldtype]; !ok {
		message := fmt.Sprintf("Unsupported fieldtype %q for field %q; no column will be created.", field.Fieldtype, field.Fieldname)
		plan.Warnings = append(plan.Warnings, message)
		plan.Operations = append(plan.Operations, MigrationOperation{
			Type:      "unsupported_change",
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Safe:      false,
			Message:   message,
		})
		return false
	}

	if err := validateColumnName(field.Fieldname); err != nil {
		message := err.Error()
		plan.Warnings = append(plan.Warnings, message)
		plan.Operations = append(plan.Operations, MigrationOperation{
			Type:      "unsupported_change",
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Safe:      false,
			Message:   message,
		})
		return false
	}

	_ = tableName
	return true
}

func planIndexOperations(plan *MigrationPlan, tableName string, field docFieldMeta) {
	if field.Fieldname == "" || reservedColumns[field.Fieldname] || fieldTypeSQL[field.Fieldtype] == "" {
		return
	}
	if field.UniqueField {
		index := indexName(tableName, field.Fieldname, true)
		plan.Operations = append(plan.Operations, MigrationOperation{
			Type:       "add_unique_index",
			Fieldname:  field.Fieldname,
			Fieldtype:  field.Fieldtype,
			ColumnName: field.Fieldname,
			SQL:        fmt.Sprintf("CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s (%s);", quoteIdent(index), quoteIdent(tableName), quoteIdent(field.Fieldname)),
			Safe:       true,
			Message:    "Unique index is planned for preview; v1 apply does not execute index operations.",
		})
	}
	if field.SearchIndex {
		index := indexName(tableName, field.Fieldname, false)
		plan.Operations = append(plan.Operations, MigrationOperation{
			Type:       "add_index",
			Fieldname:  field.Fieldname,
			Fieldtype:  field.Fieldtype,
			ColumnName: field.Fieldname,
			SQL:        fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s);", quoteIdent(index), quoteIdent(tableName), quoteIdent(field.Fieldname)),
			Safe:       true,
			Message:    "Search index is planned for preview; v1 apply does not execute index operations.",
		})
	}
}

func (p *Planner) tableExists(ctx context.Context, tableName string) (bool, error) {
	var exists bool
	err := p.DB.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = current_schema()
				AND table_name = $1
		)
	`, tableName).Scan(&exists)
	return exists, err
}

func (p *Planner) columns(ctx context.Context, tableName string) (map[string]string, error) {
	rows, err := p.DB.Query(ctx, `
		SELECT column_name, data_type
		FROM information_schema.columns
		WHERE table_schema = current_schema()
			AND table_name = $1
	`, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns := map[string]string{}
	for rows.Next() {
		var name string
		var dataType string
		if err := rows.Scan(&name, &dataType); err != nil {
			return nil, err
		}
		columns[name] = strings.ToLower(dataType)
	}
	return columns, rows.Err()
}

func planIsSafe(plan MigrationPlan) bool {
	for _, operation := range plan.Operations {
		if !operation.Safe {
			return false
		}
	}
	return true
}
