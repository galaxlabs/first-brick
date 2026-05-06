package doctype

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type FlexBool struct {
	value bool
	set   bool
}

func NewFlexBool(value bool) FlexBool {
	return FlexBool{value: value, set: true}
}

func (b *FlexBool) UnmarshalJSON(raw []byte) error {
	b.set = true

	if bytes.Equal(raw, []byte("true")) {
		b.value = true
		return nil
	}

	if bytes.Equal(raw, []byte("false")) || bytes.Equal(raw, []byte("null")) {
		b.value = false
		return nil
	}

	var number int
	if err := json.Unmarshal(raw, &number); err == nil {
		switch number {
		case 0:
			b.value = false
			return nil
		case 1:
			b.value = true
			return nil
		default:
			return fmt.Errorf("invalid boolean number %d", number)
		}
	}

	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return err
	}

	switch strings.ToLower(strings.TrimSpace(text)) {
	case "", "0", "false", "no":
		b.value = false
	case "1", "true", "yes":
		b.value = true
	default:
		if parsed, err := strconv.ParseBool(text); err == nil {
			b.value = parsed
			return nil
		}
		return fmt.Errorf("invalid boolean string %q", text)
	}

	return nil
}

func (b FlexBool) MarshalJSON() ([]byte, error) {
	if b.value {
		return []byte("true"), nil
	}
	return []byte("false"), nil
}

func (b FlexBool) Bool() bool {
	return b.value
}

func (b FlexBool) IsSet() bool {
	return b.set
}

type ModuleJSON struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Version     string   `json:"version"`
	IsCore      FlexBool `json:"is_core"`
	Enabled     FlexBool `json:"enabled"`
}

type DocTypeJSON struct {
	Name            string          `json:"name"`
	Module          string          `json:"module"`
	Label           string          `json:"label"`
	TableName       string          `json:"table_name"`
	IsCore          FlexBool        `json:"is_core"`
	IsSingle        FlexBool        `json:"is_single"`
	IsSubmittable   FlexBool        `json:"is_submittable"`
	IsTree          FlexBool        `json:"is_tree"`
	IsChildTable    FlexBool        `json:"is_child_table"`
	AllowImport     FlexBool        `json:"allow_import"`
	AllowExport     FlexBool        `json:"allow_export"`
	TrackChanges    FlexBool        `json:"track_changes"`
	Controller      string          `json:"controller"`
	Route           string          `json:"route"`
	NamingRule      string          `json:"naming_rule"`
	EditableGrid    FlexBool        `json:"editable_grid"`
	GridPageLength  int             `json:"grid_page_length"`
	RowFormat       string          `json:"row_format"`
	AllowBulkEdit   FlexBool        `json:"allow_bulk_edit"`
	TreeParentField string          `json:"tree_parent_field"`
	Fields          []DocFieldJSON  `json:"fields"`
	Actions         []DocActionJSON `json:"actions"`
	Links           []DocLinkJSON   `json:"links"`
	Permissions     []DocPermJSON   `json:"permissions"`
	States          []DocStateJSON  `json:"states"`
}

