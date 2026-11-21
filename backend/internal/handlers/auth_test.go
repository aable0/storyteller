package handlers

import (
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "correct horse" {
		t.Fatal("hash equals the password")
	}
	if !VerifyPassword("correct horse", hash) {
		t.Error("the right password was rejected")
	}
	if VerifyPassword("wrong horse", hash) {
		t.Error("a wrong password was accepted")
	}
}

func TestHashPasswordTooLong(t *testing.T) {
	_, err := HashPassword(strings.Repeat("a", 73))
	if err != bcrypt.ErrPasswordTooLong {
		t.Fatalf("got %v, want bcrypt.ErrPasswordTooLong", err)
	}
}

func TestCreateToken(t *testing.T) {
	const secret = "test-secret-that-is-long-enough!!"
	tokenString, err := CreateToken(secret, "alice", "alice@example.com")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	parse := func(key string) (jwt.MapClaims, error) {
		claims := jwt.MapClaims{}
		_, err := jwt.ParseWithClaims(tokenString, claims,
			func(*jwt.Token) (any, error) { return []byte(key), nil },
			jwt.WithValidMethods([]string{"HS256"}),
			jwt.WithExpirationRequired(),
		)
		return claims, err
	}

	claims, err := parse(secret)
	if err != nil {
		t.Fatalf("token didn't verify with the right secret: %v", err)
	}
	if claims["username"] != "alice" || claims["email"] != "alice@example.com" {
		t.Errorf("unexpected claims: %v", claims)
	}

	if _, err := parse("some-other-secret-that-is-long!!"); err == nil {
		t.Error("token verified with the wrong secret")
	}
}
