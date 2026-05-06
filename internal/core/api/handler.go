package api

import (
	"context"
	"net/url"
	"time"

	"first-brick/internal/tenant"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{DB: db}
}

func (h *Handler) DBFromContext(c *fiber.Ctx) (*pgxpool.Pool, error) {
	return tenant.GetDB(c, h.DB)
}

func decodeParam(value string) string {
	decoded, err := url.PathUnescape(value)
	if err != nil {
		return value // Return original if decoding fails
	}
	return decoded
}

func (h *Handler) ListDocTypes(c *fiber.Ctx) error {
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := database.Query(ctx, `
		SELECT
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
			created_at,
			updated_at
		FROM core_doctype
		ORDER BY module, name
	`)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	defer rows.Close()

	var doctypes []fiber.Map

	for rows.Next() {
		var (
			name          string
			module        string
			label         string
			tableName     string
			isSingle      bool
			isSubmittable bool
			isTree        bool
			isChildTable  bool
			allowImport   bool
			allowExport   bool
			trackChanges  bool
			controller    *string
			route         *string
			namingRule    string
			createdAt     time.Time
			updatedAt     time.Time
		)

		err := rows.Scan(
			&name,
			&module,
			&label,
			&tableName,
			&isSingle,
			&isSubmittable,
			&isTree,
			&isChildTable,
			&allowImport,
			&allowExport,
			&trackChanges,
			&controller,
			&route,
			&namingRule,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		doctypes = append(doctypes, fiber.Map{
			"name":           name,
			"module":         module,
			"label":          label,
			"table_name":     tableName,
			"is_single":      isSingle,
			"is_submittable": isSubmittable,
			"is_tree":        isTree,
			"is_child_table": isChildTable,
			"allow_import":   allowImport,
			"allow_export":   allowExport,
			"track_changes":  trackChanges,
			"controller":     controller,
			"route":          route,
			"naming_rule":    namingRule,
			"created_at":     createdAt,
			"updated_at":     updatedAt,
		})
	}

	return c.JSON(fiber.Map{
		"data": doctypes,
	})
}

func (h *Handler) GetDocType(c *fiber.Ctx) error {
	name := decodeParam(c.Params("name"))
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var (
		module        string
		label         string
		tableName     string
		isSingle      bool
		isSubmittable bool
		isTree        bool
		isChildTable  bool
		allowImport   bool
		allowExport   bool
		trackChanges  bool
		controller    *string
		route         *string
		namingRule    string
		jsonHash      *string
		createdAt     time.Time
		updatedAt     time.Time
	)

	err = database.QueryRow(ctx, `
		SELECT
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
			json_hash,
			created_at,
			updated_at
		FROM core_doctype
		WHERE name = $1
	`, name).Scan(
		&module,
		&label,
		&tableName,
		&isSingle,
		&isSubmittable,
		&isTree,
		&isChildTable,
		&allowImport,
		&allowExport,
		&trackChanges,
		&controller,
		&route,
		&namingRule,
		&jsonHash,
		&createdAt,
		&updatedAt,
	)

	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "DocType not found",
		})
	}

	return c.JSON(fiber.Map{
		"data": fiber.Map{
			"name":           name,
			"module":         module,
			"label":          label,
			"table_name":     tableName,
			"is_single":      isSingle,
			"is_submittable": isSubmittable,
			"is_tree":        isTree,
			"is_child_table": isChildTable,
			"allow_import":   allowImport,
			"allow_export":   allowExport,
			"track_changes":  trackChanges,
			"controller":     controller,
			"route":          route,
			"naming_rule":    namingRule,
			"json_hash":      jsonHash,
			"created_at":     createdAt,
			"updated_at":     updatedAt,
		},
	})
}

