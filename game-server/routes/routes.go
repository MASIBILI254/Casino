package routes

import (
	"game-server/handlers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")
	api.Post("/play", handlers.PlayGame)
	api.Get("stats/:id", handlers.GetStats)
}
