package handlers_test

import (
	"errors"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// These tests don't touch the database, so they always run.

func TestErrorHandler(t *testing.T) {
	app := newTestApp()
	// Extra routes that misbehave on purpose. Registered after NewApp,
	// they still sit behind its recover middleware and error handler.
	app.Get("/boom/panic", func(c *fiber.Ctx) error { panic("test panic") })
	app.Get("/boom/error", func(c *fiber.Ctx) error { return errors.New("test error") })

	tests := []struct {
		name, method, path string
		status             int
		code               string
	}{
		{"unknown path", "GET", "/api/nope", 404, "not_found"},
		{"unknown path outside /api", "GET", "/", 404, "not_found"},
		{"wrong method", "POST", "/api/me", 405, "method_not_allowed"},
		{"panicking handler", "GET", "/boom/panic", 500, "internal_error"},
		{"plain returned error", "GET", "/boom/error", 500, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := send(t, app, tt.method, tt.path, "", "")
			wantError(t, r, tt.status, tt.code)
			if r.body == "" || r.body[0] != '{' {
				t.Errorf("body is not JSON: %q", r.body)
			}
		})
	}
}
