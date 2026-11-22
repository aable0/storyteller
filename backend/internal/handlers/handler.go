package handlers

import (
	"context"
	"time"

	"storyteller/config"
	"storyteller/internal/live"
	"storyteller/internal/push"

	"github.com/gofiber/fiber/v2"
)

// Handler holds what the HTTP handlers need from the outside world.
// Passing config in (instead of reading env vars inside each handler)
// keeps the handlers easy to test with a known configuration. The hub
// sends live updates to open tabs, and the pusher push notifications to
// phones; tests pass their own to listen in.
type Handler struct {
	cfg  config.Config
	hub  *live.Hub
	push Pusher
}

// Pusher sends push notifications. *push.Service is the real one.
type Pusher interface {
	// Notify sends in the background and doesn't wait.
	Notify(userIDs []int64, msg push.Message)
	// NotifyNow sends and waits for the push services' answers.
	NotifyNow(ctx context.Context, userIDs []int64, msg push.Message) (push.Result, error)
}

// New creates the handlers for the given configuration, live-update hub
// and push sender.
func New(cfg config.Config, hub *live.Hub, pusher Pusher) *Handler {
	return &Handler{cfg: cfg, hub: hub, push: pusher}
}

// Error codes returned in the "code" field of error responses. They are
// stable, so the frontend can translate them. The "message" next to
// them is English and only meant for developers and logs.
const (
	codeInvalidBody        = "invalid_body"
	codeInvalidCredentials = "invalid_credentials"
	codeUnauthenticated    = "unauthenticated"
	codeInvalidUsername    = "invalid_username"
	codeInvalidEmail       = "invalid_email"
	codePasswordTooShort   = "password_too_short"
	codePasswordTooLong    = "password_too_long"
	codeUsernameTaken      = "username_taken"
	codeEmailTaken         = "email_taken"
	// Signup needs the shared code (REGISTRATION_CODE), and it was wrong
	// or missing (Phase 12).
	codeRegistrationCodeInvalid = "registration_code_invalid"
	codeNotFound                = "not_found"
	codeMethodNotAllowed        = "method_not_allowed"
	codeBodyTooLarge            = "body_too_large"
	codeBadRequest              = "bad_request"
	codeInternal                = "internal_error"

	// Stories (Phase 3)
	codeInvalidTitle               = "invalid_title"
	codeInvalidLimit               = "invalid_limit"
	codeStoryNotFound              = "story_not_found"
	codeInviteNotFound             = "invite_not_found"
	codeStoryFinished              = "story_finished"
	codeContributionEmpty          = "contribution_empty"
	codeContributionTooLong        = "contribution_too_long"
	codeContributionNotOneWord     = "contribution_not_one_word"
	codeContributionNotOneSentence = "contribution_not_one_sentence"
	codeNotYourTurn                = "not_your_turn"
	codeTurnTaken                  = "turn_taken"
	codeNotHost                    = "not_host"

	// Sharing (Phase 4)
	codeStoryNotFinished = "story_not_finished"
	codeShareNotFound    = "share_not_found"

	// Removing members (Phase 5)
	codeMemberNotFound   = "member_not_found"
	codeCannotRemoveHost = "cannot_remove_host"
	codeJoinBlocked      = "join_blocked"

	// Blind mode (Phase 6)
	codeInvalidVisibility = "invalid_visibility"

	// Edits (Phase 7)
	codeContributionNotFound = "contribution_not_found"
	codeNotYourContribution  = "not_your_contribution"
	codeEditUnchanged        = "edit_unchanged"
	codeEditRequestNotFound  = "edit_request_not_found"

	// Push notifications (Phase 13)
	codePushUnavailable     = "push_unavailable"
	codeInvalidSubscription = "invalid_subscription"
)

// errorResponse sends the standard error shape:
// {"success": false, "code": "...", "message": "..."}.
func errorResponse(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"success": false,
		"code":    code,
		"message": message,
	})
}

// internalError hides the details of an unexpected failure from the
// client. The caller logs the real error.
func internalError(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusInternalServerError, codeInternal, "Something went wrong")
}

// authCookieName is the cookie that holds the login token.
const authCookieName = "jwt"

// authCookie builds the auth cookie. Setting and clearing it both go
// through here, so the attributes can never drift apart. That matters:
// the browser only replaces (or deletes) a cookie whose name, Path and
// Domain match the one it has.
func (h *Handler) authCookie(value string, expires time.Time) *fiber.Cookie {
	return &fiber.Cookie{
		Name:     authCookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HTTPOnly: true, // page JavaScript can't read it
		Secure:   h.cfg.Production,
		SameSite: fiber.CookieSameSiteStrictMode,
	}
}

// setAuthCookie stores the login token in the auth cookie. It expires
// together with the token.
func (h *Handler) setAuthCookie(c *fiber.Ctx, token string) {
	c.Cookie(h.authCookie(token, time.Now().Add(tokenLifetime)))
}
