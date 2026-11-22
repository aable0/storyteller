package handlers_test

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"storyteller/internal/db"
	"storyteller/internal/live"
	"storyteller/internal/testdb"
	"storyteller/routes"

	"github.com/SherClockHolmes/webpush-go"
	"github.com/gofiber/fiber/v2"
)

// pushConfig builds an app whose config has push turned on (a fresh
// VAPID pair), and returns it with the public key and its recorder.
func pushConfig(t *testing.T) configWithKey {
	t.Helper()
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	c := testConfig()
	c.VAPIDPublicKey, c.VAPIDPrivateKey, c.VAPIDSubject = public, private, "https://teller.example"
	rec := &pushRecorder{}
	return configWithKey{app: routes.NewApp(c, live.NewHub(), rec), publicKey: public, pusher: rec}
}

type configWithKey struct {
	app       *fiber.App
	publicKey string
	pusher    *pushRecorder
}

// browserKeys makes the keys a browser would send with its subscription:
// a P-256 public key and a 16-byte auth secret, both base64url.
func browserKeys(t *testing.T) (p256dh, auth string) {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString(key.PublicKey().Bytes()), enc.EncodeToString(secret)
}

// subscriptionBody is a subscribe request for a new, unique endpoint.
func subscriptionBody(t *testing.T, locale string) (body, endpoint string) {
	t.Helper()
	p256dh, auth := browserKeys(t)
	endpoint = "https://fcm.googleapis.com/fcm/send/" + testdb.UniqueName("ep")
	return fmt.Sprintf(`{"endpoint":%q,"keys":{"p256dh":%q,"auth":%q},"locale":%q}`,
		endpoint, p256dh, auth, locale), endpoint
}

// subscriptionsOf returns the user's stored subscriptions.
func subscriptionsOf(t *testing.T, userID int64) []db.PushSubscription {
	t.Helper()
	subs, err := db.PushSubscriptionsFor(context.Background(), []int64{userID})
	if err != nil {
		t.Fatal(err)
	}
	return subs
}

func TestPushRoutesNeedLogin(t *testing.T) {
	app := newTestApp() // RequireAuth answers first, no database needed
	for _, r := range []struct{ method, path string }{
		{"GET", "/api/push/key"},
		{"POST", "/api/push/subscribe"},
		{"POST", "/api/push/unsubscribe"},
		{"POST", "/api/push/test"},
	} {
		wantError(t, send(t, app, r.method, r.path, "", ""), fiber.StatusUnauthorized, "unauthenticated")
	}
}

func TestPushOffWithoutKeys(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp() // testConfig has no VAPID keys
	p := newPlayer(t)
	body, _ := subscriptionBody(t, "en")

	wantError(t, send(t, app, "GET", "/api/push/key", "", p.cookie), fiber.StatusServiceUnavailable, "push_unavailable")
	wantError(t, send(t, app, "POST", "/api/push/subscribe", body, p.cookie), fiber.StatusServiceUnavailable, "push_unavailable")
	if subs := subscriptionsOf(t, p.ID); len(subs) != 0 {
		t.Errorf("stored %d subscriptions with push off", len(subs))
	}
}

func TestPushKey(t *testing.T) {
	testdb.Setup(t)
	s := pushConfig(t)
	p := newPlayer(t)
	r := send(t, s.app, "GET", "/api/push/key", "", p.cookie)
	if r.status != fiber.StatusOK || !strings.Contains(r.body, `"publicKey":"`+s.publicKey+`"`) {
		t.Errorf("got %d %s", r.status, r.body)
	}
	if strings.Contains(strings.ToLower(r.body), "private") {
		t.Errorf("the key response mentions the private key: %s", r.body)
	}
}

func TestSubscribePush(t *testing.T) {
	testdb.Setup(t)
	s := pushConfig(t)
	alice, bob := newPlayer(t), newPlayer(t)

	body, endpoint := subscriptionBody(t, "tr")
	if r := send(t, s.app, "POST", "/api/push/subscribe", body, alice.cookie); r.status != fiber.StatusOK {
		t.Fatalf("subscribe: %d %s", r.status, r.body)
	}
	subs := subscriptionsOf(t, alice.ID)
	if len(subs) != 1 || subs[0].Endpoint != endpoint || subs[0].Locale != "tr" {
		t.Fatalf("stored %+v", subs)
	}

	// The page re-sends it on every load: same endpoint, new language.
	again := strings.Replace(body, `"locale":"tr"`, `"locale":"en"`, 1)
	if r := send(t, s.app, "POST", "/api/push/subscribe", again, alice.cookie); r.status != fiber.StatusOK {
		t.Fatalf("subscribe again: %d %s", r.status, r.body)
	}
	if subs := subscriptionsOf(t, alice.ID); len(subs) != 1 || subs[0].Locale != "en" {
		t.Errorf("after re-sending: %+v", subs)
	}

	// Bob logs in on the same browser and turns notifications on: the
	// browser now notifies Bob, not Alice.
	if r := send(t, s.app, "POST", "/api/push/subscribe", again, bob.cookie); r.status != fiber.StatusOK {
		t.Fatalf("subscribe as bob: %d %s", r.status, r.body)
	}
	if subs := subscriptionsOf(t, alice.ID); len(subs) != 0 {
		t.Errorf("alice still has %+v", subs)
	}
	if subs := subscriptionsOf(t, bob.ID); len(subs) != 1 || subs[0].Endpoint != endpoint {
		t.Errorf("bob has %+v", subs)
	}
}

