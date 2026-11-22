package routes

import (
	"strings"

	"storyteller/config"
	"storyteller/internal/handlers"
	"storyteller/internal/live"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// NewApp builds the complete app: error handling, middleware and routes.
// main.go and the handler tests both use it, so the tests run against
// exactly what the server runs. hub carries the live updates, and
// pusher the push notifications.
func NewApp(cfg config.Config, hub *live.Hub, pusher handlers.Pusher) *fiber.App {
	app := fiber.New(fiber.Config{
		// Every error becomes JSON with a code (see handlers.ErrorHandler).
		ErrorHandler: handlers.ErrorHandler,
		// No ReadTimeout, WriteTimeout or IdleTimeout on purpose: the live
		// update stream (GET /api/events) stays open for as long as the
		// tab does, and a timeout would cut it (see docs/decisions.md).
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

	Setup(app, cfg, hub, pusher)
	return app
}

// Setup maps URLs to handlers and decides which ones need a login.
func Setup(app *fiber.App, cfg config.Config, hub *live.Hub, pusher handlers.Pusher) {
	h := handlers.New(cfg, hub, pusher)

	api := app.Group("/api")

	// Public: these work without being logged in.
	api.Post("/register", h.Register)
	api.Post("/login", h.Login)
	api.Post("/logout", h.Logout)

	// Protected: RequireAuth runs first and answers 401 if there's no
	// valid login.
	api.Get("/me", h.RequireAuth, h.Me)

	// Live updates: a Server-Sent Events stream that stays open and says
	// which story changed, so the page can refetch it.
	api.Get("/events", h.RequireAuth, h.Events)

	// Push notifications: the key a browser subscribes with, and turning
	// them on or off for that browser.
	push := api.Group("/push", h.RequireAuth)
	push.Get("/key", h.PushKey)
	push.Post("/subscribe", h.SubscribePush)
	push.Post("/unsubscribe", h.UnsubscribePush)
	push.Post("/test", h.TestPush)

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
	stories.Post("/:id/edit-requests/:requestId/withdraw", h.WithdrawEditRequest)

	// Opening an invite link joins the story. It's a POST (sent by the
	// join page) so that merely fetching the URL changes nothing.
	api.Post("/invites/:token/join", h.RequireAuth, h.JoinStory)

	// Public: a finished story's read-only share link works without a
	// login, so it's outside RequireAuth on purpose.
	api.Get("/shared/:token", h.GetSharedStory)
	api.Get("/shared/:token/pdf", h.SharedStoryPDF)
}
