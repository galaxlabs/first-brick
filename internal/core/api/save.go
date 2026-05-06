package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	coredoctype "first-brick/internal/core/doctype"
	coremodule "first-brick/internal/core/module"

	"github.com/gofiber/fiber/v2"
)

func GenerateTableName(doctypeName string) string {
	return "tab" + strings.TrimSpace(doctypeName)
}

// recalcIdx sets sequential 1-based idx values on every DocType
// sub-collection before writing to disk or syncing to the database.
func recalcIdx(doc *coredoctype.DocTypeJSON) {
	for i := range doc.Fields {
		doc.Fields[i].Idx = i + 1
	}
	for i := range doc.Actions {
		doc.Actions[i].Idx = i + 1
	}
	for i := range doc.Links {
		doc.Links[i].Idx = i + 1
	}
	for i := range doc.Permissions {
		doc.Permissions[i].Idx = i + 1
	}
	for i := range doc.States {
		doc.States[i].Idx = i + 1
	}
}

func validateDocTypeFlags(doc coredoctype.DocTypeJSON) error {
	if doc.IsChildTable.Bool() && doc.IsSingle.Bool() {
		return fmt.Errorf("a DocType cannot be both a Child Table and a Single DocType")
	}
	if doc.IsChildTable.Bool() && doc.IsSubmittable.Bool() {
		return fmt.Errorf("a Child Table DocType cannot be Submittable")
	}
	if doc.IsSingle.Bool() && doc.IsChildTable.Bool() {
		return fmt.Errorf("a Single DocType cannot be a Child Table")
	}
	return nil
}

func (h *Handler) SaveDocType(c *fiber.Ctx) error {
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	var doc coredoctype.DocTypeJSON
	if err := json.Unmarshal(c.Body(), &doc); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid JSON: " + err.Error(),
		})
	}

	// 1. Validate required fields
	if doc.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "name is required"})
	}
	if doc.Module == "" {
		return c.Status(400).JSON(fiber.Map{"error": "module is required"})
	}
	moduleSlug := coremodule.SlugifyModuleName(doc.Module)
	modulePath, err := coremodule.BuildModulePath(modulesRoot, moduleSlug)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if _, err := os.Stat(modulePath); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "module does not exist: " + doc.Module})
	}
	if _, err := os.Stat(filepath.Join(modulePath, "module.json")); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "module does not exist: " + doc.Module})
	}
	if err := validateDocTypeFlags(doc); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// 2. Normalize defaults
	if doc.Label == "" {
		doc.Label = doc.Name
	}
	if doc.NamingRule == "" {
		doc.NamingRule = "autoname"
	}
	if doc.TableName == "" {
		if doc.IsCore.Bool() {
			return c.Status(400).JSON(fiber.Map{"error": "table_name is required for core DocTypes"})
		}
		doc.TableName = GenerateTableName(doc.Name)
	}
	if strings.TrimSpace(doc.TableName) == "" {
		return c.Status(400).JSON(fiber.Map{"error": "table_name is required"})
	}

	// Child tables have no public route.
	if doc.IsChildTable.Bool() {
		doc.Route = ""
	}

	// 3. Recalculate idx on all sub-collections
	recalcIdx(&doc)

	// 4. Validate path (slugification + traversal check)
	jsonPath, err := coredoctype.BuildDocTypeJSONPath(doc.Module, doc.Name)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// 5. Write canonical JSON to disk first (source of truth)
	writtenPath, err := coredoctype.WriteDocTypeJSONToDisk(doc)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to write DocType JSON to disk: " + err.Error(),
		})
	}

	// 6. Sync metadata into PostgreSQL
	hash, err := coredoctype.HashDocTypeJSON(doc)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "failed to hash DocType JSON: " + err.Error(),
		})
	}

	syncer := coredoctype.NewSyncer(database)
	if err := syncer.SyncOne(jsonPath, hash, doc); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "JSON written to disk but database sync failed: " + err.Error(),
		})
	}

	// 7. Respond
	return c.JSON(fiber.Map{
		"message":    "DocType saved to disk and synced to database",
		"doctype":    doc.Name,
		"module":     doc.Module,
		"table_name": doc.TableName,
		"json_path":  writtenPath,
		"json_hash":  hash,
	})
}
