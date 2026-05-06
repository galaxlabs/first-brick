package schema

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

var identifierPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
var columnPattern = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

var protectedTables = map[string]bool{
	"core_module_def":            true,
	"core_doctype":               true,
	"core_docfield":              true,
	"core_doctype_action":        true,
	"core_doctype_link":          true,
	"core_docperm":               true,
	"core_doctype_state":         true,
	"core_migration_log":         true,
	"core_doctype_migration_log": true,
	"core_site_installation":     true,
	"core_installed_module":      true,
	"users":                      true,
}

var fieldTypeSQL = map[string]string{
	"Data":            "TEXT",
	"Small Text":      "TEXT",
	"Long Text":       "TEXT",
	"Text":            "TEXT",
	"Text Editor":     "TEXT",
	"Markdown Editor": "TEXT",
	"Code":            "TEXT",
	"JSON":            "JSONB",
	"Int":             "BIGINT",
	"Float":           "DOUBLE PRECISION",
	"Currency":        "NUMERIC(18,6)",
	"Percent":         "NUMERIC(18,6)",
	"Check":           "BOOLEAN",
	"Date":            "DATE",
	"Datetime":        "TIMESTAMPTZ",
	"Time":            "TIME",
	"Link":            "TEXT",
	"Dynamic Link":    "TEXT",
	"Select":          "TEXT",
	"Phone":           "TEXT",
	"Password":        "TEXT",
	"Attach":          "TEXT",
	"Attach Image":    "TEXT",
	"Color":           "TEXT",
	"Rating":          "INT",
	"Duration":        "BIGINT",
}

var layoutFieldTypes = map[string]bool{
	"Section Break": true,
	"Column Break":  true,
	"Tab Break":     true,
	"HTML":          true,
	"Button":        true,
	"Heading":       true,
	"Fold":          true,
	"Image":         true,
	"Read Only":     true,
}

func ValidateTableName(tableName string) error {
	if !identifierPattern.MatchString(tableName) {
		return fmt.Errorf("invalid table_name: use lowercase letters, numbers, and underscores, and do not start with a number")
	}

	if protectedTables[tableName] {
		return fmt.Errorf("Schema planner cannot modify protected system table")
	}

	return nil
}

func ValidateColumnName(columnName string) error {
	if !columnPattern.MatchString(columnName) {
		return fmt.Errorf("invalid column name %q: use lowercase letters, numbers, and underscores", columnName)
	}

	return nil
}

func quoteIdent(name string) string {
	return pgx.Identifier{name}.Sanitize()
}

func quoteString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func columnDefinition(field DocField, tableExists bool) (string, bool) {
	sqlType := fieldTypeSQL[field.Fieldtype]
	required := field.Required || field.Reqd
	hasDefault := strings.TrimSpace(field.DefaultValue) != ""

	definition := fmt.Sprintf("%s %s", quoteIdent(field.Fieldname), sqlType)
	if hasDefault {
		definition += " DEFAULT " + sqlDefault(field.DefaultValue, sqlType)
	}
	if required && (!tableExists || hasDefault) {
		definition += " NOT NULL"
	}

	return definition, required && tableExists && !hasDefault
}

func sqlDefault(value string, sqlType string) string {
	text := strings.TrimSpace(value)
	switch sqlType {
	case "BOOLEAN":
		switch strings.ToLower(text) {
		case "1", "true", "yes":
			return "TRUE"
		case "0", "false", "no", "":
			return "FALSE"
		}
	case "BIGINT", "INT", "DOUBLE PRECISION", "NUMERIC(18,6)":
		if regexp.MustCompile(`^-?\d+(\.\d+)?$`).MatchString(text) {
			return text
		}
	case "JSONB":
		return quoteString(text) + "::jsonb"
	}

	return quoteString(text)
}

func indexName(tableName string, columnName string, unique bool) string {
	prefix := "idx"
	if unique {
		prefix = "uniq"
	}
	name := fmt.Sprintf("%s_%s_%s", prefix, tableName, columnName)
	if len(name) <= 63 {
		return name
	}
	return name[:63]
}
