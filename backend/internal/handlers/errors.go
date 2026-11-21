package handlers

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
)

// ErrorHandler answers every error that isn't already a response, in
// the same JSON shape as errorResponse, so the client always gets a
// code it can translate.
//
// Fiber calls it when a handler or middleware returns an error, for
// requests no route handles, and for requests the server rejects before
// any handler runs (e.g. a body over the 4 MB limit). Without it, Fiber
// would answer in plain text ("Cannot GET /api/nope"). Our handlers
// normally send their own JSON errors, so whatever reaches this is a
// routing miss, a rejected request, or a bug.
func ErrorHandler(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		switch fe.Code {
		case fiber.StatusNotFound:
			return errorResponse(c, fe.Code, codeNotFound, "No such endpoint")
		case fiber.StatusMethodNotAllowed:
			return errorResponse(c, fe.Code, codeMethodNotAllowed, "Method not allowed on this endpoint")
		case fiber.StatusRequestEntityTooLarge:
			return errorResponse(c, fe.Code, codeBodyTooLarge, "Request body too large")
		}
		// Any other problem with the request itself (4xx) keeps its
		// status; it's the client's mistake, not a server failure.
		if fe.Code >= 400 && fe.Code < 500 {
			return errorResponse(c, fe.Code, codeBadRequest, fe.Message)
		}
	}

	// Everything else is unexpected: log it, and keep the details out of
	// the response. Only the method and path are logged, never bodies,
	// which may contain passwords.
	log.Printf("unhandled error on %s %s: %v", c.Method(), c.Path(), err)
	return internalError(c)
}
