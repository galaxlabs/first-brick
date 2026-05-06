package api

import (
	"path/filepath"

	coredoctype "first-brick/internal/core/doctype"
	coremodule "first-brick/internal/core/module"

	"github.com/gofiber/fiber/v2"
)

const modulesRoot = "modules"

type moduleRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Version     string `json:"version"`
	IsCore      *bool  `json:"is_core"`
	Enabled     *bool  `json:"enabled"`
}

func (h *Handler) ListModules(c *fiber.Ctx) error {
	modules, err := coremodule.FindModules(modulesRoot)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	data := make([]coremodule.ModuleInfo, 0, len(modules))
	for _, loaded := range modules {
		data = append(data, coremodule.LoadedToInfo(loaded))
	}

	return c.JSON(fiber.Map{"data": data})
}

func (h *Handler) GetModule(c *fiber.Ctx) error {
	slug := c.Params("slug")
	modulePath, err := coremodule.BuildModulePath(modulesRoot, slug)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	module, err := coremodule.LoadModule(modulePath)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"data": moduleResponse(coremodule.LoadedModule{
		Slug:   slug,
		Path:   modulePath,
		Module: module,
	})})
}

func (h *Handler) SaveModule(c *fiber.Ctx) error {
	var req moduleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Label is the primary user-facing field. If name is not provided,
	// derive it from label.
	if req.Name == "" && req.Label != "" {
		req.Name = req.Label
	}
	if req.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "module label (or name) is required"})
	}
	if req.Label == "" {
		req.Label = req.Name
	}
	if req.Version == "" {
		req.Version = "0.0.1"
	}

	slug := req.Slug
	if slug == "" {
		slug = coremodule.SlugifyModuleName(req.Name)
	}
	if err := coremodule.ValidateModuleSlug(slug); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	module := coremodule.ModuleJSON{
		Name:        req.Name,
		Label:       req.Label,
		Description: req.Description,
		Version:     req.Version,
		IsCore:      coredoctype.NewFlexBool(false),
		Enabled:     coredoctype.NewFlexBool(true),
	}
	if req.IsCore != nil {
		module.IsCore = coredoctype.NewFlexBool(*req.IsCore)
	}
	if req.Enabled != nil {
		module.Enabled = coredoctype.NewFlexBool(*req.Enabled)
	}

	moduleJSONPath, err := coremodule.WriteModuleJSON(modulesRoot, slug, module)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	syncer := coredoctype.NewSyncer(database)
	if err := syncer.SyncModule(module.ToDocTypeModule()); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	modulePath := filepath.Dir(moduleJSONPath)
	return c.Status(201).JSON(fiber.Map{
		"message":          "Module saved",
		"module_json_path": moduleJSONPath,
		"data": moduleResponse(coremodule.LoadedModule{
			Slug:   slug,
			Path:   modulePath,
			Module: module,
		}),
	})
}

func (h *Handler) SyncModule(c *fiber.Ctx) error {
	slug := c.Params("slug")
	if err := coremodule.ValidateModuleSlug(slug); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	results, err := coremodule.SyncModuleWithPoolSummary(database, modulesRoot, slug)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	modulePath, err := coremodule.BuildModulePath(modulesRoot, slug)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	module, err := coremodule.LoadModule(modulePath)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	success := 0
	failed := 0
	for _, result := range results {
		if result.Success {
			success++
		} else {
			failed++
		}
	}

	return c.JSON(fiber.Map{
		"message": "Module synced",
		"module":  slug,
		"success": success,
		"failed":  failed,
		"results": results,
		"data": moduleResponse(coremodule.LoadedModule{
			Slug:   slug,
			Path:   modulePath,
			Module: module,
		}),
	})
}

func moduleResponse(loaded coremodule.LoadedModule) fiber.Map {
	info := coremodule.LoadedToInfo(loaded)
	return fiber.Map{
		"slug":             info.Slug,
		"name":             info.Name,
		"label":            info.Label,
		"description":      info.Description,
		"version":          info.Version,
		"is_core":          info.IsCore,
		"enabled":          info.Enabled,
		"path":             info.Path,
		"module_json_path": filepath.ToSlash(filepath.Join(loaded.Path, "module.json")),
		"doctype_count":    info.DocTypeCount,
	}
}
