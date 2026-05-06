package migrationplanner

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

var columnPattern = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
var slugCleanPattern = regexp.MustCompile(`[^a-z0-9]+`)

var fieldTypeSQL = map[string]string{
	"Data":       "TEXT",
	"Text":       "TEXT",
	"Small Text": "TEXT",
	"Long Text":  "TEXT",
	"Code":       "TEXT",
	"JSON":       "JSONB",
	"Int":        "INTEGER",
	"Float":      "DOUBLE PRECISION",
	"Currency":   "NUMERIC(18, 6)",
	"Check":      "BOOLEAN NOT NULL DEFAULT FALSE",
	"Date":       "DATE",
	"Datetime":   "TIMESTAMPTZ",
	"Time":       "TIME",
	"Select":     "TEXT",
	"Link":       "TEXT",
	"Attach":     "TEXT",
}

var reservedColumns = map[string]bool{
	"id":          true,
	"name":        true,
	"owner":       true,
	"creation":    true,
	"modified":    true,
	"modified_by": true,
	"docstatus":   true,
	"idx":         true,
	"parent":      true,
	"parentfield": true,
	"parenttype":  true,
}

var layoutFieldTypes = map[string]bool{
	"Section Break": true,
	"Column Break":  true,
	"Tab Break":     true,
	"HTML":          true,
	"HTML Editor":   true,
	"Button":        true,
	"Heading":       true,
	"Fold":          true,
	"Image":         true,
	"Read Only":     true,
}

func PhysicalTableName(doctypeName string) string {
	slug := strings.ToLower(strings.TrimSpace(doctypeName))
	slug = slugCleanPattern.ReplaceAllString(slug, "_")
	slug = strings.Trim(slug, "_")
	if slug == "" {
		slug = "doctype"
	}
	if slug[0] >= '0' && slug[0] <= '9' {
		slug = "doctype_" + slug
	}
	return "tab_" + slug
}

func validateColumnName(name string) error {
	if !columnPattern.MatchString(name) {
		return fmt.Errorf("invalid column name %q: use lowercase letters, numbers, and underscores", name)
	}
	return nil
}

func quoteIdent(name string) string {
	return pgx.Identifier{name}.Sanitize()
}

func quoteString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func columnDefinition(field docFieldMeta, tableExists bool) (string, string) {
	sqlType := fieldTypeSQL[field.Fieldtype]
	definition := fmt.Sprintf("%s %s", quoteIdent(field.Fieldname), sqlType)

	defaultValue := strings.TrimSpace(field.DefaultValue)
	if defaultValue != "" && field.Fieldtype != "Check" {
		definition += " DEFAULT " + sqlDefault(defaultValue, sqlType)
	}

	required := field.Required || field.Reqd
	if required && !tableExists && !strings.Contains(sqlType, "NOT NULL") {
		definition += " NOT NULL"
	}

	return definition, sqlType
}

func sqlDefault(value string, sqlType string) string {
	text := strings.TrimSpace(value)
	switch strings.ToUpper(sqlType) {
	case "BOOLEAN":
		switch strings.ToLower(text) {
		case "1", "true", "yes":
			return "TRUE"
		case "0", "false", "no", "":
			return "FALSE"
		}
	case "INTEGER", "DOUBLE PRECISION", "NUMERIC(18, 6)":
		if regexp.MustCompile(`^-?\d+(\.\d+)?$`).MatchString(text) {
			return text
		}
	case "JSONB":
		return quoteString(text) + "::jsonb"
	}
	return quoteString(text)
}

func compatibleType(existing string, expected string) bool {
	existing = strings.ToLower(strings.TrimSpace(existing))
	expected = strings.ToLower(strings.TrimSpace(expected))
	expected = strings.TrimSuffix(expected, " not null default false")

	aliases := map[string][]string{
		"text":                     {"text"},
		"jsonb":                    {"jsonb"},
		"integer":                  {"integer", "int"},
		"double precision":         {"double precision"},
		"numeric":                  {"numeric", "numeric(18, 6)", "numeric(18,6)"},
		"boolean":                  {"boolean"},
		"date":                     {"date"},
		"timestamp with time zone": {"timestamptz", "timestamp with time zone"},
		"time without time zone":   {"time", "time without time zone"},
	}
	for canonical, expectedValues := range aliases {
		if existing != canonical {
			continue
		}
		for _, value := range expectedValues {
			if expected == value {
				return true
			}
		}
	}
	return existing == expected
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
