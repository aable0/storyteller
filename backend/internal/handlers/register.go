package handlers

import (
	"fmt"
	"storyteller/config"
	"storyteller/internal/db"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *fiber.Ctx) error {
	var user db.User
	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	
	user.Password, _ = HashPassword(user.Password)

  // TODO: error messages
	if err := db.CreateUser(user); err!=nil{
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
      "success": false,
			"message": "Failed to register user",
		})
	}
	fmt.Println(user)
  // Set token
  token,_ := CreateToken(user.Username, user.Email)
  c.Cookie(&fiber.Cookie{
      Name:     "jwt",
      Value:    token,
      Path:     "/",
      HTTPOnly: true,
      Secure:   config.GetProduciton(),
      SameSite: "Strict",
  })
	return  c.Status(fiber.StatusOK).JSON(fiber.Map{
    "success": true,
		"message": fmt.Sprintf("User %s registered successfully", user.Username),
	})
	
}

func HashPassword( password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}
