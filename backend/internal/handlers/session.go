package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// Logout deletes the auth cookie. It works whether or not the caller is
// logged in, so the client can always call it to reach a clean state.
//
// The token itself stays valid until it expires; there is no server-side
// session to delete (see docs/decisions.md).
func (h *Handler) Logout(c *fiber.Ctx) error {
	// An empty value and an expiry in the past tell the browser to delete
	// the cookie. Fiber's c.ClearCookie isn't used because it doesn't set
	// Path and SameSite like the original cookie.
	c.Cookie(h.authCookie("", time.Unix(0, 0)))
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Logged out",
	})
}

// Me returns the logged-in user. It must run behind RequireAuth.
func (h *Handler) Me(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"success": true,
		"user":    currentUser(c),
	})
}
