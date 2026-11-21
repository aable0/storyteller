package handlers

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const testSecret = "test-secret-that-is-long-enough!!"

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

func TestCreateAndParseToken(t *testing.T) {
	token, err := CreateToken(testSecret, 42)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	id, err := ParseToken(testSecret, token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if id != 42 {
		t.Errorf("got user ID %d, want 42", id)
	}
}

// sign makes a token with arbitrary claims and algorithm, to build the
// broken tokens ParseToken must reject.
func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.Claims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestParseTokenRejects(t *testing.T) {
	future := jwt.NewNumericDate(time.Now().Add(time.Hour))
	past := jwt.NewNumericDate(time.Now().Add(-time.Hour))
	valid, err := CreateToken(testSecret, 42)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		token string
	}{
		{"empty", ""},
		{"garbage", "not-a-token"},
		{"wrong secret", sign(t, jwt.SigningMethodHS256, []byte("another-secret-that-is-long-enough"),
			jwt.RegisteredClaims{Subject: "42", ExpiresAt: future})},
		{"expired", sign(t, jwt.SigningMethodHS256, []byte(testSecret),
			jwt.RegisteredClaims{Subject: "42", ExpiresAt: past})},
		{"no expiry", sign(t, jwt.SigningMethodHS256, []byte(testSecret),
			jwt.RegisteredClaims{Subject: "42"})},
		{"other HMAC algorithm", sign(t, jwt.SigningMethodHS512, []byte(testSecret),
			jwt.RegisteredClaims{Subject: "42", ExpiresAt: future})},
		{"alg none", sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType,
			jwt.RegisteredClaims{Subject: "42", ExpiresAt: future})},
		{"no subject (Phase 0 token)", sign(t, jwt.SigningMethodHS256, []byte(testSecret),
			jwt.MapClaims{"username": "alice", "email": "a@example.com", "exp": future.Unix()})},
		{"non-numeric subject", sign(t, jwt.SigningMethodHS256, []byte(testSecret),
			jwt.RegisteredClaims{Subject: "alice", ExpiresAt: future})},
		{"zero subject", sign(t, jwt.SigningMethodHS256, []byte(testSecret),
			jwt.RegisteredClaims{Subject: "0", ExpiresAt: future})},
		{"tampered signature", valid + "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if id, err := ParseToken(testSecret, tt.token); err == nil {
				t.Errorf("accepted, got user ID %d", id)
			}
		})
	}
}

func TestParseTokenNoSubjectError(t *testing.T) {
	token := sign(t, jwt.SigningMethodHS256, []byte(testSecret),
		jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))})
	if _, err := ParseToken(testSecret, token); !errors.Is(err, errNoSubject) {
		t.Errorf("got %v, want errNoSubject", err)
	}
}
