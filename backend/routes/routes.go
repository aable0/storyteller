package routes

import (
	"storyteller/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App) {
  test := app.Group("/test")
  test.Get("/", handlers.Test)

  api := app.Group("/api")

  register := api.Group("/register")
  register.Post("/", handlers.Register)

  login := api.Group("/login")
  login.Post("/", handlers.Login)
}
