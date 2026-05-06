package doctype

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var repeatedUnderscores = regexp.MustCompile(`_+`)

func SlugifyModuleName(name string) string {
	return slugifyName(name)
}

func SlugifyDocTypeName(name string) string {
	return slugifyName(name)
}

func slugifyName(name string) string {
	value := strings.ToLower(strings.TrimSpace(name))
	value = strings.ReplaceAll(value, "-", "_")
	value = strings.Join(strings.Fields(value), "_")

	var builder strings.Builder
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		case char == '_':
			builder.WriteRune(char)
		}
	}

	slug := repeatedUnderscores.ReplaceAllString(builder.String(), "_")
	slug = strings.Trim(slug, "_")
	if slug == "" {
		return ""
	}

	if slug[0] >= '0' && slug[0] <= '9' {
		slug = "dt_" + slug
	}

	return slug
}

func BuildDocTypeJSONPath(moduleName string, doctypeName string) (string, error) {
	moduleSlug := SlugifyModuleName(moduleName)
	if moduleSlug == "" {
		return "", fmt.Errorf("module name cannot be empty after slugification")
	}

	doctypeSlug := SlugifyDocTypeName(doctypeName)
	if doctypeSlug == "" {
		return "", fmt.Errorf("doctype name cannot be empty after slugification")
	}

	path := filepath.Join("modules", moduleSlug, "doctype", doctypeSlug, doctypeSlug+".json")
	return filepath.ToSlash(path), nil
}

func WriteDocTypeJSONToDisk(doc DocTypeJSON) (string, error) {
	jsonPath, err := BuildDocTypeJSONPath(doc.Module, doc.Name)
	if err != nil {
		return "", err
	}

	targetPath, err := safeModulesPath(jsonPath)
	if err != nil {
		return "", err
	}

	raw, err := MarshalDocTypeJSON(doc)
	if err != nil {
		return "", err
	}

	targetDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", err
	}

	tmp, err := os.CreateTemp(targetDir, ".doctype-*.json.tmp")
	if err != nil {
		return "", err
	}

	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			if err := os.Remove(tmpPath); err != nil {
				fmt.Printf("failed to clean up temporary file: %s\n", err)
			}
		}
	}()

	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return "", err
	}

	if err := tmp.Close(); err != nil {
		return "", err
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		return "", err
	}

	cleanup = false
	return filepath.ToSlash(jsonPath), nil
}

func MarshalDocTypeJSON(doc DocTypeJSON) ([]byte, error) {
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}

	raw = append(raw, '\n')
	return raw, nil
}

func HashDocTypeJSON(doc DocTypeJSON) (string, error) {
	raw, err := MarshalDocTypeJSON(doc)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func safeModulesPath(relativePath string) (string, error) {
	clean := filepath.Clean(relativePath)
	parts := strings.Split(clean, string(filepath.Separator))
	if len(parts) < 1 || !strings.EqualFold(parts[0], "modules") {
		return "", fmt.Errorf("doctype JSON path must be inside modules directory")
	}

	absModules, err := filepath.Abs("modules")
	if err != nil {
		return "", err
	}

	absTarget, err := filepath.Abs(clean)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(absModules, absTarget)
	if err != nil {
		return "", err
	}

	if rel == "." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." || filepath.IsAbs(rel) {
		return "", fmt.Errorf("doctype JSON path escapes modules directory")
	}

	if strings.EqualFold(filepath.Base(absTarget), "module.json") {
		return "", fmt.Errorf("doctype save cannot write module.json")
	}

	return absTarget, nil
}
