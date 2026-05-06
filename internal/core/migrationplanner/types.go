package migrationplanner

type MigrationPlan struct {
	DocType    string               `json:"doctype"`
	TableName  string               `json:"table_name"`
	Exists     bool                 `json:"exists"`
	Safe       bool                 `json:"safe"`
	Operations []MigrationOperation `json:"operations"`
	Warnings   []string             `json:"warnings"`
}

type MigrationOperation struct {
	Type       string `json:"type"`
	Fieldname  string `json:"fieldname,omitempty"`
	Fieldtype  string `json:"fieldtype,omitempty"`
	ColumnName string `json:"column_name,omitempty"`
	SQL        string `json:"sql"`
	Safe       bool   `json:"safe"`
	Message    string `json:"message"`
}

type docTypeMeta struct {
	Name         string
	Module       string
	JSONHash     string
	IsChildTable bool
}

type docFieldMeta struct {
	Fieldname    string
	Fieldtype    string
	Required     bool
	Reqd         bool
	UniqueField  bool
	SearchIndex  bool
	DefaultValue string
}
