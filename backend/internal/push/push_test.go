package push

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"storyteller/config"
	"storyteller/internal/db"
	"storyteller/internal/testdb"

	"github.com/SherClockHolmes/webpush-go"
)

func TestPayload(t *testing.T) {
	b, err := Payload(Message{Kind: TurnWritten, StoryID: 7, Title: "Dragons", Name: "bob"}, "tr")
	if err != nil {
		t.Fatal(err)
	}
	want := `{"kind":"turn_written","storyId":7,"title":"Dragons","name":"bob","locale":"tr"}`
	if string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}
	b, err = Payload(Message{Kind: Test}, "en")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"kind":"test","locale":"en"}` {
		t.Errorf("test payload: %s", b)
	}
}

func TestTopic(t *testing.T) {
	for kind, want := range map[string]string{
		YourTurn: "turn-42", TurnWritten: "turn-42", TurnPassed: "turn-42", StoryFinished: "turn-42",
		EditRequested: "edit-42", EditApproved: "edit-42", EditRejected: "edit-42",
		Test: "test",
	} {
		if got := Topic(Message{Kind: kind, StoryID: 42}); got != want {
			t.Errorf("Topic(%s) = %q, want %q", kind, got, want)
		}
	}
}

func TestSubscriber(t *testing.T) {
	for in, want := range map[string]string{
		"https://teller.example":   "https://teller.example",
		"mailto:owner@example.com": "owner@example.com", // the library adds mailto: back
	} {
		if got := subscriber(in); got != want {
			t.Errorf("subscriber(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPushOff(t *testing.T) {
	// No VAPID keys: nothing is sent, and the database isn't touched (it
	// isn't even connected here).
	s := New(config.Config{}, nil)
	res, err := s.NotifyNow(context.Background(), []int64{1}, Message{Kind: Test})
	if err != nil || res != (Result{}) {
		t.Errorf("got %+v, %v", res, err)
	}
	s.Notify([]int64{1}, Message{Kind: Test})
	s.Wait()
}

// browser is a fake browser's subscription keys: what it gives the
// server, and the private half it decrypts with.
type browser struct {
	key  *ecdh.PrivateKey
	auth []byte
}

func newBrowser(t *testing.T) browser {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	if _, err := rand.Read(auth); err != nil {
		t.Fatal(err)
	}
	return browser{key, auth}
}

func (b browser) subscription(userID int64, endpoint, locale string) db.PushSubscription {
	enc := base64.RawURLEncoding
	return db.PushSubscription{
		UserID: userID, Endpoint: endpoint, Locale: locale,
		P256dh: enc.EncodeToString(b.key.PublicKey().Bytes()), Auth: enc.EncodeToString(b.auth),
	}
}

// decrypt opens an aes128gcm Web Push message (RFC 8291) as the browser
// would.
func (b browser) decrypt(t *testing.T, body []byte) []byte {
	t.Helper()
	if len(body) < 21 {
		t.Fatalf("message too short: %d bytes", len(body))
	}
	salt, keyLen := body[:16], int(body[20])
	serverKey, ciphertext := body[21:21+keyLen], body[21+keyLen:]
	pub, err := ecdh.P256().NewPublicKey(serverKey)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := b.key.ECDH(pub)
	if err != nil {
		t.Fatal(err)
	}
	info := append(append([]byte("WebPush: info\x00"), b.key.PublicKey().Bytes()...), serverKey...)
	ikm, err := hkdf.Key(sha256.New, secret, b.auth, string(info), 32)
	if err != nil {
		t.Fatal(err)
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		t.Fatal(err)
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	// The text, then a 0x02 delimiter, then zero padding.
	plain = bytes.TrimRight(plain, "\x00")
	return bytes.TrimSuffix(plain, []byte{0x02})
}

// jwtSubject reads the "sub" claim of the VAPID token in an
// Authorization header ("vapid t=<jwt>, k=<key>"), without checking it.
func jwtSubject(t *testing.T, header string) string {
	t.Helper()
	token, _, _ := strings.Cut(strings.TrimPrefix(header, "vapid t="), ",")
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("not a JWT: %q", token)
	}
	claims, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Sub string `json:"sub"`
	}
	if err := json.Unmarshal(claims, &v); err != nil {
		t.Fatal(err)
	}
	return v.Sub
}

// received is one request the fake push service got.
type received struct {
	path   string
	header http.Header
	body   []byte
}

func TestNotifyNow(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()

	// The fake push service: /ok accepts, /gone says the subscription
	// no longer exists, /broken fails.
	var mu sync.Mutex
	var got []received
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		mu.Lock()
		got = append(got, received{r.URL.Path, r.Header.Clone(), body})
		mu.Unlock()
		switch {
		case strings.HasPrefix(r.URL.Path, "/ok"):
			w.WriteHeader(http.StatusCreated)
		case strings.HasPrefix(r.URL.Path, "/gone"):
			w.WriteHeader(http.StatusGone)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{VAPIDPublicKey: public, VAPIDPrivateKey: private, VAPIDSubject: "mailto:owner@example.com"}
	s := New(cfg, server.Client())

	newUser := func() int64 {
		name := testdb.UniqueUsername()
		u, err := db.CreateUser(ctx, name, name+"@example.com", "x")
		if err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	alice, bob, cem := newUser(), newUser(), newUser()
	phone, laptop, old, other := newBrowser(t), newBrowser(t), newBrowser(t), newBrowser(t)
	unique := testdb.UniqueName("")
	subs := []db.PushSubscription{
		phone.subscription(alice, server.URL+"/ok/phone"+unique, "tr"),
		laptop.subscription(alice, server.URL+"/ok/laptop"+unique, "en"),
		old.subscription(alice, server.URL+"/gone/"+unique, "en"),
		other.subscription(bob, server.URL+"/broken/"+unique, "en"),
	}
	for _, sub := range subs {
		if err := db.SavePushSubscription(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}

	msg := Message{Kind: YourTurn, StoryID: 42, Title: "Dragons"}
	res, err := s.NotifyNow(ctx, []int64{alice, bob, cem}, msg)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Result{Sent: 2, Gone: 1, Failed: 1}); res != want {
		t.Errorf("result %+v, want %+v", res, want)
	}

	// The gone subscription was deleted; the others stay.
	left, err := db.PushSubscriptionsFor(ctx, []int64{alice, bob})
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 3 {
		t.Errorf("%d subscriptions left, want 3: %+v", len(left), left)
	}
	for _, sub := range left {
		if strings.Contains(sub.Endpoint, "/gone/") {
			t.Errorf("the gone subscription is still there")
		}
	}

	if len(got) != 4 {
		t.Fatalf("the push service got %d requests, want 4", len(got))
	}
	for _, r := range got {
		h := r.header
		if !strings.HasPrefix(h.Get("Authorization"), "vapid t=") || !strings.HasSuffix(h.Get("Authorization"), ", k="+public) {
			t.Errorf("%s: Authorization %q", r.path, h.Get("Authorization"))
		}
		if sub := jwtSubject(t, h.Get("Authorization")); sub != "mailto:owner@example.com" {
			t.Errorf("%s: the VAPID subject is %q", r.path, sub)
		}
		for name, want := range map[string]string{
			"Content-Encoding": "aes128gcm", "TTL": "259200", "Topic": "turn-42", "Urgency": "high",
		} {
			if h.Get(name) != want {
				t.Errorf("%s: %s = %q, want %q", r.path, name, h.Get(name), want)
			}
		}
	}

	// Each browser can decrypt its own message, in its own language.
	for _, r := range got {
		var b browser
		var locale string
		switch {
		case strings.HasPrefix(r.path, "/ok/phone"):
			b, locale = phone, "tr"
		case strings.HasPrefix(r.path, "/ok/laptop"):
			b, locale = laptop, "en"
		default:
			continue
		}
		var p payload
		if err := json.Unmarshal(b.decrypt(t, r.body), &p); err != nil {
			t.Fatalf("%s: %v", r.path, err)
		}
		want := payload{Kind: YourTurn, StoryID: 42, Title: "Dragons", Locale: locale}
		if p != want {
			t.Errorf("%s: payload %+v, want %+v", r.path, p, want)
		}
	}

	// Notify does the same in the background; Wait waits for it.
	mu.Lock()
	got = nil
	mu.Unlock()
	s.Notify([]int64{alice}, Message{Kind: EditRejected, StoryID: 42, Title: "Dragons"})
	s.Wait()
	if len(got) != 2 {
		t.Fatalf("Notify: the push service got %d requests, want 2", len(got))
	}
	for _, r := range got {
		if r.header.Get("Topic") != "edit-42" || r.header.Get("Urgency") != "normal" {
			t.Errorf("Notify: Topic %q, Urgency %q", r.header.Get("Topic"), r.header.Get("Urgency"))
		}
	}
}
