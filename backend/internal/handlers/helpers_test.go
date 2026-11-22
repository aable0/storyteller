package handlers_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"storyteller/config"
	"storyteller/internal/db"
	"storyteller/internal/live"
	"storyteller/routes"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

const testSecret = "test-secret-that-is-long-enough!!"

// newTestApp builds the app exactly like the server does (routes.NewApp),
// so the tests also cover the wiring (which routes are protected by
// RequireAuth) and the JSON error handler.
func newTestApp() *fiber.App {
	app, _ := newLiveApp()
	return app
}

// newLiveApp is newTestApp that also returns the app's live-update hub,
// so a test can listen to the events it sends.
func newLiveApp() (*fiber.App, *live.Hub) {
	hub := live.NewHub()
	return routes.NewApp(testConfig(), hub, &pushRecorder{}), hub
}

// newPushApp is newTestApp that also returns what the app's push
// notifications would have sent (see pushes_test.go).
func newPushApp() (*fiber.App, *pushRecorder) {
	rec := &pushRecorder{}
	return routes.NewApp(testConfig(), live.NewHub(), rec), rec
}

// testConfig is the configuration the test apps use. A test that needs
// a different setting changes its copy and builds its own app.
func testConfig() config.Config {
	return config.Config{
		SecretKey:   testSecret,
		Production:  false,
		CORSOrigins: []string{"http://localhost:5173"},
	}
}

type result struct {
	status int
	body   string
	cookie *http.Cookie // the "jwt" cookie from Set-Cookie, or nil
	header string       // the raw Set-Cookie header
}

// send makes a request. body may be "" (no body); cookie may be "" (no
// jwt cookie).
func send(t *testing.T, app *fiber.App, method, path, body, cookie string) result {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "jwt", Value: cookie})
	}
	resp, err := app.Test(req, -1) // -1: no timeout, bcrypt is slow
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	res := result{status: resp.StatusCode, body: string(b), header: resp.Header.Get("Set-Cookie")}
	for _, c := range resp.Cookies() {
		if c.Name == "jwt" {
			res.cookie = c
		}
	}
	return res
}

// userJSON is the "user" object in API responses.
type userJSON struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// decodeUser reads the "user" field of a response body.
func decodeUser(t *testing.T, body string) userJSON {
	t.Helper()
	var v struct {
		User *userJSON `json:"user"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	if v.User == nil {
		t.Fatalf("no user in %s", body)
	}
	return *v.User
}

// wantError checks the status and error code of a failed request.
func wantError(t *testing.T, r result, status int, code string) {
	t.Helper()
	if r.status != status || !strings.Contains(r.body, `"code":"`+code+`"`) {
		t.Errorf("got %d %s, want %d %s", r.status, r.body, status, code)
	}
}

// createUser inserts a user directly. MinCost keeps the test fast;
// VerifyPassword works with any cost.
func createUser(t *testing.T, username, password string) db.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	user, err := db.CreateUser(context.Background(), username, username+"@example.com", string(hash))
	if err != nil {
		t.Fatal(err)
	}
	return user
}
