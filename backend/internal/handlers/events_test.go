package handlers_test

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"storyteller/internal/live"
	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

// listener holds a live-update subscription for each of some players.
// Handlers publish before they answer, so once a request has returned,
// its events are already waiting: no need to wait for them.
type listener struct {
	t       *testing.T
	players []player
	events  map[int64]<-chan live.Event
}

// listen subscribes the players to the hub, as if each had a tab open.
func listen(t *testing.T, hub *live.Hub, players ...player) *listener {
	t.Helper()
	l := &listener{t: t, players: players, events: map[int64]<-chan live.Event{}}
	for _, p := range players {
		ch, unsubscribe := hub.Subscribe(p.ID)
		t.Cleanup(unsubscribe)
		l.events[p.ID] = ch
	}
	return l
}

// want checks that exactly the `to` players got exactly one event, ev,
// since the last check, and every other listening player got nothing.
// With no `to`, it checks that nobody got anything.
func (l *listener) want(what string, ev live.Event, to ...player) {
	l.t.Helper()
	for _, p := range l.players {
		var got []live.Event
		for len(l.events[p.ID]) > 0 {
			got = append(got, <-l.events[p.ID])
		}
		wanted := false
		for _, r := range to {
			wanted = wanted || r.ID == p.ID
		}
		switch {
		case wanted && (len(got) != 1 || got[0] != ev):
			l.t.Errorf("%s: %s got %+v, want only %+v", what, p.Username, got, ev)
		case !wanted && len(got) > 0:
			l.t.Errorf("%s: %s got %+v, want nothing", what, p.Username, got)
		}
	}
}

// none checks that nobody got an event since the last check.
func (l *listener) none(what string) {
	l.t.Helper()
	l.want(what, live.Event{})
}

func TestEventsNeedLogin(t *testing.T) {
	app := newTestApp() // no database needed: RequireAuth answers first
	// Only the refused request can go through send: app.Test would wait
	// forever for an open stream to end.
	wantError(t, send(t, app, "GET", "/api/events", "", ""), fiber.StatusUnauthorized, "unauthenticated")
}

func TestEventsForTurnsAndMembers(t *testing.T) {
	testdb.Setup(t)
	app, hub := newLiveApp()
	host, friend, stranger := newPlayer(t), newPlayer(t), newPlayer(t)
	l := listen(t, hub, host, friend, stranger)

	story := createStory(t, app, host, `"limitType":"word"`)
	l.none("create")
	ev := func(kind string) live.Event { return live.Event{StoryID: story.ID, Kind: kind} }
	joinPath := "/api/invites/" + story.InviteToken + "/join"

	send(t, app, "POST", joinPath, "", friend.cookie)
	// The joiner too: their other tabs (the dashboard) should show it.
	l.want("join", ev(live.MemberJoined), host, friend)
	send(t, app, "POST", joinPath, "", friend.cookie)
	l.none("join again")

	// Failed actions say nothing.
	wantError(t, writeTurn(t, app, friend, story.ID, 1, "Once"), fiber.StatusForbidden, "not_your_turn")
	wantError(t, writeTurn(t, app, host, story.ID, 1, "Once upon"), fiber.StatusBadRequest, "contribution_not_one_word")
	l.none("failed writes")

	writeTurn(t, app, host, story.ID, 1, "Once")
	l.want("write", ev(live.TurnWritten), host, friend)
	wantError(t, writeTurn(t, app, host, story.ID, 1, "Once"), fiber.StatusConflict, "turn_taken")
	l.none("turn taken")

	wantError(t, send(t, app, "POST", storyPath(story.ID, "/skip"), `{"turn":2}`, friend.cookie),
		fiber.StatusForbidden, "not_host")
	l.none("skip by a member")
	send(t, app, "POST", storyPath(story.ID, "/skip"), `{"turn":2}`, host.cookie)
	l.want("skip", ev(live.TurnSkipped), host, friend)

	// The removed member hears it, so their open page finds out.
	send(t, app, "POST", storyPath(story.ID, fmt.Sprintf("/members/%d/remove", friend.ID)), `{"block":false}`, host.cookie)
	l.want("remove", ev(live.MemberRemoved), host, friend)
	// After that, they hear nothing more from this story.
	writeTurn(t, app, host, story.ID, 3, "upon")
	l.want("write after removal", ev(live.TurnWritten), host)

	send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie)
	l.want("end", ev(live.StoryFinished), host)
	wantError(t, send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie), fiber.StatusConflict, "story_finished")
	l.none("end again")
}

