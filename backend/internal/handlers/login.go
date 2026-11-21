package handlers

import (
	"errors"
	"log"
	"strings"

	"storyteller/internal/db"

	"github.com/gofiber/fiber/v2"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login checks the credentials and sets the auth cookie.
//
// "No such user" and "wrong password" give exactly the same response,
// so the endpoint can't be used to find out which usernames exist.
func (h *Handler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}

	// Same cleanup as signup. The lookup ignores case, so "alice" can
	// log in to the account "Alice".
	user, err := db.GetUserByUsername(c.UserContext(), strings.TrimSpace(req.Username))
	if errors.Is(err, db.ErrUserNotFound) {
		// Do the same slow bcrypt work as a real check (see dummyHash).
		VerifyPassword(req.Password, dummyHash())
		return invalidCredentials(c)
	}
	if err != nil {
		log.Printf("login: %v", err)
		return internalError(c)
	}

	if !VerifyPassword(req.Password, user.PasswordHash) {
		return invalidCredentials(c)
	}

	token, err := CreateToken(h.cfg.SecretKey, user.ID)
	if err != nil {
		log.Printf("login: create token: %v", err)
		return internalError(c)
	}
	h.setAuthCookie(c, token)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Authorized",
		"user":    user,
	})
}

func invalidCredentials(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusUnauthorized, codeInvalidCredentials, "Invalid username or password")
}