func TestSubscribePushValidation(t *testing.T) {
	testdb.Setup(t)
	s := pushConfig(t)
	p := newPlayer(t)
	p256dh, auth := browserKeys(t)
	enc := base64.RawURLEncoding
	body := func(endpoint, p256dh, auth, locale string) string {
		return fmt.Sprintf(`{"endpoint":%q,"keys":{"p256dh":%q,"auth":%q},"locale":%q}`,
			endpoint, p256dh, auth, locale)
	}
	ok := "https://fcm.googleapis.com/fcm/send/abc"
	tests := []struct {
		name, body string
	}{
		{"http endpoint", body("http://fcm.googleapis.com/fcm/send/abc", p256dh, auth, "en")},
		{"not a push service", body("https://example.com/push", p256dh, auth, "en")},
		{"a private address", body("https://100.100.10.1/admin", p256dh, auth, "en")},
		{"a look-alike host", body("https://fcm.googleapis.com.evil.example/x", p256dh, auth, "en")},
		{"a suffix without the dot", body("https://evilpush.apple.com/x", p256dh, auth, "en")},
		{"another port", body("https://fcm.googleapis.com:8443/fcm/send/abc", p256dh, auth, "en")},
		{"user info", body("https://me@fcm.googleapis.com/fcm/send/abc", p256dh, auth, "en")},
		{"no endpoint", body("", p256dh, auth, "en")},
		{"endpoint too long", body(ok+strings.Repeat("a", 2048), p256dh, auth, "en")},
		{"p256dh not base64url", body(ok, "not a key!", auth, "en")},
		{"p256dh too short", body(ok, enc.EncodeToString(make([]byte, 33)), auth, "en")},
		{"p256dh not uncompressed", body(ok, enc.EncodeToString(make([]byte, 65)), auth, "en")},
		{"auth wrong size", body(ok, p256dh, enc.EncodeToString(make([]byte, 8)), "en")},
		{"unknown locale", body(ok, p256dh, auth, "de")},
		{"no locale", body(ok, p256dh, auth, "")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := send(t, s.app, "POST", "/api/push/subscribe", tt.body, p.cookie)
			wantError(t, r, fiber.StatusBadRequest, "invalid_subscription")
		})
	}
	wantError(t, send(t, s.app, "POST", "/api/push/subscribe", "{", p.cookie), fiber.StatusBadRequest, "invalid_body")
	if subs := subscriptionsOf(t, p.ID); len(subs) != 0 {
		t.Errorf("stored %+v", subs)
	}

	// Every browser's push service is accepted.
	for _, endpoint := range []string{
		"https://fcm.googleapis.com/fcm/send/",
		"https://updates.push.services.mozilla.com/wpush/v2/",
		"https://wns2-par02p.notify.windows.com/w/?token=",
		"https://web.push.apple.com/",
	} {
		ok := body(endpoint+testdb.UniqueName("ep"), p256dh, auth, "en")
		if r := send(t, s.app, "POST", "/api/push/subscribe", ok, p.cookie); r.status != fiber.StatusOK {
			t.Errorf("%s: %d %s", endpoint, r.status, r.body)
		}
	}

	// Padded base64 (some browsers' polyfills) is accepted.
	padded := body("https://fcm.googleapis.com/fcm/send/"+testdb.UniqueName("ep"), p256dh+"=", auth+"==", "en")
	if r := send(t, s.app, "POST", "/api/push/subscribe", padded, p.cookie); r.status != fiber.StatusOK {
		t.Errorf("padded keys: %d %s", r.status, r.body)
	}
}

func TestUnsubscribePush(t *testing.T) {
	testdb.Setup(t)
	s := pushConfig(t)
	alice, bob := newPlayer(t), newPlayer(t)
	body, endpoint := subscriptionBody(t, "en")
	if r := send(t, s.app, "POST", "/api/push/subscribe", body, alice.cookie); r.status != fiber.StatusOK {
		t.Fatalf("subscribe: %d %s", r.status, r.body)
	}
	off := fmt.Sprintf(`{"endpoint":%q}`, endpoint)

	// Someone else's endpoint: nothing happens.
	if r := send(t, s.app, "POST", "/api/push/unsubscribe", off, bob.cookie); r.status != fiber.StatusOK {
		t.Fatalf("bob unsubscribe: %d %s", r.status, r.body)
	}
	if subs := subscriptionsOf(t, alice.ID); len(subs) != 1 {
		t.Fatalf("bob removed alice's subscription: %+v", subs)
	}

	// Her own, twice: gone, and the repeat is fine.
	for i := range 2 {
		if r := send(t, s.app, "POST", "/api/push/unsubscribe", off, alice.cookie); r.status != fiber.StatusOK {
			t.Fatalf("unsubscribe %d: %d %s", i, r.status, r.body)
		}
	}
	if subs := subscriptionsOf(t, alice.ID); len(subs) != 0 {
		t.Errorf("still subscribed: %+v", subs)
	}

	wantError(t, send(t, s.app, "POST", "/api/push/unsubscribe", `{}`, alice.cookie), fiber.StatusBadRequest, "invalid_body")
}
