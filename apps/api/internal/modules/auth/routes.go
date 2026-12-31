package auth

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(
    router fiber.Router,
    handler *Handler,
) {
    group := router.Group("/auth")

    group.Post("/login", handler.Login)
}