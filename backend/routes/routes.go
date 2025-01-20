package routes

import (
	"storyteller/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
  test := app.Group("/test")
  test.Get("/", handlers.Test)

}
