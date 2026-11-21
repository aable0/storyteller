package handlers_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

// wantText checks a raw response body: every `shown` text is in it and
// no `hidden` text is. Checking the raw body (not the decoded story)
// also catches hidden text that would leak through any other field.
func wantText(t *testing.T, what string, r result, hidden, shown []string) {
	t.Helper()
	if r.status >= 300 {
		t.Fatalf("%s: got %d %s", what, r.status, r.body)
	}
	for _, text := range hidden {
		if strings.Contains(r.body, text) {
			t.Errorf("%s: hidden text %q leaked in %s", what, text, r.body)
		}
	}
	for _, text := range shown {
		if !strings.Contains(r.body, text) {
			t.Errorf("%s: want %q in %s", what, text, r.body)
		}
	}
}

// In an active blind story, hidden text must never leave the API, from
// any endpoint that answers with the story. Once it's finished, the
// whole story shows.
func TestBlindStoryNeverSendsHiddenText(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, bob, cem, dan := newPlayer(t), newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"chars","limitChars":100,"visibility":"blind","blindWindow":2`)
	for _, p := range []player{bob, cem} {
		send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", p.cookie)
	}
	// Unique texts, none a part of another, so a substring check can't
	// mistake one for another.
	apple, banana, cherry, damson, elder := "mk-apple", "mk-banana", "mk-cherry", "mk-damson", "mk-elder"
	skip := func(turn int) result {
		return send(t, app, "POST", storyPath(story.ID, "/skip"), fmt.Sprintf(`{"turn":%d}`, turn), host.cookie)
	}

	wantText(t, "write 1", writeTurn(t, app, host, story.ID, 1, apple), nil, []string{apple})
	wantText(t, "write 2", writeTurn(t, app, bob, story.ID, 2, banana), nil, []string{banana})
	wantText(t, "skip 3", skip(3), nil, []string{apple, banana})
	// Writing answers with only the writer's own text.
	wantText(t, "write 4", writeTurn(t, app, host, story.ID, 4, cherry), []string{apple, banana}, []string{cherry})
	wantText(t, "write 5", writeTurn(t, app, bob, story.ID, 5, damson), []string{apple, banana, cherry}, []string{damson})

	// Now apple and banana are out of the window, for everyone.
	for _, p := range []player{host, bob, cem} {
		r := send(t, app, "GET", storyPath(story.ID, ""), "", p.cookie)
		wantText(t, "get as "+p.Username, r, []string{apple, banana}, []string{cherry, damson})
		if got := decodeStory(t, r.body); got.HiddenCount != 2 || got.Visibility != "blind" {
			t.Errorf("as %s: hiddenCount %d, visibility %q; want 2, blind", p.Username, got.HiddenCount, got.Visibility)
		}
	}
	// So for someone who joins now.
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", dan.cookie)
	wantText(t, "get as newcomer", send(t, app, "GET", storyPath(story.ID, ""), "", dan.cookie),
		[]string{apple, banana}, []string{cherry, damson})

	// The host's actions answer with the story, filtered the same way.
	// Turn 6 is Cem's again; turn 7 is the newcomer's.
	wantText(t, "skip 6", skip(6), []string{apple, banana}, []string{cherry, damson})
	wantText(t, "write 7", writeTurn(t, app, dan, story.ID, 7, elder), []string{apple, banana, cherry, damson}, []string{elder})
	r := send(t, app, "POST", storyPath(story.ID, fmt.Sprintf("/members/%d/remove", bob.ID)), `{"block":false}`, host.cookie)
	wantText(t, "remove", r, []string{apple, banana, cherry}, []string{damson, elder})

	// Finished: everything shows, to members and on the public link.
	all := []string{apple, banana, cherry, damson, elder}
	wantText(t, "end", send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie), nil, all)
	r = send(t, app, "GET", storyPath(story.ID, ""), "", cem.cookie)
	wantText(t, "library", r, nil, all)
	if got := decodeStory(t, r.body); got.HiddenCount != 0 {
		t.Errorf("finished: hiddenCount %d, want 0", got.HiddenCount)
	}
	r = send(t, app, "POST", storyPath(story.ID, "/share"), "", cem.cookie)
	if r.status != fiber.StatusOK {
		t.Fatalf("share: %d %s", r.status, r.body)
	}
	var shared struct {
		ShareToken string `json:"shareToken"`
	}
	if err := json.Unmarshal([]byte(r.body), &shared); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
	wantText(t, "shared", send(t, app, "GET", "/api/shared/"+shared.ShareToken, "", ""), nil, all)
}