type DocFieldJSON struct {
	Fieldname string `json:"fieldname"`
	Label     string `json:"label"`
	Fieldtype string `json:"fieldtype"`
	Options   string `json:"options"`

	Required FlexBool `json:"required"`
	Reqd     FlexBool `json:"reqd"`

	Unique      FlexBool `json:"unique"`
	UniqueField FlexBool `json:"unique_field"`

	ReadOnly FlexBool `json:"read_only"`
	Hidden   FlexBool `json:"hidden"`

	InListView       FlexBool `json:"in_list_view"`
	InStandardFilter FlexBool `json:"in_standard_filter"`
	InFilter         FlexBool `json:"in_filter"`
	InGlobalSearch   FlexBool `json:"in_global_search"`
	InPreview        FlexBool `json:"in_preview"`
	InImportTemplate FlexBool `json:"in_import_template"`

	SearchIndex FlexBool `json:"search_index"`
	Sticky      FlexBool `json:"sticky"`

	Idx     int `json:"idx"`
	Columns int `json:"columns"`
	Length  int `json:"length"`

	Precision   string   `json:"precision"`
	NonNegative FlexBool `json:"non_negative"`

	DefaultValue string `json:"default"`
	Description  string `json:"description"`

	DependsOn            string   `json:"depends_on"`
	MandatoryDependsOn   string   `json:"mandatory_depends_on"`
	ReadOnlyDependsOn    string   `json:"read_only_depends_on"`
	Collapsible          FlexBool `json:"collapsible"`
	CollapsibleDependsOn string   `json:"collapsible_depends_on"`
	HideBorder           FlexBool `json:"hide_border"`

	FetchFrom    string   `json:"fetch_from"`
	FetchIfEmpty FlexBool `json:"fetch_if_empty"`

	Bold              FlexBool `json:"bold"`
	Translatable      FlexBool `json:"translatable"`
	AllowInQuickEntry FlexBool `json:"allow_in_quick_entry"`
	ShowOnTimeline    FlexBool `json:"show_on_timeline"`

	PrintHide          FlexBool `json:"print_hide"`
	PrintHideIfNoValue FlexBool `json:"print_hide_if_no_value"`
	ReportHide         FlexBool `json:"report_hide"`
	PrintWidth         string   `json:"print_width"`
	Width              string   `json:"width"`
	MaxHeight          string   `json:"max_height"`

	PermLevel             int      `json:"permlevel"`
	IgnoreUserPermissions FlexBool `json:"ignore_user_permissions"`
	AllowOnSubmit         FlexBool `json:"allow_on_submit"`
	AllowBulkEdit         FlexBool `json:"allow_bulk_edit"`

	NoCopy                    FlexBool `json:"no_copy"`
	SetOnlyOnce               FlexBool `json:"set_only_once"`
	RememberLastSelectedValue FlexBool `json:"remember_last_selected_value"`
	IgnoreXSSFilter           FlexBool `json:"ignore_xss_filter"`

	Alignment        string `json:"alignment"`
	Placeholder      string `json:"placeholder"`
	DocumentationURL string `json:"documentation_url"`
	OldFieldname     string `json:"oldfieldname"`
	OldFieldtype     string `json:"oldfieldtype"`

	HideDays               FlexBool `json:"hide_days"`
	HideSeconds            FlexBool `json:"hide_seconds"`
	SortOptions            FlexBool `json:"sort_options"`
	LinkFilters            string   `json:"link_filters"`
	MakeAttachmentPublic   FlexBool `json:"make_attachment_public"`
	Mask                   FlexBool `json:"mask"`
	ButtonColor            string   `json:"button_color"`
	ShowDescriptionOnClick FlexBool `json:"show_description_on_click"`

	IsVirtual   FlexBool `json:"is_virtual"`
	NotNullable FlexBool `json:"not_nullable"`

	ValidationRule string `json:"validation_rule"`
}

type DocActionJSON struct {
	ActionName  string   `json:"action_name"`
	Label       string   `json:"label"`
	ActionType  string   `json:"action_type"`
	Handler     string   `json:"handler"`
	Route       string   `json:"route"`
	Method      string   `json:"method"`
	Permission  string   `json:"permission"`
	VisibleWhen string   `json:"visible_when"`
	Enabled     FlexBool `json:"enabled"`
	Idx         int      `json:"idx"`
}

type DocLinkJSON struct {
	LinkDocType    string   `json:"link_doctype"`
	LinkFieldname  string   `json:"link_fieldname"`
	ParentDocType  string   `json:"parent_doctype"`
	TableFieldname string   `json:"table_fieldname"`
	Group          string   `json:"group"`
	Hidden         FlexBool `json:"hidden"`
	IsChildTable   FlexBool `json:"is_child_table"`
	Custom         FlexBool `json:"custom"`
	Idx            int      `json:"idx"`
}

type DocPermJSON struct {
	Role      string   `json:"role"`
	IfOwner   FlexBool `json:"if_owner"`
	PermLevel int      `json:"permlevel"`

	Read   FlexBool `json:"read"`
	Write  FlexBool `json:"write"`
	Create FlexBool `json:"create"`
	Delete FlexBool `json:"delete"`

	Submit FlexBool `json:"submit"`
	Cancel FlexBool `json:"cancel"`
	Amend  FlexBool `json:"amend"`

	Report FlexBool `json:"report"`
	Export FlexBool `json:"export"`
	Import FlexBool `json:"import"`
	Share  FlexBool `json:"share"`
	Print  FlexBool `json:"print"`
	Email  FlexBool `json:"email"`
	Select FlexBool `json:"select"`
	Mask   FlexBool `json:"mask"`

	Idx int `json:"idx"`
}

type DocStateJSON struct {
	Title  string   `json:"title"`
	Color  string   `json:"color"`
	Custom FlexBool `json:"custom"`
	Idx    int      `json:"idx"`
}
