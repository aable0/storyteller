package routes

import (
	"strings"

	"storyteller/config"
	"storyteller/internal/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// NewApp builds the complete app: error handling, middleware and routes.
// main.go and the handler tests both use it, so the tests run against
// exactly what the server runs.
func NewApp(cfg config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		// Every error becomes JSON with a code (see handlers.ErrorHandler).
		ErrorHandler: handlers.ErrorHandler,
	})

	// Turn a panic in a handler into a 500 response (through
	// ErrorHandler) instead of crashing the whole server. The stack trace
	// goes to the log.
	app.Use(recover.New(recover.Config{EnableStackTrace: true}))

	// The client runs on another origin (port) in development and sends
	// the auth cookie, so CORS must allow credentials for exact origins.
	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(cfg.CORSOrigins, ","),
		AllowHeaders:     "Origin, Content-Type, Accept",
		AllowCredentials: true,
	}))

	Setup(app, cfg)
	return app
}

// Setup maps URLs to handlers and decides which ones need a login.
func Setup(app *fiber.App, cfg config.Config) {
	h := handlers.New(cfg)

	api := app.Group("/api")

	// Public: these work without being logged in.
	api.Post("/register", h.Register)
	api.Post("/login", h.Login)
	api.Post("/logout", h.Logout)

	// Protected: RequireAuth runs first and answers 401 if there's no
	// valid login.
	api.Get("/me", h.RequireAuth, h.Me)

	// Every story route needs a login: the group runs RequireAuth before
	// each of them.
	stories := api.Group("/stories", h.RequireAuth)
	stories.Post("/", h.CreateStory)
	stories.Get("/", h.ListStories)
	stories.Get("/:id", h.GetStory)
	stories.Post("/:id/contributions", h.AddContribution)
	stories.Post("/:id/end", h.EndStory)
	stories.Post("/:id/skip", h.SkipTurn)
	stories.Post("/:id/members/:userId/remove", h.RemoveMember)
	stories.Post("/:id/share", h.ShareStory)
	stories.Get("/:id/pdf", h.StoryPDF)
	stories.Post("/:id/contributions/:turn/edit", h.EditContribution)
	stories.Post("/:id/edit-requests/:requestId/approve", h.ApproveEditRequest)
	stories.Post("/:id/edit-requests/:requestId/reject", h.RejectEditRequest)

	// Opening an invite link joins the story. It's a POST (sent by the
	// join page) so that merely fetching the URL changes nothing.
	api.Post("/invites/:token/join", h.RequireAuth, h.JoinStory)

	// Public: a finished story's read-only share link works without a
	// login, so it's outside RequireAuth on purpose.
	api.Get("/shared/:token", h.GetSharedStory)
	api.Get("/shared/:token/pdf", h.SharedStoryPDF)
}
