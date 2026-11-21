package handlers_test

import (
	"encoding/json"
	"strings"
	"testing"

	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

func registerBody(username, email, password string) string {
	b, err := json.Marshal(map[string]string{"username": username, "email": email, "password": password})
	if err != nil {
		panic(err)
	}
	return string(b)
}

func TestRegister(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()

	t.Run("success logs the new user in", func(t *testing.T) {
		name := testdb.UniqueUsername()
		r := send(t, app, "POST", "/api/register", registerBody(name, name+"@Example.com", "password1"), "")
		if r.status != fiber.StatusOK {
			t.Fatalf("status %d, body %s", r.status, r.body)
		}
		user := decodeUser(t, r.body)
		if user.Username != name || user.Email != strings.ToLower(name)+"@example.com" || user.ID == 0 {
			t.Errorf("unexpected user %+v (email should be lowercased)", user)
		}
		if r.cookie == nil || r.cookie.Value == "" {
			t.Fatalf("no jwt cookie: %q", r.header)
		}
		me := send(t, app, "GET", "/api/me", "", r.cookie.Value)
		if me.status != fiber.StatusOK || decodeUser(t, me.body).ID != user.ID {
			t.Errorf("/api/me with the signup cookie: %d %s", me.status, me.body)
		}
	})

	t.Run("invalid input", func(t *testing.T) {
		name := testdb.UniqueUsername()
		tests := []struct{ name, body, code string }{
			{"bad JSON", `{`, "invalid_body"},
			{"bad username", registerBody("a!", name+"@example.com", "password1"), "invalid_username"},
			{"bad email", registerBody(name, "not-an-email", "password1"), "invalid_email"},
			{"short password", registerBody(name, name+"@example.com", "short"), "password_too_short"},
			{"long password", registerBody(name, name+"@example.com", strings.Repeat("a", 73)), "password_too_long"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				r := send(t, app, "POST", "/api/register", tt.body, "")
				wantError(t, r, fiber.StatusBadRequest, tt.code)
				if r.header != "" {
					t.Error("a failed signup set a cookie")
				}
			})
		}
	})

	t.Run("taken username, in a different case", func(t *testing.T) {
		existing := createUser(t, testdb.UniqueUsername(), "password1")
		r := send(t, app, "POST", "/api/register",
			registerBody(strings.ToUpper(existing.Username), testdb.UniqueUsername()+"@example.com", "password1"), "")
		wantError(t, r, fiber.StatusConflict, "username_taken")
	})

	t.Run("taken email, in a different case", func(t *testing.T) {
		existing := createUser(t, testdb.UniqueUsername(), "password1")
		r := send(t, app, "POST", "/api/register",
			registerBody(testdb.UniqueUsername(), strings.ToUpper(existing.Email), "password1"), "")
		wantError(t, r, fiber.StatusConflict, "email_taken")
	})
}