func TestEventsForEdits(t *testing.T) {
	testdb.Setup(t)
	app, hub := newLiveApp()
	host, bob, cem := newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"chars","limitChars":100`)
	for _, p := range []player{bob, cem} {
		send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", p.cookie)
	}
	writeTurn(t, app, host, story.ID, 1, "one")
	writeTurn(t, app, bob, story.ID, 2, "two")
	l := listen(t, hub, host, bob, cem)
	ev := func(kind string) live.Event { return live.Event{StoryID: story.ID, Kind: kind} }

	// A request only concerns the host and the requester: Cem's page
	// wouldn't change.
	editPart(t, app, bob, story.ID, 2, "two, better")
	l.want("request", ev(live.EditRequested), host, bob)
	r := onlyRequest(t, "host's view", getStory(t, app, host, story.ID))
	decide(t, app, host, story.ID, r.ID, "reject")
	l.want("reject", ev(live.EditRejected), host, bob)

	editPart(t, app, bob, story.ID, 2, "two, maybe")
	l.want("request to withdraw", ev(live.EditRequested), host, bob)
	r = onlyRequest(t, "host's view", getStory(t, app, host, story.ID))
	decide(t, app, bob, story.ID, r.ID, "withdraw")
	l.want("withdraw", ev(live.EditWithdrawn), host, bob)

	editPart(t, app, bob, story.ID, 2, "two, best")
	l.want("request again", ev(live.EditRequested), host, bob)
	r = onlyRequest(t, "host's view", getStory(t, app, host, story.ID))
	wantError(t, decide(t, app, bob, story.ID, r.ID, "approve"), fiber.StatusForbidden, "not_host")
	l.none("approve by a member")
	decide(t, app, host, story.ID, r.ID, "approve")
	// The text changed, so everyone's page does.
	l.want("approve", ev(live.EditApplied), host, bob, cem)
	wantError(t, decide(t, app, host, story.ID, r.ID, "approve"), fiber.StatusNotFound, "edit_request_not_found")
	l.none("approve again")

	editPart(t, app, host, story.ID, 1, "one, edited")
	l.want("host edit", ev(live.EditApplied), host, bob, cem)
	wantError(t, editPart(t, app, host, story.ID, 1, "one, edited"), fiber.StatusBadRequest, "edit_unchanged")
	wantError(t, editPart(t, app, cem, story.ID, 1, "mine now"), fiber.StatusForbidden, "not_your_contribution")
	l.none("failed edits")
}

// The stream itself, over a real connection: app.Test can't read a
// response that never ends.
func TestEventStream(t *testing.T) {
	testdb.Setup(t)
	app, hub := newLiveApp()
	// Short, so the server soon notices the client leaving and the
	// shutdown below doesn't wait on the stream.
	hub.Heartbeat = 20 * time.Millisecond

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	served := make(chan error, 1)
	go func() { served <- app.Listener(ln) }()
	t.Cleanup(func() {
		if err := app.ShutdownWithTimeout(2 * time.Second); err != nil {
			t.Errorf("shutdown: %v", err)
		}
		if err := <-served; err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("serve: %v", err)
		}
	})

	host, friend := newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"chars","limitChars":100,"visibility":"blind","blindWindow":1`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", friend.cookie)

	req, err := http.NewRequest("GET", "http://"+ln.Addr().String()+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: "jwt", Value: friend.cookie})
	// The client is on another origin in development.
	req.Header.Set("Origin", "http://localhost:5173")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	defer func() {
		if closed {
			return
		}
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close stream: %v", err)
		}
	}()

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status %d, want 200", resp.StatusCode)
	}
	for header, want := range map[string]string{
		"Content-Type":                     "text/event-stream",
		"Cache-Control":                    "no-cache",
		"X-Accel-Buffering":                "no",
		"Access-Control-Allow-Origin":      "http://localhost:5173",
		"Access-Control-Allow-Credentials": "true",
	} {
		if got := resp.Header.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}

	stream := bufio.NewReader(resp.Body)
	// readBlock returns one SSE block (lines up to the empty one),
	// skipping heartbeats.
	readBlock := func() string {
		t.Helper()
		for {
			var b strings.Builder
			for {
				line, err := stream.ReadString('\n')
				if err != nil {
					t.Fatalf("read stream: %v (so far %q)", err, b.String())
				}
				if line == "\n" {
					break
				}
				b.WriteString(line)
			}
			if b.String() != ": ping\n" {
				return b.String()
			}
		}
	}

	if got, want := readBlock(), "retry: 5000\n: connected\n"; got != want {
		t.Errorf("first block = %q, want %q", got, want)
	}
	// Reading "connected" means the stream is subscribed, so this turn's
	// event must arrive. It names the story and nothing else: no text,
	// in a blind story or any other.
	writeTurn(t, app, host, story.ID, 1, "mk-secret")
	want := fmt.Sprintf(`data: {"storyId":%d,"kind":"turn_written"}`+"\n", story.ID)
	if got := readBlock(); got != want {
		t.Errorf("event = %q, want %q", got, want)
	}

	// The tab goes away (hidden, closed): the server notices at its next
	// write (a heartbeat here) and drops the subscription, so streams
	// don't pile up as tabs come and go.
	if n := hub.Streams(friend.ID); n != 1 {
		t.Fatalf("open streams before closing = %d, want 1", n)
	}
	closed = true
	if err := resp.Body.Close(); err != nil {
		t.Fatalf("close stream: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for hub.Streams(friend.ID) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("the server kept the stream after the client closed it")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
