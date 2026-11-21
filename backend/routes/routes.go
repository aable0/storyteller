package routes

import (
	"storyteller/config"
	"storyteller/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App, cfg config.Config) {
	h := handlers.New(cfg)

	test := app.Group("/test")
	test.Get("/", handlers.Test)

	api := app.Group("/api")

	register := api.Group("/register")
	register.Post("/", h.Register)

	login := api.Group("/login")
	login.Post("/", h.Login)
}
