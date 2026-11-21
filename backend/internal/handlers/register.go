package handlers

import (
	"errors"
	"fmt"
	"log"

	"storyteller/internal/db"

	"github.com/gofiber/fiber/v2"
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

	// Check the input before hashing, so bad requests don't cost a
	// slow bcrypt run.
	req, verr := validateRegister(req)
	if verr != nil {
		return errorResponse(c, fiber.StatusBadRequest, verr.code, verr.message)
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		// Too-long passwords were already rejected, so this is unexpected.
		log.Printf("register: hash password: %v", err)
		return internalError(c)
	}

	user, err := db.CreateUser(c.UserContext(), req.Username, req.Email, hash)
	switch {
	case errors.Is(err, db.ErrUsernameTaken):
		return errorResponse(c, fiber.StatusConflict, codeUsernameTaken, "That username is already taken")
	case errors.Is(err, db.ErrEmailTaken):
		return errorResponse(c, fiber.StatusConflict, codeEmailTaken, "That email address is already registered")
	case err != nil:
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
