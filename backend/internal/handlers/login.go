package handlers

import (
	"fmt"
	"storyteller/config"
	"storyteller/internal/db"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type loginUser struct{
	Username string `json:"username"`
	Password string  `json:"password"`
}

func Login(c *fiber.Ctx) error {
	
	var userLogin loginUser
	
	if err:= c.BodyParser(&userLogin); err!=nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	user, err:=db.GetUSerbyUsername(userLogin.Username)
	if err!=nil{
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err,
		})
	}
	
	if VerifyPassword(userLogin.Password, user.Password){
		token,err := CreateToken(user.Username, user.Email)
		fmt.Println(token)
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"token": token,
			"err": err,
		})
	} else{
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Wrong Password",
		})
	}
	

	
}

func VerifyPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}

func CreateToken(username, email string) (string, error){
	secretKey := []byte(config.GetSecretKeyOfToken())
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"email": email,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
		"authorized": true,
	})	

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		
		return "", err
	}

	return tokenString, nil

}