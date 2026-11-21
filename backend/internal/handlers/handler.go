package handlers

import "storyteller/config"

// Handler holds what the HTTP handlers need from the outside world.
// Passing config in (instead of reading env vars inside each handler)
// keeps the handlers easy to test with a known configuration.
type Handler struct {
	cfg config.Config
}

// New creates the handlers for the given configuration.
func New(cfg config.Config) *Handler {
	return &Handler{cfg: cfg}
}
