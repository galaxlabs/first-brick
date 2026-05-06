package module

import coredoctype "first-brick/internal/core/doctype"

type FlexBool = coredoctype.FlexBool

type ModuleJSON struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Version     string   `json:"version"`
	IsCore      FlexBool `json:"is_core"`
	Enabled     FlexBool `json:"enabled"`
}

type LoadedModule struct {
	Slug   string     `json:"slug"`
	Path   string     `json:"path"`
	Module ModuleJSON `json:"module"`
}

type ModuleInfo struct {
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	Label          string `json:"label"`
	Description    string `json:"description"`
	Version        string `json:"version"`
	IsCore         bool   `json:"is_core"`
	Enabled        bool   `json:"enabled"`
	Path           string `json:"path"`
	ModuleJSONPath string `json:"module_json_path"`
	DocTypeCount   int    `json:"doctype_count"`
}

type SyncResult struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type InstalledModule struct {
	ModuleName    string `json:"module_name"`
	ModuleVersion string `json:"module_version"`
	Installed     bool   `json:"installed"`
}

func (m ModuleJSON) ToDocTypeModule() coredoctype.ModuleJSON {
	return coredoctype.ModuleJSON{
		Name:        m.Name,
		Label:       m.Label,
		Description: m.Description,
		Version:     m.Version,
		IsCore:      m.IsCore,
		Enabled:     m.Enabled,
	}
}
