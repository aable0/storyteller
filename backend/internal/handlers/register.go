package handlers

import (
	"errors"
	"fmt"
	"log"

	"storyteller/internal/db"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register creates a user and logs them in by setting the auth cookie.
func (h *Handler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}

	hash, err := HashPassword(req.Password)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return errorResponse(c, fiber.StatusBadRequest, codePasswordTooLong, "Password is longer than 72 bytes")
	}
	if err != nil {
		log.Printf("register: hash password: %v", err)
		return internalError(c)
	}

	// TODO(Phase 1): validate input and return "username/email taken"
	// errors. For now a duplicate is reported as an internal error.
	user, err := db.CreateUser(c.UserContext(), req.Username, req.Email, hash)
	if err != nil {
		log.Printf("register: %v", err)
		return internalError(c)
	}

	token, err := CreateToken(h.cfg.SecretKey, user.ID)
	if err != nil {
		log.Printf("register: create token: %v", err)
		return internalError(c)
	}
	h.setAuthCookie(c, token)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": fmt.Sprintf("User %s registered successfully", user.Username),
		"user":    user,
	})
}
