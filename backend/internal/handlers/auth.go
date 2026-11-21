package handlers

import (
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// bcryptCost is how much work hashing a password takes. Each +1 doubles
// the time, which is what makes brute-forcing stolen hashes slow.
const bcryptCost = 14

// tokenLifetime is how long a login stays valid.
const tokenLifetime = 24 * time.Hour

// HashPassword returns a bcrypt hash of the password. It fails with
// bcrypt.ErrPasswordTooLong for passwords over 72 bytes.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(hash), err
}

// VerifyPassword reports whether password matches the bcrypt hash.
func VerifyPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash is a real bcrypt hash (same cost as user hashes) of a value
// nobody knows. Login checks the password against it when the username
// doesn't exist, so "no such user" takes as long as "wrong password"
// and response times don't reveal which usernames exist.
// It's computed once, on first use.
var dummyHash = sync.OnceValue(func() string {
	hash, err := HashPassword("not-a-real-password")
	if err != nil {
		// Can only happen if the constant above is over 72 bytes.
		panic("handlers: building dummy bcrypt hash: " + err.Error())
	}
	return hash
})

// CreateToken signs a JWT (HS256) that identifies the user.
func CreateToken(secret, username, email string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"email":    email,
		"exp":      time.Now().Add(tokenLifetime).Unix(),
	})
	return token.SignedString([]byte(secret))
}
