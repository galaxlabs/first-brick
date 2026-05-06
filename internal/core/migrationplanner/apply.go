package migrationplanner

import (
	"context"
	"fmt"
	"strings"
)

func (p *Planner) Apply(ctx context.Context, doctypeName string) (MigrationPlan, int, error) {
	plan, meta, err := p.build(ctx, doctypeName)
	if err != nil {
		return MigrationPlan{}, 0, err
	}
	if !plan.Safe {
		_ = p.logMigration(ctx, meta, "failed", "Migration plan contains unsupported or unsafe operations.")
		return plan, 0, fmt.Errorf("migration plan is not safe to apply")
	}

	tx, err := p.DB.Begin(ctx)
	if err != nil {
		return plan, 0, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	applied := 0
	for _, operation := range plan.Operations {
		if !operation.Safe || operation.SQL == "" {
			continue
		}
		if operation.Type != "create_table" && operation.Type != "add_column" {
			continue
		}
		if _, err := tx.Exec(ctx, operation.SQL); err != nil {
			_ = p.logMigration(ctx, meta, "failed", err.Error())
			return plan, applied, err
		}
		applied++
	}

	message := fmt.Sprintf("Applied %d schema operation(s) for %s.", applied, plan.DocType)
	if _, err := tx.Exec(ctx, `
		INSERT INTO core_migration_log (
			site_name,
			module_name,
			doctype,
			migration_name,
			migration_type,
			status,
			message,
			json_hash
		)
		VALUES ($1, $2, $3, $4, 'schema', 'success', $5, $6)
	`, "current/dev", meta.Module, meta.Name, migrationName(meta.Name), message, meta.JSONHash); err != nil {
		return plan, applied, err
	}

	if err := tx.Commit(ctx); err != nil {
		_ = p.logMigration(ctx, meta, "failed", err.Error())
		return plan, applied, err
	}

	return plan, applied, nil
}

func (p *Planner) logMigration(ctx context.Context, meta docTypeMeta, status string, message string) error {
	_, err := p.DB.Exec(ctx, `
		INSERT INTO core_migration_log (
			site_name,
			module_name,
			doctype,
			migration_name,
			migration_type,
			status,
			message,
			json_hash
		)
		VALUES ($1, $2, $3, $4, 'schema', $5, $6, $7)
	`, "current/dev", meta.Module, meta.Name, migrationName(meta.Name), status, message, meta.JSONHash)
	return err
}

func migrationName(doctypeName string) string {
	return "schema_plan_" + strings.TrimPrefix(PhysicalTableName(doctypeName), "tab_")
}
