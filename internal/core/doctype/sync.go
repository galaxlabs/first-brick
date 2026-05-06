package doctype

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SyncResult struct {
	FilePath string
	DocType  string
	Status   string
	Message  string
}

type Syncer struct {
	DB *pgxpool.Pool
}

func NewSyncer(db *pgxpool.Pool) *Syncer {
	return &Syncer{DB: db}
}

func boolValue(value FlexBool) bool {
	return value.Bool()
}

func boolIsSet(value FlexBool) bool {
	return value.IsSet()
}

func (s *Syncer) SyncAll(rootPath string) ([]SyncResult, error) {
	var results []SyncResult

	moduleFiles, err := findModuleJSONFiles(rootPath)
	if err != nil {
		return results, err
	}

	for _, filePath := range moduleFiles {
		result := SyncResult{
			FilePath: filePath,
			Status:   "pending",
		}

		module, err := readModuleJSON(filePath)
		if err != nil {
			result.Status = "failed"
			result.Message = err.Error()
			results = append(results, result)
			continue
		}

		result.DocType = "module:" + module.Name

		if err := s.SyncModule(module); err != nil {
			result.Status = "failed"
			result.Message = err.Error()
			results = append(results, result)
			continue
		}

		result.Status = "success"
		result.Message = "module synced"
		results = append(results, result)
	}

	files, err := findDocTypeJSONFiles(rootPath)
	if err != nil {
		return results, err
	}

	for _, filePath := range files {
		result := SyncResult{
			FilePath: filePath,
			Status:   "pending",
		}

		doc, raw, err := readDocTypeJSON(filePath)
		if err != nil {
			result.Status = "failed"
			result.Message = err.Error()
			results = append(results, result)
			continue
		}

		result.DocType = doc.Name

		hash := hashBytes(raw)

		err = s.SyncOne(filePath, hash, doc)
		if err != nil {
			result.Status = "failed"
			result.Message = err.Error()
			results = append(results, result)
			continue
		}

		result.Status = "success"
		result.Message = "synced"
		results = append(results, result)
	}

	return results, nil
}

func (s *Syncer) SyncModule(module ModuleJSON) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if module.Name == "" {
		return fmt.Errorf("module name is required")
	}

	if module.Label == "" {
		module.Label = module.Name
	}

	enabled := true
	if module.Enabled.Bool() {
		enabled = module.Enabled.Bool()
	}

	_, err := s.DB.Exec(ctx, `
		INSERT INTO core_module_def (name, label, description, is_core, enabled)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (name)
		DO UPDATE SET
			label = EXCLUDED.label,
			description = EXCLUDED.description,
			is_core = EXCLUDED.is_core,
			enabled = EXCLUDED.enabled,
			updated_at = NOW()
	`, module.Name, module.Label, module.Description, boolValue(module.IsCore), enabled)

	return err
}

func (s *Syncer) SyncOne(jsonPath string, jsonHash string, doc DocTypeJSON) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if doc.Name == "" {
		return fmt.Errorf("doctype name is required")
	}

	if doc.Module == "" {
		return fmt.Errorf("module is required for doctype %s", doc.Name)
	}

	if doc.TableName == "" {
		return fmt.Errorf("table_name is required for doctype %s", doc.Name)
	}

	if doc.Label == "" {
		doc.Label = doc.Name
	}

	if doc.NamingRule == "" {
		doc.NamingRule = "autoname"
	}

	if err := s.ensureModule(ctx, tx, doc); err != nil {
		return err
	}

	if err := s.upsertDocType(ctx, tx, doc, jsonHash); err != nil {
		return err
	}

	if err := s.syncFields(ctx, tx, doc); err != nil {
		return err
	}

	if err := s.syncActions(ctx, tx, doc); err != nil {
		return err
	}

	if err := s.syncLinks(ctx, tx, doc); err != nil {
		return err
	}

	if err := s.syncPermissions(ctx, tx, doc); err != nil {
		return err
	}

	if err := s.syncStates(ctx, tx, doc); err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO core_doctype_migration_log (
			doctype,
			json_path,
			json_hash,
			migration_type,
			status,
			message
		)
		VALUES ($1, $2, $3, 'sync', 'success', 'DocType synced from JSON')
	`, doc.Name, jsonPath, jsonHash)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *Syncer) ensureModule(ctx context.Context, tx pgx.Tx, doc DocTypeJSON) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO core_module_def (name, label, is_core, enabled)
		VALUES ($1, $2, $3, TRUE)
		ON CONFLICT (name)
		DO UPDATE SET
			label = EXCLUDED.label,
			is_core = EXCLUDED.is_core,
			updated_at = NOW()
	`, doc.Module, doc.Module, boolValue(doc.IsCore))

	return err
}

