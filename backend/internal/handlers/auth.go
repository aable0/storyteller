package handlers

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// bcryptCost is how much work hashing a password takes. Each +1 doubles
// the time, which is what makes brute-forcing stolen hashes slow. 12 takes
// roughly a quarter of a second, which every login and signup pays.
const bcryptCost = 12

// tokenLifetime is how long a login stays valid. Turns can be days
// apart, so a short lifetime would mean logging in on almost every
// visit (see docs/decisions.md).
const tokenLifetime = 30 * 24 * time.Hour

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

// CreateToken signs a JWT (HS256) that identifies the user by ID. The
// token holds only the ID ("sub"); the username and email are loaded
// fresh from the database on every request, so they're never stale.
func CreateToken(secret string, userID int64) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
	})
	return token.SignedString([]byte(secret))
}

// errNoSubject is returned for a token without a usable user ID, such as
// one issued before tokens carried "sub".
var errNoSubject = errors.New("token has no valid subject")

// ParseToken checks the token's signature and expiry and returns the
// user ID it was issued for.
func ParseToken(secret, tokenString string) (int64, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(tokenString, &claims,
		func(*jwt.Token) (any, error) { return []byte(secret), nil },
		// Only accept the algorithm we sign with. Without this an attacker
		// could pick a different one (the classic "alg: none" attack).
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: %q", errNoSubject, claims.Subject)
	}
	return id, nil
}
