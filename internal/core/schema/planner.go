package schema

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Planner struct {
	DB *pgxpool.Pool
}

func NewPlanner(db *pgxpool.Pool) *Planner {
	return &Planner{DB: db}
}

func (p *Planner) Build(ctx context.Context, doctype string, tableName string, fields []DocField) (MigrationPlan, error) {
	if err := ValidateTableName(tableName); err != nil {
		return MigrationPlan{}, err
	}

	exists, err := p.tableExists(ctx, tableName)
	if err != nil {
		return MigrationPlan{}, err
	}

	plan := MigrationPlan{
		DocType:    doctype,
		TableName:  tableName,
		Exists:     exists,
		Operations: []PlanOperation{},
	}

	if !exists {
		return p.planCreateTable(ctx, plan, fields), nil
	}

	columns, err := p.columns(ctx, tableName)
	if err != nil {
		return MigrationPlan{}, err
	}

	for _, field := range fields {
		p.planExistingField(&plan, columns, field)
	}

	return plan, nil
}

func (p *Planner) planCreateTable(_ context.Context, plan MigrationPlan, fields []DocField) MigrationPlan {
	definitions := []string{
		"id BIGSERIAL PRIMARY KEY",
		"name TEXT NOT NULL UNIQUE",
		"owner TEXT",
		"docstatus INT NOT NULL DEFAULT 0",
		"idx INT NOT NULL DEFAULT 0",
		"created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()",
		"updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()",
	}

	for _, field := range fields {
		operation, ok := planColumnOperation(plan.TableName, field, false)
		if !ok {
			plan.Operations = append(plan.Operations, operation)
			continue
		}
		definition, _ := columnDefinition(field, false)
		definitions = append(definitions, definition)
	}

	sql := fmt.Sprintf("CREATE TABLE %s (\n    %s\n);", quoteIdent(plan.TableName), strings.Join(definitions, ",\n    "))
	plan.Operations = append([]PlanOperation{{
		Action:  "create_table",
		Table:   plan.TableName,
		SQL:     sql,
		Message: "Create physical table for DocType",
	}}, plan.Operations...)

	for _, field := range fields {
		planIndexOperations(&plan, field)
	}

	return plan
}

func (p *Planner) planExistingField(plan *MigrationPlan, columns map[string]string, field DocField) {
	operation, ok := planColumnOperation(plan.TableName, field, true)
	if !ok {
		plan.Operations = append(plan.Operations, operation)
		return
	}

	existingType, exists := columns[field.Fieldname]
	if exists {
		expectedType := strings.ToLower(fieldTypeSQL[field.Fieldtype])
		if !compatibleType(existingType, expectedType) {
			plan.Operations = append(plan.Operations, PlanOperation{
				Action:    "warning",
				Table:     plan.TableName,
				Column:    field.Fieldname,
				Fieldname: field.Fieldname,
				Fieldtype: field.Fieldtype,
				Message:   fmt.Sprintf("Column exists with type %s; expected %s. Type changes are not planned in v1.", existingType, fieldTypeSQL[field.Fieldtype]),
			})
			return
		}

		plan.Operations = append(plan.Operations, PlanOperation{
			Action:    "skip_field",
			Table:     plan.TableName,
			Column:    field.Fieldname,
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Message:   "Column already exists",
		})
		return
	}

	definition, nullableRequired := columnDefinition(field, true)
	sql := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s;", quoteIdent(plan.TableName), definition)
	plan.Operations = append(plan.Operations, PlanOperation{
		Action:    "add_column",
		Table:     plan.TableName,
		Column:    field.Fieldname,
		Fieldname: field.Fieldname,
		Fieldtype: field.Fieldtype,
		SQL:       sql,
		Message:   "Add missing DocField column",
	})

	if nullableRequired {
		plan.Operations = append(plan.Operations, PlanOperation{
			Action:    "warning",
			Table:     plan.TableName,
			Column:    field.Fieldname,
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Message:   "Required field has no default; existing table column will be added nullable in v1.",
		})
	}

	planIndexOperations(plan, field)
}

func planColumnOperation(tableName string, field DocField, _ bool) (PlanOperation, bool) {
	if layoutFieldTypes[field.Fieldtype] {
		return PlanOperation{
			Action:    "skip_field",
			Table:     tableName,
			Column:    field.Fieldname,
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Message:   "Layout/control field does not create a physical column",
		}, false
	}

	if field.Fieldname == "name" {
		return PlanOperation{
			Action:    "skip_field",
			Table:     tableName,
			Column:    field.Fieldname,
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Message:   "Base table already includes the name column",
		}, false
	}

	if _, ok := fieldTypeSQL[field.Fieldtype]; !ok {
		return PlanOperation{
			Action:    "warning",
			Table:     tableName,
			Column:    field.Fieldname,
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Message:   "Unknown fieldtype; no column will be created",
		}, false
	}

	if err := ValidateColumnName(field.Fieldname); err != nil {
		return PlanOperation{
			Action:    "warning",
			Table:     tableName,
			Column:    field.Fieldname,
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			Message:   err.Error(),
			Dangerous: true,
		}, false
	}

	return PlanOperation{}, true
}

func planIndexOperations(plan *MigrationPlan, field DocField) {
	if field.Fieldname == "" || field.Fieldname == "name" || fieldTypeSQL[field.Fieldtype] == "" {
		return
	}

	unique := field.Unique || field.UniqueField
	if unique {
		index := indexName(plan.TableName, field.Fieldname, true)
		plan.Operations = append(plan.Operations, PlanOperation{
			Action:    "create_index",
			Table:     plan.TableName,
			Column:    field.Fieldname,
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			SQL:       fmt.Sprintf("CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s (%s);", quoteIdent(index), quoteIdent(plan.TableName), quoteIdent(field.Fieldname)),
			Message:   "Unique field should use a unique index. v1 shows index SQL but apply only runs table/column operations.",
		})
	}

	if field.SearchIndex {
		index := indexName(plan.TableName, field.Fieldname, false)
		plan.Operations = append(plan.Operations, PlanOperation{
			Action:    "create_index",
			Table:     plan.TableName,
			Column:    field.Fieldname,
			Fieldname: field.Fieldname,
			Fieldtype: field.Fieldtype,
			SQL:       fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s);", quoteIdent(index), quoteIdent(plan.TableName), quoteIdent(field.Fieldname)),
			Message:   "Search index SQL is planned but not applied in v1.",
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

func compatibleType(existing string, expected string) bool {
	existing = strings.ToLower(existing)
	expected = strings.ToLower(expected)

	aliases := map[string][]string{
		"text":                     {"text"},
		"jsonb":                    {"jsonb"},
		"bigint":                   {"bigint"},
		"integer":                  {"int", "integer"},
		"double precision":         {"double precision"},
		"numeric":                  {"numeric(18,6)", "numeric"},
		"boolean":                  {"boolean"},
		"date":                     {"date"},
		"timestamp with time zone": {"timestamptz", "timestamp with time zone"},
		"time without time zone":   {"time", "time without time zone"},
	}

	for canonical, values := range aliases {
		if existing == canonical {
			for _, value := range values {
				if expected == value {
					return true
				}
			}
		}
	}

	return existing == expected
}
