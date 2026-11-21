package handlers

import (
	"storyteller/config"

	"github.com/gofiber/fiber/v2"
)

// Handler holds what the HTTP handlers need from the outside world.
// Passing config in (instead of reading env vars inside each handler)
// keeps the handlers easy to test with a known configuration.
type Handler struct {
	cfg config.Config
}

// New creates the handlers for the given configuration.
func New(cfg config.Config) *Handler {
	return &Handler{cfg: cfg}
}

// Error codes returned in the "code" field of error responses. They are
// stable, so the frontend can translate them. The "message" next to
// them is English and only meant for developers and logs.
const (
	codeInvalidBody        = "invalid_body"
	codeInvalidCredentials = "invalid_credentials"
	codePasswordTooLong    = "password_too_long"
	codeInternal           = "internal_error"
)

// errorResponse sends the standard error shape:
// {"success": false, "code": "...", "message": "..."}.
func errorResponse(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"success": false,
		"code":    code,
		"message": message,
	})
}

// internalError hides the details of an unexpected failure from the
// client. The caller logs the real error.
func internalError(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusInternalServerError, codeInternal, "Something went wrong")
}

// setAuthCookie stores the login token in an httpOnly cookie, so page
// JavaScript can't read it.
func (h *Handler) setAuthCookie(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    token,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.cfg.Production,
		SameSite: fiber.CookieSameSiteStrictMode,
	})
}
