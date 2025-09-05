package main

import (
	"github.com/gofiber/fiber/v2"
	"game-server/routes"
)

func main() {
	app := fiber.New()

	routes.SetupRoutes(app)
	//start server on port 5000
	app.Listen(":5000")
}
