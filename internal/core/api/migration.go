package api

import (
	"context"
	"time"

	"first-brick/internal/core/migrationplanner"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) GetMigrationPlan(c *fiber.Ctx) error {
	name := decodeParam(c.Params("name"))
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	planner := migrationplanner.New(database)
	plan, err := planner.Build(ctx, name)
	if err != nil {
		status := 500
		if err.Error() == "DocType not found" {
			status = 404
		}
		return c.Status(status).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data": plan,
	})
}

func (h *Handler) ApplyMigration(c *fiber.Ctx) error {
	name := decodeParam(c.Params("name"))
	database, err := h.DBFromContext(c)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	planner := migrationplanner.New(database)
	plan, applied, err := planner.Apply(ctx, name)
	if err != nil {
		status := 500
		if err.Error() == "DocType not found" {
			status = 404
		}
		return c.Status(status).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message":            "Migration applied",
		"doctype":            plan.DocType,
		"table_name":         plan.TableName,
		"applied_operations": applied,
	})
}
