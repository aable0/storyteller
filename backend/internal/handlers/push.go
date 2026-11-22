package handlers

import (
	"encoding/base64"
	"log"
	"net/url"
	"strings"

	"storyteller/internal/db"

	"github.com/gofiber/fiber/v2"
)

// The languages a notification can be worded in: the client's locales
// (client/project.inlang). The service worker builds the text.
var pushLocales = map[string]bool{"en": true, "tr": true}

// maxEndpointLength caps the push endpoint URL. Real ones are a few
// hundred characters.
const maxEndpointLength = 2048

// PushKey answers the server's VAPID public key, which the browser needs
// to subscribe (applicationServerKey). 503 push_unavailable means the
// server has no keys, so notifications can't be turned on.
func (h *Handler) PushKey(c *fiber.Ctx) error {
	if !h.cfg.PushEnabled() {
		return pushUnavailable(c)
	}
	return c.JSON(fiber.Map{"success": true, "publicKey": h.cfg.VAPIDPublicKey})
}

type subscribeRequest struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Locale string `json:"locale"`
}

// SubscribePush turns notifications on for the browser that sends it:
// the body is its PushSubscription (as from toJSON()) plus the app's
// language there. Sending it again updates it, so the page re-sends it
// on every load to keep the language and keys current.
func (h *Handler) SubscribePush(c *fiber.Ctx) error {
	if !h.cfg.PushEnabled() {
		return pushUnavailable(c)
	}
	var req subscribeRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}
	if !validSubscription(req) {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidSubscription,
			"The push subscription or its language isn't valid")
	}
	err := db.SavePushSubscription(c.UserContext(), db.PushSubscription{
		UserID:   currentUser(c).ID,
		Endpoint: req.Endpoint,
		P256dh:   req.Keys.P256dh,
		Auth:     req.Keys.Auth,
		Locale:   req.Locale,
	})
	if err != nil {
		log.Printf("subscribe push: %v", err)
		return internalError(c)
	}
	return c.JSON(fiber.Map{"success": true})
}

type unsubscribeRequest struct {
	Endpoint string `json:"endpoint"`
}

// UnsubscribePush turns notifications off for one browser of the
// current user. An endpoint they don't have is fine (nothing to do), so
// it also works when it's repeated, and even when push is off.
func (h *Handler) UnsubscribePush(c *fiber.Ctx) error {
	var req unsubscribeRequest
	if err := c.BodyParser(&req); err != nil || req.Endpoint == "" {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}
	if err := db.DeletePushSubscription(c.UserContext(), currentUser(c).ID, req.Endpoint); err != nil {
		log.Printf("unsubscribe push: %v", err)
		return internalError(c)
	}
	return c.JSON(fiber.Map{"success": true})
}

// pushServices are the hosts browsers' push services use. The server
// POSTs to a subscription's endpoint, so it only accepts these: any
// other address could make it call something it shouldn't, such as a
// service on the server's private network. An entry starting with "." also
// matches any host ending in it.
var pushServices = []string{
	"fcm.googleapis.com",         // Chrome, Edge on Android, Brave, Opera, Samsung Internet…
	"android.googleapis.com",     // Chrome's older endpoints
	".push.services.mozilla.com", // Firefox
	".notify.windows.com",        // Edge on Windows
	".push.apple.com",            // Safari (macOS, iOS home-screen apps)
}

// validSubscription checks a subscription before it's stored: the
// server will POST to the endpoint, and encrypt for the keys.
//   - The endpoint must be an https URL at a known push service.
//   - p256dh is the browser's P-256 public key: 65 bytes, uncompressed.
//   - auth is a 16-byte secret.
func validSubscription(req subscribeRequest) bool {
	if len(req.Endpoint) > maxEndpointLength || !knownPushService(req.Endpoint) {
		return false
	}
	key, err := decodeBase64URL(req.Keys.P256dh)
	if err != nil || len(key) != 65 || key[0] != 0x04 {
		return false
	}
	auth, err := decodeBase64URL(req.Keys.Auth)
	if err != nil || len(auth) != 16 {
		return false
	}
	return pushLocales[req.Locale]
}

// knownPushService reports whether endpoint is an https URL, on the
// default port, at one of the pushServices.
func knownPushService(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, service := range pushServices {
		if host == service || (strings.HasPrefix(service, ".") && strings.HasSuffix(host, service)) {
			return true
		}
	}
	return false
}

// decodeBase64URL decodes base64url with or without padding (browsers
// send it without).
func decodeBase64URL(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}

func pushUnavailable(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusServiceUnavailable, codePushUnavailable,
		"Push notifications aren't set up on this server")
}
