package handlers_test

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"storyteller/config"
	"storyteller/internal/db"
	"storyteller/internal/handlers"
	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func newTestApp() *fiber.App {
	h := handlers.New(config.Config{SecretKey: strings.Repeat("k", 32), Production: false})
	app := fiber.New()
	app.Post("/api/login", h.Login)
	return app
}

type result struct {
	status int
	body   string
	cookie string
}

func postLogin(t *testing.T, app *fiber.App, body string) result {
	t.Helper()
	req := httptest.NewRequest("POST", "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1) // -1: no timeout, bcrypt is slow
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return result{resp.StatusCode, string(b), resp.Header.Get("Set-Cookie")}
}

// createUser inserts a user directly. MinCost keeps the test fast;
// VerifyPassword works with any cost.
func createUser(t *testing.T, username, password string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateUser(context.Background(), username, username+"@example.com", string(hash)); err != nil {
		t.Fatal(err)
	}
}

func TestLogin(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	name := testdb.UniqueName("bob")
	createUser(t, name, "right-password")

	t.Run("correct password sets the cookie", func(t *testing.T) {
		r := postLogin(t, app, `{"username":"`+name+`","password":"right-password"}`)
		if r.status != fiber.StatusOK {
			t.Fatalf("status %d, body %s", r.status, r.body)
		}
		if !strings.HasPrefix(r.cookie, "jwt=") || !strings.Contains(strings.ToLower(r.cookie), "httponly") {
			t.Errorf("expected an httpOnly jwt cookie, got %q", r.cookie)
		}
	})

	t.Run("unknown user and wrong password look identical", func(t *testing.T) {
		wrongPassword := postLogin(t, app, `{"username":"`+name+`","password":"nope"}`)
		unknownUser := postLogin(t, app, `{"username":"`+testdb.UniqueName("ghost")+`","password":"nope"}`)

		if wrongPassword.status != fiber.StatusUnauthorized {
			t.Errorf("wrong password: status %d, want 401", wrongPassword.status)
		}
		if unknownUser.status != wrongPassword.status || unknownUser.body != wrongPassword.body {
			t.Errorf("responses differ:\n unknown user:   %d %s\n wrong password: %d %s",
				unknownUser.status, unknownUser.body, wrongPassword.status, wrongPassword.body)
		}
		if !strings.Contains(wrongPassword.body, `"code":"invalid_credentials"`) {
			t.Errorf("body %s doesn't contain the invalid_credentials code", wrongPassword.body)
		}
		if wrongPassword.cookie != "" || unknownUser.cookie != "" {
			t.Error("a failed login set a cookie")
		}
	})

	t.Run("invalid body", func(t *testing.T) {
		r := postLogin(t, app, `not json`)
		if r.status != fiber.StatusBadRequest || !strings.Contains(r.body, `"code":"invalid_body"`) {
			t.Errorf("got %d %s, want 400 invalid_body", r.status, r.body)
		}
	})
}
