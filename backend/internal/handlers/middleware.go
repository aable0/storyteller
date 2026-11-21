package handlers

import (
	"errors"
	"log"

	"storyteller/internal/db"

	"github.com/gofiber/fiber/v2"
)

// localsUser is the key under which RequireAuth stores the current user.
const localsUser = "user"

// RequireAuth only lets a request through if it carries a valid "jwt"
// cookie for a user that still exists. It stores that user in the
// request context; handlers behind it read it with currentUser(c).
//
// Use it per route (api.Get("/me", h.RequireAuth, h.Me)) or for a whole
// group (api.Group("/stories", h.RequireAuth)).
func (h *Handler) RequireAuth(c *fiber.Ctx) error {
	token := c.Cookies(authCookieName)
	if token == "" {
		return unauthenticated(c)
	}

	id, err := ParseToken(h.cfg.SecretKey, token)
	if err != nil {
		// Bad signature, expired, malformed, or an old token without an
		// ID. None of these are worth logging: the user just logs in again.
		return unauthenticated(c)
	}

	user, err := db.GetUserByID(c.UserContext(), id)
	if errors.Is(err, db.ErrUserNotFound) {
		// The token is genuine but the account is gone.
		return unauthenticated(c)
	}
	if err != nil {
		log.Printf("auth middleware: %v", err)
		return internalError(c)
	}

	// Store the struct itself. Its strings came from the database, so
	// they stay valid after the request, unlike strings Fiber hands out
	// from its reused request buffers.
	c.Locals(localsUser, user)
	return c.Next()
}

// currentUser returns the user that RequireAuth stored. Only call it from
// handlers behind RequireAuth; anywhere else it's a programming error.
func currentUser(c *fiber.Ctx) db.User {
	user, ok := c.Locals(localsUser).(db.User)
	if !ok {
		panic("handlers: currentUser called on a route without RequireAuth")
	}
	return user
}

func unauthenticated(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusUnauthorized, codeUnauthenticated, "You need to log in")
}
