package routes

import (
	"storyteller/config"
	"storyteller/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func Setup(app *fiber.App, cfg config.Config) {
	h := handlers.New(cfg)

	app.Get("/test", handlers.Test)

	api := app.Group("/api")

	// Public: these work without being logged in.
	api.Post("/register", h.Register)
	api.Post("/login", h.Login)
	api.Post("/logout", h.Logout)

	// Protected: RequireAuth runs first and answers 401 if there's no
	// valid login. Phase 3 can protect a whole group the same way:
	// stories := api.Group("/stories", h.RequireAuth)
	api.Get("/me", h.RequireAuth, h.Me)
}
