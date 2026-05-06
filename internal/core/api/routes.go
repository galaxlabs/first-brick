package api

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler) {
	router.Get("/doctypes", handler.ListDocTypes)
	router.Post("/doctypes", handler.SaveDocType)

	router.Get("/modules", handler.ListModules)
	router.Post("/modules", handler.SaveModule)
	router.Get("/modules/:slug", handler.GetModule)
	router.Post("/modules/:slug/sync", handler.SyncModule)

	router.Get("/doctypes/:name", handler.GetDocType)
	router.Get("/doctypes/:name/fields", handler.GetDocTypeFields)
	router.Get("/doctypes/:name/actions", handler.GetDocTypeActions)
	router.Get("/doctypes/:name/links", handler.GetDocTypeLinks)
	router.Get("/doctypes/:name/permissions", handler.GetDocTypePermissions)
	router.Get("/doctypes/:name/states", handler.GetDocTypeStates)
	router.Get("/doctypes/:name/migration-plan", handler.GetMigrationPlan)
	router.Post("/doctypes/:name/apply-migration", handler.ApplyMigration)
}
