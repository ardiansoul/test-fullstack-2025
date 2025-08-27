package main

import (
	"test2/internal/interactors"
	"test2/internal/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	interactors.Init()

	routes.SetupRoutes(app)

	app.Listen(":3000")
}
