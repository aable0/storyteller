package handlers_test

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"storyteller/internal/push"
	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

// pushRecorder stands in for the push service: it records who would get
// which notification, and sends nothing.
type pushRecorder struct {
	mu   sync.Mutex
	sent []sentPush
}

type sentPush struct {
	userID int64
	msg    push.Message
}

func (r *pushRecorder) Notify(userIDs []int64, msg push.Message) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range userIDs {
		r.sent = append(r.sent, sentPush{id, msg})
	}
}

func (r *pushRecorder) NotifyNow(_ context.Context, userIDs []int64, msg push.Message) (push.Result, error) {
	r.Notify(userIDs, msg)
	return push.Result{Sent: len(userIDs)}, nil
}

// want checks that exactly these notifications went out since the last
// check (in any order), and forgets them.
func (r *pushRecorder) want(t *testing.T, what string, want map[int64]push.Message) {
	t.Helper()
	r.mu.Lock()
	got := r.sent
	r.sent = nil
	r.mu.Unlock()

	describe := func(ps []sentPush) string {
		var lines []string
		for _, p := range ps {
			lines = append(lines, fmt.Sprintf("%d: %+v", p.userID, p.msg))
		}
		sort.Strings(lines)
		return strings.Join(lines, "\n  ")
	}
	var wanted []sentPush
	for id, msg := range want {
		wanted = append(wanted, sentPush{id, msg})
	}
	if describe(got) != describe(wanted) {
		t.Errorf("%s: pushes\n  %s\nwant\n  %s", what, describe(got), describe(wanted))
	}
}

func (r *pushRecorder) none(t *testing.T, what string) {
	t.Helper()
	r.want(t, what, nil)
}

func TestPushesForTurns(t *testing.T) {
	testdb.Setup(t)
	app, rec := newPushApp()
	host, bob, cem := newPlayer(t), newPlayer(t), newPlayer(t)

	story := createStory(t, app, host, `"limitType":"word"`)
	msg := func(kind, name string) push.Message {
		return push.Message{Kind: kind, StoryID: story.ID, Title: "Dragons", Name: name}
	}

	// Alone in the story, the host's turn comes straight back to them:
	// nobody to tell.
	writeTurn(t, app, host, story.ID, 1, "Once")
	rec.none(t, "solo write")

	for _, p := range []player{bob, cem} {
		send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", p.cookie)
	}
	rec.none(t, "joins")

	// Failed actions say nothing.
	wantError(t, writeTurn(t, app, cem, story.ID, 2, "upon"), fiber.StatusForbidden, "not_your_turn")
	rec.none(t, "failed write")

	// The host's turn again (they wrote the first, alone): now Bob is next.
	writeTurn(t, app, host, story.ID, 2, "upon")
	rec.want(t, "host writes", map[int64]push.Message{
		bob.ID: msg(push.YourTurn, ""),
		cem.ID: msg(push.TurnWritten, host.Username),
	})

	writeTurn(t, app, bob, story.ID, 3, "a")
	rec.want(t, "bob writes", map[int64]push.Message{
		cem.ID:  msg(push.YourTurn, ""),
		host.ID: msg(push.TurnWritten, bob.Username),
	})

	// The host skips Cem: Host is next, and is the one who skipped, so
	// only Bob and Cem hear about it.
	send(t, app, "POST", storyPath(story.ID, "/skip"), `{"turn":4}`, host.cookie)
	rec.want(t, "skip to the host", map[int64]push.Message{
		bob.ID: msg(push.TurnPassed, host.Username),
		cem.ID: msg(push.TurnPassed, host.Username),
	})

	// The host skips their own turn: Bob's now.
	send(t, app, "POST", storyPath(story.ID, "/skip"), `{"turn":5}`, host.cookie)
	rec.want(t, "skip own turn", map[int64]push.Message{
		bob.ID: msg(push.YourTurn, ""),
		cem.ID: msg(push.TurnPassed, bob.Username),
	})

	// Removing someone whose turn it isn't changes no turn.
	send(t, app, "POST", storyPath(story.ID, fmt.Sprintf("/members/%d/remove", cem.ID)), `{"block":false}`, host.cookie)
	rec.none(t, "remove a member who isn't the turn holder")
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", cem.cookie)
	rec.none(t, "rejoin")

	// Removing the turn holder (Bob) passes the turn to Cem. Bob is gone
	// and hears nothing.
	send(t, app, "POST", storyPath(story.ID, fmt.Sprintf("/members/%d/remove", bob.ID)), `{"block":false}`, host.cookie)
	rec.want(t, "remove the turn holder", map[int64]push.Message{
		cem.ID: msg(push.YourTurn, ""),
	})

	send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie)
	rec.want(t, "end", map[int64]push.Message{
		cem.ID: msg(push.StoryFinished, ""),
	})
	wantError(t, send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie), fiber.StatusConflict, "story_finished")
	rec.none(t, "end again")
}

