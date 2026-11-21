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
	app.Get("/boom/teapot", func(c *fiber.Ctx) error { return fiber.ErrTeapot })
	// The real server raises this before any handler runs when a body is
	// over the 4 MB limit. app.Test can't reproduce that (it returns a Go
	// error instead of a response), so return the same error here.
	app.Get("/boom/too-large", func(c *fiber.Ctx) error { return fiber.ErrRequestEntityTooLarge })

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
		{"body too large", "GET", "/boom/too-large", 413, "body_too_large"},
		{"other client error keeps its status", "GET", "/boom/teapot", 418, "bad_request"},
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