func (s *Syncer) upsertDocType(ctx context.Context, tx pgx.Tx, doc DocTypeJSON, jsonHash string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO core_doctype (
			name,
			module,
			label,
			table_name,
			is_single,
			is_submittable,
			is_tree,
			is_child_table,
			allow_import,
			allow_export,
			track_changes,
			controller,
			route,
			naming_rule,
			json_hash
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15
		)
		ON CONFLICT (name)
		DO UPDATE SET
			module = EXCLUDED.module,
			label = EXCLUDED.label,
			table_name = EXCLUDED.table_name,
			is_single = EXCLUDED.is_single,
			is_submittable = EXCLUDED.is_submittable,
			is_tree = EXCLUDED.is_tree,
			is_child_table = EXCLUDED.is_child_table,
			allow_import = EXCLUDED.allow_import,
			allow_export = EXCLUDED.allow_export,
			track_changes = EXCLUDED.track_changes,
			controller = EXCLUDED.controller,
			route = EXCLUDED.route,
			naming_rule = EXCLUDED.naming_rule,
			json_hash = EXCLUDED.json_hash,
			updated_at = NOW()
	`, doc.Name, doc.Module, doc.Label, doc.TableName, boolValue(doc.IsSingle),
		boolValue(doc.IsSubmittable), boolValue(doc.IsTree), boolValue(doc.IsChildTable), boolValue(doc.AllowImport),
		boolValue(doc.AllowExport), boolValue(doc.TrackChanges), doc.Controller, doc.Route,
		doc.NamingRule, jsonHash)

	return err
}

func (s *Syncer) syncFields(ctx context.Context, tx pgx.Tx, doc DocTypeJSON) error {
	_, err := tx.Exec(ctx, `DELETE FROM core_docfield WHERE doctype = $1`, doc.Name)
	if err != nil {
		return err
	}

	for _, field := range doc.Fields {
		if field.Fieldname == "" {
			return fmt.Errorf("fieldname is required in doctype %s", doc.Name)
		}

		if field.Label == "" {
			field.Label = field.Fieldname
		}

		if field.Fieldtype == "" {
			field.Fieldtype = "Data"
		}

		required := boolValue(field.Required) || boolValue(field.Reqd)
		uniqueField := boolValue(field.Unique) || boolValue(field.UniqueField)

		linkFilters, err := validLinkFilters(doc.Name, field)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO core_docfield (
				doctype,
				fieldname,
				label,
				fieldtype,
				options,
				required,
				reqd,
				unique_field,
				read_only,
				hidden,
				in_list_view,
				in_standard_filter,
				in_filter,
				in_global_search,
				in_preview,
				in_import_template,
				search_index,
				sticky,
				idx,
				columns,
				length,
				precision_value,
				non_negative,
				default_value,
				description,
				depends_on,
				mandatory_depends_on,
				read_only_depends_on,
				collapsible,
				collapsible_depends_on,
				hide_border,
				fetch_from,
				fetch_if_empty,
				bold,
				translatable,
				allow_in_quick_entry,
				show_on_timeline,
				print_hide,
				print_hide_if_no_value,
				report_hide,
				print_width,
				width,
				max_height,
				permlevel,
				ignore_user_permissions,
				allow_on_submit,
				allow_bulk_edit,
				no_copy,
				set_only_once,
				remember_last_selected_value,
				ignore_xss_filter,
				alignment,
				placeholder,
				documentation_url,
				oldfieldname,
				oldfieldtype,
				hide_days,
				hide_seconds,
				sort_options,
				link_filters,
				make_attachment_public,
				mask,
				button_color,
				show_description_on_click,
				is_virtual,
				not_nullable,
				validation_rule
			)
			VALUES (
				$1, $2, $3, $4, $5,
				$6, $7, $8, $9, $10,
				$11, $12, $13, $14, $15,
				$16, $17, $18, $19, $20,
				$21, $22, $23, $24, $25,
				$26, $27, $28, $29, $30,
				$31, $32, $33, $34, $35,
				$36, $37, $38, $39, $40,
				$41, $42, $43, $44, $45,
				$46, $47, $48, $49, $50,
				$51, $52, $53, $54, $55,
				$56, $57, $58, $59, $60,
				$61, $62, $63, $64, $65,
				$66, $67
			)
		`,
			doc.Name,
			field.Fieldname,
			field.Label,
			field.Fieldtype,
			field.Options,
			required,
			required,
			uniqueField,
			boolValue(field.ReadOnly),
			boolValue(field.Hidden),
			boolValue(field.InListView),
			boolValue(field.InStandardFilter),
			boolValue(field.InFilter),
			boolValue(field.InGlobalSearch),
			boolValue(field.InPreview),
			boolValue(field.InImportTemplate),
			boolValue(field.SearchIndex),
			boolValue(field.Sticky),
			field.Idx,
			field.Columns,
			field.Length,
			field.Precision,
			boolValue(field.NonNegative),
			field.DefaultValue,
			field.Description,
			field.DependsOn,
			field.MandatoryDependsOn,
			field.ReadOnlyDependsOn,
			boolValue(field.Collapsible),
			field.CollapsibleDependsOn,
			boolValue(field.HideBorder),
			field.FetchFrom,
			boolValue(field.FetchIfEmpty),
			boolValue(field.Bold),
			boolValue(field.Translatable),
			boolValue(field.AllowInQuickEntry),
			boolValue(field.ShowOnTimeline),
			boolValue(field.PrintHide),
			boolValue(field.PrintHideIfNoValue),
			boolValue(field.ReportHide),
			field.PrintWidth,
			field.Width,
			field.MaxHeight,
			field.PermLevel,
			boolValue(field.IgnoreUserPermissions),
			boolValue(field.AllowOnSubmit),
			boolValue(field.AllowBulkEdit),
			boolValue(field.NoCopy),
			boolValue(field.SetOnlyOnce),
			boolValue(field.RememberLastSelectedValue),
			boolValue(field.IgnoreXSSFilter),
			field.Alignment,
			field.Placeholder,
			field.DocumentationURL,
			field.OldFieldname,
			field.OldFieldtype,
			boolValue(field.HideDays),
			boolValue(field.HideSeconds),
			boolValue(field.SortOptions),
			linkFilters,
			boolValue(field.MakeAttachmentPublic),
			boolValue(field.Mask),
			field.ButtonColor,
			boolValue(field.ShowDescriptionOnClick),
			boolValue(field.IsVirtual),
			boolValue(field.NotNullable),
			field.ValidationRule,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Syncer) syncActions(ctx context.Context, tx pgx.Tx, doc DocTypeJSON) error {
	_, err := tx.Exec(ctx, `DELETE FROM core_doctype_action WHERE doctype = $1`, doc.Name)
	if err != nil {
		return err
	}

	for _, action := range doc.Actions {
		if action.ActionName == "" {
			return fmt.Errorf("action_name is required in doctype %s", doc.Name)
		}

		if action.Label == "" {
			action.Label = action.ActionName
		}

		if action.ActionType == "" {
			action.ActionType = "server"
		}

		if action.Method == "" {
			action.Method = "POST"
		}

		enabled := true
		if boolIsSet(action.Enabled) {
			enabled = boolValue(action.Enabled)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO core_doctype_action (
				doctype,
				action_name,
				label,
				action_type,
				handler,
				route,
				method,
				permission,
				visible_when,
				enabled,
				idx
			)
			VALUES (
				$1, $2, $3, $4, $5,
				$6, $7, $8, $9, $10, $11
			)
		`, doc.Name, action.ActionName, action.Label, action.ActionType,
			action.Handler, action.Route, action.Method, action.Permission,
			action.VisibleWhen, enabled, action.Idx)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Syncer) syncLinks(ctx context.Context, tx pgx.Tx, doc DocTypeJSON) error {
	_, err := tx.Exec(ctx, `DELETE FROM core_doctype_link WHERE doctype = $1`, doc.Name)
	if err != nil {
		return err
	}

	for _, link := range doc.Links {
		if link.LinkDocType == "" {
			return fmt.Errorf("link_doctype is required in doctype %s", doc.Name)
		}

		if link.LinkFieldname == "" {
			return fmt.Errorf("link_fieldname is required in doctype %s", doc.Name)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO core_doctype_link (
				doctype,
				link_doctype,
				link_fieldname,
				parent_doctype,
				table_fieldname,
				group_name,
				hidden,
				is_child_table,
				custom,
				idx
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		`,
			doc.Name,
			link.LinkDocType,
			link.LinkFieldname,
			link.ParentDocType,
			link.TableFieldname,
			link.Group,
			boolValue(link.Hidden),
			boolValue(link.IsChildTable),
			boolValue(link.Custom),
			link.Idx,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Syncer) syncPermissions(ctx context.Context, tx pgx.Tx, doc DocTypeJSON) error {
	_, err := tx.Exec(ctx, `DELETE FROM core_docperm WHERE doctype = $1`, doc.Name)
	if err != nil {
		return err
	}

	for _, perm := range doc.Permissions {
		if perm.Role == "" {
			return fmt.Errorf("role is required in permissions for doctype %s", doc.Name)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO core_docperm (
				doctype,
				role,
				permlevel,
				if_owner,
				read,
				write,
				create_perm,
				delete_perm,
				submit,
				cancel,
				amend,
				report,
				export,
				import,
				share,
				print,
				email,
				select_perm,
				mask,
				idx
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)
		`,
			doc.Name,
			perm.Role,
			perm.PermLevel,
			boolValue(perm.IfOwner),
			boolValue(perm.Read),
			boolValue(perm.Write),
			boolValue(perm.Create),
			boolValue(perm.Delete),
			boolValue(perm.Submit),
			boolValue(perm.Cancel),
			boolValue(perm.Amend),
			boolValue(perm.Report),
			boolValue(perm.Export),
			boolValue(perm.Import),
			boolValue(perm.Share),
			boolValue(perm.Print),
			boolValue(perm.Email),
			boolValue(perm.Select),
			boolValue(perm.Mask),
			perm.Idx,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Syncer) syncStates(ctx context.Context, tx pgx.Tx, doc DocTypeJSON) error {
	_, err := tx.Exec(ctx, `DELETE FROM core_doctype_state WHERE doctype = $1`, doc.Name)
	if err != nil {
		return err
	}

	for _, state := range doc.States {
		if state.Title == "" {
			return fmt.Errorf("state title is required in doctype %s", doc.Name)
		}

		if state.Color == "" {
			state.Color = "Blue"
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO core_doctype_state (
				doctype,
				title,
				color,
				custom,
				idx
			)
			VALUES ($1,$2,$3,$4,$5)
		`,
			doc.Name,
			state.Title,
			state.Color,
			boolValue(state.Custom),
			state.Idx,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func validLinkFilters(doctypeName string, field DocFieldJSON) (any, error) {
	text := strings.TrimSpace(field.LinkFilters)
	if text == "" {
		return nil, nil
	}

	var raw any
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return nil, fmt.Errorf("invalid link_filters JSON for DocType %s, field %s: %w", doctypeName, field.Fieldname, err)
	}

	return text, nil
}

func findModuleJSONFiles(rootPath string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if isModuleJSONPath(rootPath, path) {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func findDocTypeJSONFiles(rootPath string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if isDocTypeJSONPath(rootPath, path) {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func isModuleJSONPath(rootPath string, path string) bool {
	parts, ok := normalizedRelativeParts(rootPath, path)
	if !ok {
		return false
	}

	return len(parts) == 2 && strings.EqualFold(parts[1], "module.json")
}

func isDocTypeJSONPath(rootPath string, path string) bool {
	parts, ok := normalizedRelativeParts(rootPath, path)
	if !ok {
		return false
	}

	if len(parts) != 4 {
		return false
	}

	if !strings.EqualFold(parts[1], "doctype") {
		return false
	}

	expectedFile := parts[2] + ".json"
	return strings.EqualFold(parts[3], expectedFile)
}

func normalizedRelativeParts(rootPath string, path string) ([]string, bool) {
	rel, err := filepath.Rel(rootPath, path)
	if err != nil {
		return nil, false
	}

	rel = filepath.Clean(rel)
	if rel == "." || strings.HasPrefix(rel, "..") {
		return nil, false
	}

	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) > 0 && strings.EqualFold(parts[0], "modules") {
		parts = parts[1:]
	}

	return parts, true
}

func readModuleJSON(filePath string) (ModuleJSON, error) {
	var module ModuleJSON

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return module, err
	}

	if err := json.Unmarshal(raw, &module); err != nil {
		return module, err
	}

	return module, nil
}

func readDocTypeJSON(filePath string) (DocTypeJSON, []byte, error) {
	var doc DocTypeJSON

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return doc, nil, err
	}

	if err := json.Unmarshal(raw, &doc); err != nil {
		return doc, raw, err
	}

	return doc, raw, nil
}

func hashBytes(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