func TestPushesForEdits(t *testing.T) {
	testdb.Setup(t)
	app, rec := newPushApp()
	host, bob, cem := newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"chars","limitChars":100`)
	for _, p := range []player{bob, cem} {
		send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", p.cookie)
	}
	writeTurn(t, app, host, story.ID, 1, "one")
	writeTurn(t, app, bob, story.ID, 2, "two")
	rec.sent = nil
	msg := func(kind, name string) push.Message {
		return push.Message{Kind: kind, StoryID: story.ID, Title: "Dragons", Name: name}
	}

	editPart(t, app, bob, story.ID, 2, "two, better")
	rec.want(t, "request", map[int64]push.Message{host.ID: msg(push.EditRequested, bob.Username)})
	r := onlyRequest(t, "host's view", getStory(t, app, host, story.ID))
	decide(t, app, host, story.ID, r.ID, "reject")
	rec.want(t, "reject", map[int64]push.Message{bob.ID: msg(push.EditRejected, "")})

	editPart(t, app, bob, story.ID, 2, "two, maybe")
	rec.want(t, "request to withdraw", map[int64]push.Message{host.ID: msg(push.EditRequested, bob.Username)})
	r = onlyRequest(t, "host's view", getStory(t, app, host, story.ID))
	decide(t, app, bob, story.ID, r.ID, "withdraw")
	rec.none(t, "withdraw")

	editPart(t, app, bob, story.ID, 2, "two, best")
	rec.want(t, "request again", map[int64]push.Message{host.ID: msg(push.EditRequested, bob.Username)})
	r = onlyRequest(t, "host's view", getStory(t, app, host, story.ID))
	wantError(t, decide(t, app, bob, story.ID, r.ID, "approve"), fiber.StatusForbidden, "not_host")
	rec.none(t, "approve by a member")
	decide(t, app, host, story.ID, r.ID, "approve")
	rec.want(t, "approve", map[int64]push.Message{bob.ID: msg(push.EditApproved, "")})

	// The host's own edit applies at once: nobody to ask or tell.
	editPart(t, app, host, story.ID, 1, "one, edited")
	rec.none(t, "host edit")
}

// A blind story's notifications are the same as any other's: the title
// and a name, never text. (push.Message has no field that could hold
// any; this checks nothing else leaks into the fields it has.)
func TestPushesForBlindStory(t *testing.T) {
	testdb.Setup(t)
	app, rec := newPushApp()
	host, bob := newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word","visibility":"blind","blindWindow":1`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", bob.cookie)
	writeTurn(t, app, host, story.ID, 1, "Secret")
	writeTurn(t, app, bob, story.ID, 2, "words")
	rec.sent = nil

	writeTurn(t, app, host, story.ID, 3, "hidden")
	sent := fmt.Sprintf("%+v", rec.sent)
	rec.want(t, "blind write", map[int64]push.Message{
		bob.ID: {Kind: push.YourTurn, StoryID: story.ID, Title: "Dragons"},
	})
	for _, text := range []string{"Secret", "words", "hidden"} {
		if strings.Contains(sent, text) {
			t.Errorf("a push contains %q: %s", text, sent)
		}
	}
}

func TestTestPush(t *testing.T) {
	testdb.Setup(t)
	p := newPlayer(t)

	wantError(t, send(t, newTestApp(), "POST", "/api/push/test", "", p.cookie),
		fiber.StatusServiceUnavailable, "push_unavailable")

	s := pushConfig(t)
	r := send(t, s.app, "POST", "/api/push/test", "", p.cookie)
	if r.status != fiber.StatusOK || !strings.Contains(r.body, `"sent":1`) {
		t.Errorf("got %d %s", r.status, r.body)
	}
	rec := s.pusher
	want := []sentPush{{p.ID, push.Message{Kind: push.Test}}}
	if !reflect.DeepEqual(rec.sent, want) {
		t.Errorf("sent %+v, want %+v", rec.sent, want)
	}
}
