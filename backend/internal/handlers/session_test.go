package handlers_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"storyteller/internal/handlers"
	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func TestMe(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	name := testdb.UniqueName("dana")
	user := createUser(t, name, "whatever-password")

	t.Run("valid cookie returns the user", func(t *testing.T) {
		token, err := handlers.CreateToken(testSecret, user.ID)
		if err != nil {
			t.Fatal(err)
		}
		r := send(t, app, "GET", "/api/me", "", token)
		if r.status != fiber.StatusOK {
			t.Fatalf("status %d, body %s", r.status, r.body)
		}
		got := decodeUser(t, r.body)
		want := userJSON{ID: user.ID, Username: name, Email: name + "@example.com"}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
		if strings.Contains(r.body, "password") {
			t.Errorf("response mentions the password: %s", r.body)
		}
	})

	sign := func(secret string, claims jwt.Claims) string {
		s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	future := jwt.NewNumericDate(time.Now().Add(time.Hour))
	sub := strconv.FormatInt(user.ID, 10)

	// One table covers the middleware: every way a cookie can be wrong.
	rejected := []struct {
		name, cookie string
	}{
		{"no cookie", ""},
		{"garbage", "not-a-token"},
		{"wrong secret", sign("another-secret-that-is-long-enough",
			jwt.RegisteredClaims{Subject: sub, ExpiresAt: future})},
		{"expired", sign(testSecret,
			jwt.RegisteredClaims{Subject: sub, ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))})},
		{"Phase 0 token without sub", sign(testSecret,
			jwt.MapClaims{"username": name, "email": name + "@example.com", "exp": future.Unix()})},
		// A genuine token for an ID that no user has (e.g. a deleted
		// account). Only the database lookup can catch this.
		{"user doesn't exist", sign(testSecret,
			jwt.RegisteredClaims{Subject: strconv.FormatInt(1<<62, 10), ExpiresAt: future})},
	}
	for _, tt := range rejected {
		t.Run(tt.name, func(t *testing.T) {
			wantError(t, send(t, app, "GET", "/api/me", "", tt.cookie), fiber.StatusUnauthorized, "unauthenticated")
		})
	}
}

func TestLogout(t *testing.T) {
	app := newTestApp() // no database needed

	// Logging out works with or without a cookie.
	for _, cookie := range []string{"", "some-old-token"} {
		r := send(t, app, "POST", "/api/logout", "", cookie)
		if r.status != fiber.StatusOK {
			t.Fatalf("status %d, body %s", r.status, r.body)
		}
		c := r.cookie
		if c == nil {
			t.Fatalf("no jwt cookie in Set-Cookie %q", r.header)
		}
		if c.Value != "" {
			t.Errorf("cookie value %q, want empty", c.Value)
		}
		if !c.Expires.Before(time.Now()) {
			t.Errorf("cookie expires %v, want a time in the past", c.Expires)
		}
		// The browser only deletes the cookie if these match the one
		// set at login.
		if c.Path != "/" || !c.HttpOnly || !strings.Contains(r.header, "SameSite=Strict") {
			t.Errorf("attributes don't match the login cookie: %q", r.header)
		}
	}
}
