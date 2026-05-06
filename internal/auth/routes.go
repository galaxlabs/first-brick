package auth

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler) {
	router.Post("/signup", handler.Signup)
	router.Post("/login", handler.Login)
	router.Get("/me", RequireAuth, handler.Me)
}
