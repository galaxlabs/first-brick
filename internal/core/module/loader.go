package module

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	coredoctype "first-brick/internal/core/doctype"
)

var moduleSlugPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func SlugifyModuleName(name string) string {
	return strings.Trim(strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(name, "_")), "_")
}

func ValidateModuleSlug(slug string) error {
	if !moduleSlugPattern.MatchString(slug) {
		return fmt.Errorf("module slug must use lowercase letters, numbers, and underscores, and cannot start with a number")
	}
	return nil
}

func BuildModulePath(modulesRoot string, moduleSlug string) (string, error) {
	if err := ValidateModuleSlug(moduleSlug); err != nil {
		return "", err
	}

	root, err := filepath.Abs(modulesRoot)
	if err != nil {
		return "", err
	}

	modulePath := filepath.Join(root, moduleSlug)
	cleanModulePath, err := filepath.Abs(modulePath)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(root, cleanModulePath)
	if err != nil {
		return "", err
	}
	if rel == "." || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("module path escapes modules root")
	}

	return cleanModulePath, nil
}

func LoadModule(modulePath string) (ModuleJSON, error) {
	var module ModuleJSON

	raw, err := os.ReadFile(filepath.Join(modulePath, "module.json"))
	if err != nil {
		return module, err
	}

	if err := json.Unmarshal(raw, &module); err != nil {
		return module, err
	}

	if module.Name == "" {
		return module, fmt.Errorf("module name is required in %s", filepath.Join(modulePath, "module.json"))
	}
	if module.Label == "" {
		module.Label = module.Name
	}
	if module.Version == "" {
		module.Version = "0.0.1"
	}
	if !module.Enabled.IsSet() {
		module.Enabled = coredoctype.NewFlexBool(true)
	}
	if !module.IsCore.IsSet() {
		module.IsCore = coredoctype.NewFlexBool(false)
	}

	return module, nil
}

func WriteModuleJSON(modulesRoot string, moduleSlug string, module ModuleJSON) (string, error) {
	modulePath, err := BuildModulePath(modulesRoot, moduleSlug)
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(modulePath); err == nil {
		return "", fmt.Errorf("module %s already exists", moduleSlug)
	} else if !os.IsNotExist(err) {
		return "", err
	}

	if _, err := os.Stat(filepath.Join(modulePath, "module.json")); err == nil {
		return "", fmt.Errorf("module %s already exists", moduleSlug)
	}

	if module.Name == "" {
		return "", fmt.Errorf("module name is required")
	}
	if module.Label == "" {
		module.Label = module.Name
	}
	if module.Version == "" {
		module.Version = "0.0.1"
	}
	if !module.Enabled.IsSet() {
		module.Enabled = coredoctype.NewFlexBool(true)
	}
	if !module.IsCore.IsSet() {
		module.IsCore = coredoctype.NewFlexBool(false)
	}

	if err := os.MkdirAll(modulePath, 0755); err != nil {
		return "", err
	}

	raw, err := json.MarshalIndent(module, "", "  ")
	if err != nil {
		return "", err
	}
	raw = append(raw, '\n')

	moduleJSONPath := filepath.Join(modulePath, "module.json")
	if err := os.WriteFile(moduleJSONPath, raw, 0644); err != nil {
		return "", err
	}

	return moduleJSONPath, nil
}

func CountModuleDocTypes(modulePath string) (int, error) {
	files, err := moduleDocTypeFiles(modulePath)
	if err != nil {
		return 0, err
	}
	return len(files), nil
}

func FindModules(modulesRoot string) ([]LoadedModule, error) {
	entries, err := os.ReadDir(modulesRoot)
	if err != nil {
		// If the modules directory doesn't exist yet, return an empty list
		// rather than an error — the UI should still load cleanly.
		if os.IsNotExist(err) {
			return []LoadedModule{}, nil
		}
		return nil, err
	}

	var modules []LoadedModule
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		modulePath := filepath.Join(modulesRoot, entry.Name())
		if _, err := os.Stat(filepath.Join(modulePath, "module.json")); err != nil {
			continue
		}

		module, err := LoadModule(modulePath)
		if err != nil {
			return nil, err
		}

		modules = append(modules, LoadedModule{
			Slug:   entry.Name(),
			Path:   modulePath,
			Module: module,
		})
	}

	return modules, nil
}

func LoadModuleBySlug(root string, slug string) (ModuleJSON, error) {
	modulePath, err := BuildModulePath(root, slug)
	if err != nil {
		return ModuleJSON{}, err
	}
	return LoadModule(modulePath)
}

func WriteModule(root string, module ModuleJSON) (ModuleInfo, error) {
	if module.Name == "" && module.Label != "" {
		module.Name = module.Label
	}
	if module.Label == "" {
		module.Label = module.Name
	}
	slug := SlugifyModuleName(module.Name)
	if err := ValidateModuleSlug(slug); err != nil {
		return ModuleInfo{}, err
	}
	moduleJSONPath, err := WriteModuleJSON(root, slug, module)
	if err != nil {
		return ModuleInfo{}, err
	}
	return ModuleInfoFromPath(slug, moduleJSONPath, module), nil
}

func ModuleInfoFromPath(slug string, moduleJSONPath string, module ModuleJSON) ModuleInfo {
	modulePath := filepath.Dir(moduleJSONPath)
	count, _ := CountModuleDocTypes(modulePath)
	return ModuleInfo{
		Slug:           slug,
		Name:           module.Name,
		Label:          module.Label,
		Description:    module.Description,
		Version:        module.Version,
		IsCore:         module.IsCore.Bool(),
		Enabled:        module.Enabled.Bool(),
		Path:           filepath.ToSlash(moduleJSONPath),
		ModuleJSONPath: filepath.ToSlash(moduleJSONPath),
		DocTypeCount:   count,
	}
}

func LoadedToInfo(loaded LoadedModule) ModuleInfo {
	return ModuleInfoFromPath(loaded.Slug, filepath.Join(loaded.Path, "module.json"), loaded.Module)
}
