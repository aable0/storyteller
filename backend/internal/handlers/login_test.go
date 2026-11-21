package handlers_test

import (
	"strings"
	"testing"

	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

func loginBody(username, password string) string {
	return `{"username":"` + username + `","password":"` + password + `"}`
}

func TestLogin(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	name := testdb.UniqueName("bob")
	user := createUser(t, name, "right-password")

	t.Run("correct password sets the cookie and returns the user", func(t *testing.T) {
		r := send(t, app, "POST", "/api/login", loginBody(name, "right-password"), "")
		if r.status != fiber.StatusOK {
			t.Fatalf("status %d, body %s", r.status, r.body)
		}
		if r.cookie == nil || r.cookie.Value == "" || !r.cookie.HttpOnly {
			t.Fatalf("expected an httpOnly jwt cookie, got %q", r.header)
		}
		if got := decodeUser(t, r.body); got.ID != user.ID || got.Username != name {
			t.Errorf("got user %+v, want ID %d %s", got, user.ID, name)
		}
		if strings.Contains(r.body, "password") {
			t.Errorf("response mentions the password: %s", r.body)
		}

		// The cookie it set is accepted by a protected endpoint.
		me := send(t, app, "GET", "/api/me", "", r.cookie.Value)
		if me.status != fiber.StatusOK || decodeUser(t, me.body).ID != user.ID {
			t.Errorf("/api/me with the login cookie: %d %s", me.status, me.body)
		}
	})

	t.Run("username is matched ignoring case", func(t *testing.T) {
		r := send(t, app, "POST", "/api/login", loginBody(" "+strings.ToUpper(name)+" ", "right-password"), "")
		if r.status != fiber.StatusOK {
			t.Fatalf("status %d, body %s", r.status, r.body)
		}
		// The response shows the username as it was registered.
		if got := decodeUser(t, r.body); got.Username != name {
			t.Errorf("got username %q, want %q", got.Username, name)
		}
	})

	t.Run("unknown user and wrong password look identical", func(t *testing.T) {
		wrongPassword := send(t, app, "POST", "/api/login", loginBody(name, "nope"), "")
		unknownUser := send(t, app, "POST", "/api/login", loginBody(testdb.UniqueName("ghost"), "nope"), "")

		wantError(t, wrongPassword, fiber.StatusUnauthorized, "invalid_credentials")
		if unknownUser.status != wrongPassword.status || unknownUser.body != wrongPassword.body {
			t.Errorf("responses differ:\n unknown user:   %d %s\n wrong password: %d %s",
				unknownUser.status, unknownUser.body, wrongPassword.status, wrongPassword.body)
		}
		if wrongPassword.header != "" || unknownUser.header != "" {
			t.Error("a failed login set a cookie")
		}
	})

	t.Run("invalid body", func(t *testing.T) {
		wantError(t, send(t, app, "POST", "/api/login", `not json`, ""), fiber.StatusBadRequest, "invalid_body")
	})
}