func (h *Handler) GetDocTypeFields(c *fiber.Ctx) error {
	name := decodeParam(c.Params("name"))
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := database.Query(ctx, `
		SELECT
			fieldname,
			label,
			fieldtype,
			COALESCE(options, ''),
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
			COALESCE(default_value, ''),
			COALESCE(description, ''),
			COALESCE(depends_on, ''),
			COALESCE(validation_rule, ''),
			columns,
			length,
			COALESCE(precision_value, ''),
			non_negative,
			COALESCE(mandatory_depends_on, ''),
			COALESCE(read_only_depends_on, ''),
			collapsible,
			COALESCE(collapsible_depends_on, ''),
			hide_border,
			COALESCE(fetch_from, ''),
			fetch_if_empty,
			bold,
			translatable,
			allow_in_quick_entry,
			show_on_timeline,
			print_hide,
			print_hide_if_no_value,
			report_hide,
			COALESCE(print_width, ''),
			COALESCE(width, ''),
			COALESCE(max_height, ''),
			permlevel,
			ignore_user_permissions,
			allow_on_submit,
			allow_bulk_edit,
			no_copy,
			set_only_once,
			remember_last_selected_value,
			ignore_xss_filter,
			COALESCE(alignment, ''),
			COALESCE(placeholder, ''),
			COALESCE(documentation_url, ''),
			COALESCE(oldfieldname, ''),
			COALESCE(oldfieldtype, ''),
			hide_days,
			hide_seconds,
			sort_options,
			COALESCE(link_filters::text, ''),
			make_attachment_public,
			mask,
			COALESCE(button_color, ''),
			show_description_on_click,
			is_virtual,
			not_nullable
		FROM core_docfield
		WHERE doctype = $1
		ORDER BY idx, id
	`, name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	defer rows.Close()

	var fields []fiber.Map

	for rows.Next() {
		var (
			fieldname                 string
			label                     string
			fieldtype                 string
			options                   string
			required                  bool
			reqd                      bool
			uniqueField               bool
			readOnly                  bool
			hidden                    bool
			inListView                bool
			inStandardFilter          bool
			inFilter                  bool
			inGlobalSearch            bool
			inPreview                 bool
			inImportTemplate          bool
			searchIndex               bool
			sticky                    bool
			idx                       int
			defaultValue              string
			description               string
			dependsOn                 string
			validationRule            string
			columns                   int
			length                    int
			precision                 string
			nonNegative               bool
			mandatoryDependsOn        string
			readOnlyDependsOn         string
			collapsible               bool
			collapsibleDependsOn      string
			hideBorder                bool
			fetchFrom                 string
			fetchIfEmpty              bool
			bold                      bool
			translatable              bool
			allowInQuickEntry         bool
			showOnTimeline            bool
			printHide                 bool
			printHideIfNoValue        bool
			reportHide                bool
			printWidth                string
			width                     string
			maxHeight                 string
			permlevel                 int
			ignoreUserPermissions     bool
			allowOnSubmit             bool
			allowBulkEdit             bool
			noCopy                    bool
			setOnlyOnce               bool
			rememberLastSelectedValue bool
			ignoreXSSFilter           bool
			alignment                 string
			placeholder               string
			documentationURL          string
			oldFieldname              string
			oldFieldtype              string
			hideDays                  bool
			hideSeconds               bool
			sortOptions               bool
			linkFilters               string
			makeAttachmentPublic      bool
			mask                      bool
			buttonColor               string
			showDescriptionOnClick    bool
			isVirtual                 bool
			notNullable               bool
		)

		err := rows.Scan(
			&fieldname,
			&label,
			&fieldtype,
			&options,
			&required,
			&reqd,
			&uniqueField,
			&readOnly,
			&hidden,
			&inListView,
			&inStandardFilter,
			&inFilter,
			&inGlobalSearch,
			&inPreview,
			&inImportTemplate,
			&searchIndex,
			&sticky,
			&idx,
			&defaultValue,
			&description,
			&dependsOn,
			&validationRule,
			&columns,
			&length,
			&precision,
			&nonNegative,
			&mandatoryDependsOn,
			&readOnlyDependsOn,
			&collapsible,
			&collapsibleDependsOn,
			&hideBorder,
			&fetchFrom,
			&fetchIfEmpty,
			&bold,
			&translatable,
			&allowInQuickEntry,
			&showOnTimeline,
			&printHide,
			&printHideIfNoValue,
			&reportHide,
			&printWidth,
			&width,
			&maxHeight,
			&permlevel,
			&ignoreUserPermissions,
			&allowOnSubmit,
			&allowBulkEdit,
			&noCopy,
			&setOnlyOnce,
			&rememberLastSelectedValue,
			&ignoreXSSFilter,
			&alignment,
			&placeholder,
			&documentationURL,
			&oldFieldname,
			&oldFieldtype,
			&hideDays,
			&hideSeconds,
			&sortOptions,
			&linkFilters,
			&makeAttachmentPublic,
			&mask,
			&buttonColor,
			&showDescriptionOnClick,
			&isVirtual,
			&notNullable,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		fields = append(fields, fiber.Map{
			"fieldname":                    fieldname,
			"label":                        label,
			"fieldtype":                    fieldtype,
			"options":                      options,
			"required":                     required,
			"reqd":                         reqd,
			"unique_field":                 uniqueField,
			"unique":                       uniqueField,
			"read_only":                    readOnly,
			"hidden":                       hidden,
			"in_list_view":                 inListView,
			"in_standard_filter":           inStandardFilter,
			"in_filter":                    inFilter,
			"in_global_search":             inGlobalSearch,
			"in_preview":                   inPreview,
			"in_import_template":           inImportTemplate,
			"search_index":                 searchIndex,
			"sticky":                       sticky,
			"idx":                          idx,
			"default":                      defaultValue,
			"description":                  description,
			"depends_on":                   dependsOn,
			"validation_rule":              validationRule,
			"columns":                      columns,
			"length":                       length,
			"precision":                    precision,
			"non_negative":                 nonNegative,
			"mandatory_depends_on":         mandatoryDependsOn,
			"read_only_depends_on":         readOnlyDependsOn,
			"collapsible":                  collapsible,
			"collapsible_depends_on":       collapsibleDependsOn,
			"hide_border":                  hideBorder,
			"fetch_from":                   fetchFrom,
			"fetch_if_empty":               fetchIfEmpty,
			"bold":                         bold,
			"translatable":                 translatable,
			"allow_in_quick_entry":         allowInQuickEntry,
			"show_on_timeline":             showOnTimeline,
			"print_hide":                   printHide,
			"print_hide_if_no_value":       printHideIfNoValue,
			"report_hide":                  reportHide,
			"print_width":                  printWidth,
			"width":                        width,
			"max_height":                   maxHeight,
			"permlevel":                    permlevel,
			"ignore_user_permissions":      ignoreUserPermissions,
			"allow_on_submit":              allowOnSubmit,
			"allow_bulk_edit":              allowBulkEdit,
			"no_copy":                      noCopy,
			"set_only_once":                setOnlyOnce,
			"remember_last_selected_value": rememberLastSelectedValue,
			"ignore_xss_filter":            ignoreXSSFilter,
			"alignment":                    alignment,
			"placeholder":                  placeholder,
			"documentation_url":            documentationURL,
			"oldfieldname":                 oldFieldname,
			"oldfieldtype":                 oldFieldtype,
			"hide_days":                    hideDays,
			"hide_seconds":                 hideSeconds,
			"sort_options":                 sortOptions,
			"link_filters":                 linkFilters,
			"make_attachment_public":       makeAttachmentPublic,
			"mask":                         mask,
			"button_color":                 buttonColor,
			"show_description_on_click":    showDescriptionOnClick,
			"is_virtual":                   isVirtual,
			"not_nullable":                 notNullable,
		})
	}

	return c.JSON(fiber.Map{
		"doctype": name,
		"data":    fields,
	})
}

func (h *Handler) GetDocTypeActions(c *fiber.Ctx) error {
	name := decodeParam(c.Params("name"))
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := database.Query(ctx, `
		SELECT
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
		FROM core_doctype_action
		WHERE doctype = $1
		ORDER BY idx, id
	`, name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	defer rows.Close()

	var actions []fiber.Map

	for rows.Next() {
		var (
			actionName  string
			label       string
			actionType  string
			handler     *string
			route       *string
			method      *string
			permission  *string
			visibleWhen *string
			enabled     bool
			idx         int
		)

		err := rows.Scan(
			&actionName,
			&label,
			&actionType,
			&handler,
			&route,
			&method,
			&permission,
			&visibleWhen,
			&enabled,
			&idx,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		actions = append(actions, fiber.Map{
			"action_name":  actionName,
			"label":        label,
			"action_type":  actionType,
			"handler":      handler,
			"route":        route,
			"method":       method,
			"permission":   permission,
			"visible_when": visibleWhen,
			"enabled":      enabled,
			"idx":          idx,
		})
	}

	return c.JSON(fiber.Map{
		"doctype": name,
		"data":    actions,
	})
}

func (h *Handler) GetDocTypeLinks(c *fiber.Ctx) error {
	name := decodeParam(c.Params("name"))
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := database.Query(ctx, `
		SELECT
			link_doctype,
			link_fieldname,
			parent_doctype,
			table_fieldname,
			group_name,
			hidden,
			is_child_table,
			custom,
			idx
		FROM core_doctype_link
		WHERE doctype = $1
		ORDER BY idx, id
	`, name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	defer rows.Close()

	var links []fiber.Map

	for rows.Next() {
		var (
			linkDocType    string
			linkFieldname  string
			parentDocType  *string
			tableFieldname *string
			groupName      *string
			hidden         bool
			isChildTable   bool
			custom         bool
			idx            int
		)

		err := rows.Scan(
			&linkDocType,
			&linkFieldname,
			&parentDocType,
			&tableFieldname,
			&groupName,
			&hidden,
			&isChildTable,
			&custom,
			&idx,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		links = append(links, fiber.Map{
			"link_doctype":    linkDocType,
			"link_fieldname":  linkFieldname,
			"parent_doctype":  parentDocType,
			"table_fieldname": tableFieldname,
			"group":           groupName,
			"hidden":          hidden,
			"is_child_table":  isChildTable,
			"custom":          custom,
			"idx":             idx,
		})
	}

	return c.JSON(fiber.Map{
		"doctype": name,
		"data":    links,
	})
}

func (h *Handler) GetDocTypePermissions(c *fiber.Ctx) error {
	name := decodeParam(c.Params("name"))
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := database.Query(ctx, `
		SELECT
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
		FROM core_docperm
		WHERE doctype = $1
		ORDER BY idx, id
	`, name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	defer rows.Close()

	var permissions []fiber.Map

	for rows.Next() {
		var (
			role       string
			permlevel  int
			ifOwner    bool
			read       bool
			write      bool
			create     bool
			delete     bool
			submit     bool
			cancel     bool
			amend      bool
			report     bool
			export     bool
			importPerm bool
			share      bool
			print      bool
			email      bool
			selectPerm bool
			mask       bool
			idx        int
		)

		err := rows.Scan(
			&role,
			&permlevel,
			&ifOwner,
			&read,
			&write,
			&create,
			&delete,
			&submit,
			&cancel,
			&amend,
			&report,
			&export,
			&importPerm,
			&share,
			&print,
			&email,
			&selectPerm,
			&mask,
			&idx,
		)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		permissions = append(permissions, fiber.Map{
			"role":      role,
			"permlevel": permlevel,
			"if_owner":  ifOwner,
			"read":      read,
			"write":     write,
			"create":    create,
			"delete":    delete,
			"submit":    submit,
			"cancel":    cancel,
			"amend":     amend,
			"report":    report,
			"export":    export,
			"import":    importPerm,
			"share":     share,
			"print":     print,
			"email":     email,
			"select":    selectPerm,
			"mask":      mask,
			"idx":       idx,
		})
	}

	return c.JSON(fiber.Map{
		"doctype": name,
		"data":    permissions,
	})
}

func (h *Handler) GetDocTypeStates(c *fiber.Ctx) error {
	name := decodeParam(c.Params("name"))
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := database.Query(ctx, `
		SELECT
			title,
			color,
			custom,
			idx
		FROM core_doctype_state
		WHERE doctype = $1
		ORDER BY idx, id
	`, name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	defer rows.Close()

	var states []fiber.Map

	for rows.Next() {
		var (
			title  string
			color  string
			custom bool
			idx    int
		)

		err := rows.Scan(&title, &color, &custom, &idx)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		states = append(states, fiber.Map{
			"title":  title,
			"color":  color,
			"custom": custom,
			"idx":    idx,
		})
	}

	return c.JSON(fiber.Map{
		"doctype": name,
		"data":    states,
	})
}
