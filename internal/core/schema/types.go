package schema

type PlanOperation struct {
	Action    string `json:"action"`
	Table     string `json:"table"`
	Column    string `json:"column,omitempty"`
	Fieldname string `json:"fieldname,omitempty"`
	Fieldtype string `json:"fieldtype,omitempty"`
	SQL       string `json:"sql,omitempty"`
	Message   string `json:"message,omitempty"`
	Dangerous bool   `json:"dangerous"`
}

type MigrationPlan struct {
	DocType    string          `json:"doctype"`
	TableName  string          `json:"table_name"`
	Exists     bool            `json:"exists"`
	Operations []PlanOperation `json:"operations"`
}

type DocField struct {
	Fieldname    string
	Fieldtype    string
	Required     bool
	Reqd         bool
	Unique       bool
	UniqueField  bool
	SearchIndex  bool
	DefaultValue string
}
