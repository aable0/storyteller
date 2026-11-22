// Package push sends Web Push notifications to the browsers where users
// turned them on (see internal/db/push.go for the subscriptions).
//
// A notification carries no text of its own: only what happened (Kind),
// in which story (its ID and title) and a username, plus the language of
// the browser it goes to. The service worker (client/src/service-worker.ts)
// words it from the app's translations. Message has no field for story
// text, so a notification can't leak a blind story's hidden parts.
package push

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"storyteller/config"
	"storyteller/internal/db"

	"github.com/SherClockHolmes/webpush-go"
)

// The kinds of notification. The service worker has a text for each.
const (
	YourTurn      = "your_turn"      // the turn passed to you
	TurnWritten   = "turn_written"   // Name wrote a turn
	TurnPassed    = "turn_passed"    // a turn was skipped (or its holder removed); it's Name's now
	EditRequested = "edit_requested" // Name asks to edit their part (to the host)
	EditApproved  = "edit_approved"  // the host approved your edit
	EditRejected  = "edit_rejected"  // the host rejected your edit
	StoryFinished = "story_finished" // the host ended the story
	Test          = "test"           // "Send a test notification" on the Settings page
)

// Message is one notification, before it's addressed to a browser.
type Message struct {
	Kind    string
	StoryID int64  // 0 for Test
	Title   string // the story's title
	Name    string // a username, for the kinds that mention one
}

// payload is the JSON the service worker receives.
type payload struct {
	Kind    string `json:"kind"`
	StoryID int64  `json:"storyId,omitempty"`
	Title   string `json:"title,omitempty"`
	Name    string `json:"name,omitempty"`
	Locale  string `json:"locale"`
}

// Payload encodes msg for a browser whose app language is locale.
func Payload(msg Message, locale string) ([]byte, error) {
	return json.Marshal(payload{
		Kind: msg.Kind, StoryID: msg.StoryID, Title: msg.Title, Name: msg.Name, Locale: locale,
	})
}

// Topic groups notifications so that a newer one replaces the older:
// the push service keeps only the latest per topic for a phone that's
// offline, and the service worker uses it as the notification's tag.
// Turn news and edit news are kept apart, so an "edit rejected" can't
// wipe out a "your turn". (Topics are at most 32 URL-safe characters.)
func Topic(msg Message) string {
	switch msg.Kind {
	case EditRequested, EditApproved, EditRejected:
		return "edit-" + strconv.FormatInt(msg.StoryID, 10)
	case Test:
		return "test"
	default:
		return "turn-" + strconv.FormatInt(msg.StoryID, 10)
	}
}

const (
	// ttl is how long a push service keeps a message for a phone that's
	// off. Turns are often days apart, so "your turn" should still
	// arrive after a weekend away.
	ttl = 3 * 24 * time.Hour
	// recordSize is the size the encrypted message is padded to. The
	// library's default (4096) sits right at the push services' limit;
	// a notification here is a couple of hundred bytes.
	recordSize = 2048
	// sendTimeout bounds one Notify: the whole batch of sends.
	sendTimeout = 30 * time.Second
)

// Result counts what happened to the messages of one send.
type Result struct {
	Sent   int `json:"sent"`   // accepted by the push service
	Gone   int `json:"gone"`   // the subscription no longer exists (now deleted)
	Failed int `json:"failed"` // anything else (logged)
}

// Service sends notifications. Its zero value isn't usable; use New.
type Service struct {
	cfg    config.Config
	client *http.Client
	wg     sync.WaitGroup
}

// New makes the service. client may be nil for a default one; tests pass
// their own to reach a fake push service.
func New(cfg config.Config, client *http.Client) *Service {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &Service{cfg: cfg, client: client}
}

// Notify sends msg to every browser of the given users, in the
// background: the request that caused it doesn't wait for the push
// services. Failures are only logged. It does nothing when push is off.
func (s *Service) Notify(userIDs []int64, msg Message) {
	if !s.cfg.PushEnabled() || len(userIDs) == 0 {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		// Not the request's context: that one ends when the handler
		// returns, which is before the sends are done.
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		if _, err := s.NotifyNow(ctx, userIDs, msg); err != nil {
			log.Printf("push %s for story %d: %v", msg.Kind, msg.StoryID, err)
		}
	}()
}

// Wait blocks until every Notify started so far has finished (for tests).
func (s *Service) Wait() {
	s.wg.Wait()
}

// NotifyNow sends msg to every browser of the given users and waits for
// the answers. A subscription the push service says is gone (404, 410)
// is deleted. The error is only for failing to read the subscriptions.
func (s *Service) NotifyNow(ctx context.Context, userIDs []int64, msg Message) (Result, error) {
	var res Result
	if !s.cfg.PushEnabled() || len(userIDs) == 0 {
		return res, nil
	}
	subs, err := db.PushSubscriptionsFor(ctx, userIDs)
	if err != nil {
		return res, err
	}
	for _, sub := range subs {
		status, err := s.send(ctx, sub, msg)
		switch {
		case err != nil:
			res.Failed++
			log.Printf("push %s to %s: %v", msg.Kind, endpointHost(sub.Endpoint), err)
		case status == http.StatusNotFound || status == http.StatusGone:
			res.Gone++
			if err := db.DeleteGonePushSubscription(ctx, sub.Endpoint); err != nil {
				log.Printf("push: %v", err)
			}
		case status < 200 || status > 299:
			res.Failed++
			log.Printf("push %s to %s: status %d", msg.Kind, endpointHost(sub.Endpoint), status)
		default:
			res.Sent++
		}
	}
	return res, nil
}

// send encrypts and posts one message and returns the push service's
// status code.
func (s *Service) send(ctx context.Context, sub db.PushSubscription, msg Message) (int, error) {
	body, err := Payload(msg, sub.Locale)
	if err != nil {
		return 0, err
	}
	urgency := webpush.UrgencyNormal
	if msg.Kind == YourTurn || msg.Kind == Test {
		urgency = webpush.UrgencyHigh
	}
	resp, err := webpush.SendNotificationWithContext(ctx, body,
		&webpush.Subscription{
			Endpoint: sub.Endpoint,
			Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
		},
		&webpush.Options{
			HTTPClient:      s.client,
			Subscriber:      subscriber(s.cfg.VAPIDSubject),
			VAPIDPublicKey:  s.cfg.VAPIDPublicKey,
			VAPIDPrivateKey: s.cfg.VAPIDPrivateKey,
			TTL:             int(ttl.Seconds()),
			Topic:           Topic(msg),
			Urgency:         urgency,
			RecordSize:      recordSize,
		})
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	// Read the answer to the end, so the connection can be reused.
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return 0, fmt.Errorf("read the answer: %w", err)
	}
	return resp.StatusCode, nil
}

// subscriber turns VAPID_SUBJECT into what the library wants: it adds
// "mailto:" itself to anything that isn't an https: URL, so ours must
// go, or the subject would read "mailto:mailto:…" (which Apple rejects).
func subscriber(subject string) string {
	return strings.TrimPrefix(subject, "mailto:")
}

// endpointHost is the push service's host name, for logs. The rest of
// the endpoint identifies the browser, so it isn't logged.
func endpointHost(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "(bad endpoint)"
	}
	return u.Host
}
