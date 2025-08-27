package routes

import (
	"test2/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	auth := app.Group("/auth")

	auth.Post("/login", handlers.Login)

	auth.Post("/register", handlers.Register)
}
