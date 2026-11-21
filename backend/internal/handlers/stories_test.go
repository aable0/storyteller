package handlers_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"storyteller/internal/db"
	"storyteller/internal/handlers"
	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

// storyJSON is the "story" object in API responses (the parts the
// tests look at).
type storyJSON struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Status      string  `json:"status"`
	LimitType   string  `json:"limitType"`
	LimitChars  *int    `json:"limitChars"`
	Visibility  string  `json:"visibility"`
	BlindWindow *int    `json:"blindWindow"`
	HiddenCount int     `json:"hiddenCount"`
	Host        userRef `json:"host"`
	InviteToken string  `json:"inviteToken"`
	Members     []struct {
		userRef
		Position int `json:"position"`
	} `json:"members"`
	Contributions []struct {
		Turn   int     `json:"turn"`
		Author userRef `json:"author"`
		Text   string  `json:"text"`
	} `json:"contributions"`
	CurrentTurn *struct {
		Number int   `json:"number"`
		UserID int64 `json:"userId"`
	} `json:"currentTurn"`
}

type userRef struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func decodeStory(t *testing.T, body string) storyJSON {
	t.Helper()
	var v struct {
		Story *storyJSON `json:"story"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	if v.Story == nil {
		t.Fatalf("no story in %s", body)
	}
	return *v.Story
}

// player is a test user with a login cookie.
type player struct {
	db.User
	cookie string
}

func newPlayer(t *testing.T) player {
	t.Helper()
	u := createUser(t, testdb.UniqueUsername(), "whatever-password")
	token, err := handlers.CreateToken(testSecret, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	return player{u, token}
}

// createStory makes p host a story with the given limit JSON fields,
// e.g. `"limitType":"word"`.
func createStory(t *testing.T, app *fiber.App, p player, limit string) storyJSON {
	t.Helper()
	r := send(t, app, "POST", "/api/stories", `{"title":"Dragons",`+limit+`}`, p.cookie)
	if r.status != fiber.StatusCreated {
		t.Fatalf("create story: %d %s", r.status, r.body)
	}
	return decodeStory(t, r.body)
}

func storyPath(id int64, rest string) string {
	return fmt.Sprintf("/api/stories/%d%s", id, rest)
}

func TestStoryRoutesNeedLogin(t *testing.T) {
	app := newTestApp() // no database needed: RequireAuth answers first
	for _, route := range []struct{ method, path string }{
		{"POST", "/api/stories"},
		{"GET", "/api/stories"},
		{"GET", "/api/stories/1"},
		{"POST", "/api/stories/1/contributions"},
		{"POST", "/api/stories/1/end"},
		{"POST", "/api/stories/1/skip"},
		{"POST", "/api/stories/1/members/2/remove"},
		{"POST", "/api/stories/1/share"},
		{"GET", "/api/stories/1/pdf"},
		{"POST", "/api/stories/1/contributions/1/edit"},
		{"POST", "/api/stories/1/edit-requests/1/approve"},
		{"POST", "/api/stories/1/edit-requests/1/reject"},
		{"POST", "/api/invites/abc/join"},
	} {
		r := send(t, app, route.method, route.path, "", "")
		if r.status != fiber.StatusUnauthorized {
			t.Errorf("%s %s: got %d %s, want 401", route.method, route.path, r.status, r.body)
		}
	}
}

func TestCreateAndGetStory(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host := newPlayer(t)

	created := createStory(t, app, host, `"limitType":"chars","limitChars":50`)
	if created.Title != "Dragons" || created.Status != "active" || created.LimitType != "chars" ||
		created.LimitChars == nil || *created.LimitChars != 50 || created.Host.ID != host.ID ||
		created.Visibility != "full" || created.BlindWindow != nil {
		t.Errorf("unexpected story %+v", created)
	}
	if len(created.InviteToken) != 22 {
		t.Errorf("host should see a 22-character invite token, got %q", created.InviteToken)
	}
	if len(created.Members) != 1 || created.Members[0].ID != host.ID {
		t.Errorf("members = %+v, want only the host", created.Members)
	}
	if created.CurrentTurn == nil || created.CurrentTurn.Number != 1 || created.CurrentTurn.UserID != host.ID {
		t.Errorf("currentTurn = %+v, want turn 1 for the host", created.CurrentTurn)
	}

	r := send(t, app, "GET", storyPath(created.ID, ""), "", host.cookie)
	if r.status != fiber.StatusOK {
		t.Fatalf("get story: %d %s", r.status, r.body)
	}
	if got := decodeStory(t, r.body); got.ID != created.ID || got.InviteToken != created.InviteToken {
		t.Errorf("got %+v, want the created story", got)
	}
	// Empty lists are [], not null, so the client can loop over them.
	if !strings.Contains(r.body, `"contributions":[]`) {
		t.Errorf("want an empty contributions list in %s", r.body)
	}

	r = send(t, app, "GET", "/api/stories", "", host.cookie)
	if r.status != fiber.StatusOK || !strings.Contains(r.body, fmt.Sprintf(`"id":%d`, created.ID)) {
		t.Errorf("list: got %d %s, want the new story in it", r.status, r.body)
	}
	// The list says whose turn it is, for the dashboard's badges.
	holder := fmt.Sprintf(`"turnHolder":{"id":%d,"username":%q}`, host.ID, host.Username)
	if !strings.Contains(r.body, holder) {
		t.Errorf("list: want %s in %s", holder, r.body)
	}
	// And its members and size, for the dashboard's rows. An active
	// story has no byline or opening in the list.
	members := fmt.Sprintf(`"members":[{"id":%d,"username":%q}],"partCount":0,"lastActivityAt":`, host.ID, host.Username)
	if !strings.Contains(r.body, members) {
		t.Errorf("list: want %s in %s", members, r.body)
	}
	if strings.Contains(r.body, `"opening"`) || strings.Contains(r.body, `"authors"`) {
		t.Errorf("list: an active story has no opening or authors: %s", r.body)
	}
}

func TestCreateStoryValidation(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host := newPlayer(t)

	for _, tt := range []struct{ body, code string }{
		{`{"title":"","limitType":"word"}`, "invalid_title"},
		{`{"title":"x","limitType":"chars","limitChars":5}`, "invalid_limit"},
		{`{"title":"x","limitType":"poem"}`, "invalid_limit"},
		{`{"title":"x","limitType":"chars","limitChars":"many"}`, "invalid_body"},
		{`{"title":"x","limitType":"word","visibility":"blind"}`, "invalid_visibility"},
		{`{"title":"x","limitType":"word","visibility":"blind","blindWindow":11}`, "invalid_visibility"},
		{`{"title":"x","limitType":"word","visibility":"full","blindWindow":3}`, "invalid_visibility"},
		{`{"title":"x","limitType":"word","visibility":"secret"}`, "invalid_visibility"},
	} {
		r := send(t, app, "POST", "/api/stories", tt.body, host.cookie)
		wantError(t, r, fiber.StatusBadRequest, tt.code)
	}
}

func TestCreateBlindStory(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host := newPlayer(t)

	created := createStory(t, app, host, `"limitType":"word","visibility":"blind","blindWindow":3`)
	if created.Visibility != "blind" || created.BlindWindow == nil || *created.BlindWindow != 3 {
		t.Errorf("got visibility %q, window %v; want blind, 3", created.Visibility, created.BlindWindow)
	}
}

func TestGetStoryNotFound(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, stranger := newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word"`)

	// A non-member gets the same answer as for a story that doesn't exist.
	for _, path := range []string{storyPath(story.ID, ""), "/api/stories/999999999", "/api/stories/abc", "/api/stories/-1"} {
		r := send(t, app, "GET", path, "", stranger.cookie)
		wantError(t, r, fiber.StatusNotFound, "story_not_found")
	}

	r := send(t, app, "GET", "/api/stories", "", stranger.cookie)
	if r.status != fiber.StatusOK || !strings.Contains(r.body, `"stories":[]`) {
		t.Errorf("stranger's list: got %d %s, want an empty list", r.status, r.body)
	}
}

func TestJoinStory(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, friend := newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word"`)
	joinPath := "/api/invites/" + story.InviteToken + "/join"

	r := send(t, app, "POST", joinPath, "", "")
	wantError(t, r, fiber.StatusUnauthorized, "unauthenticated")

	r = send(t, app, "POST", joinPath, "", friend.cookie)
	want := fmt.Sprintf(`"storyId":%d`, story.ID)
	if r.status != fiber.StatusOK || !strings.Contains(r.body, want) || !strings.Contains(r.body, `"alreadyMember":false`) {
		t.Fatalf("join: got %d %s", r.status, r.body)
	}
	r = send(t, app, "POST", joinPath, "", friend.cookie)
	if r.status != fiber.StatusOK || !strings.Contains(r.body, `"alreadyMember":true`) {
		t.Errorf("join again: got %d %s, want alreadyMember true", r.status, r.body)
	}

	// The friend is now a member, but only the host sees the invite token.
	r = send(t, app, "GET", storyPath(story.ID, ""), "", friend.cookie)
	got := decodeStory(t, r.body)
	if len(got.Members) != 2 || got.Members[1].ID != friend.ID {
		t.Errorf("members = %+v, want the friend second", got.Members)
	}
	if strings.Contains(r.body, "inviteToken") {
		t.Errorf("a non-host member got the invite token: %s", r.body)
	}

	r = send(t, app, "POST", "/api/invites/no-such-token/join", "", friend.cookie)
	wantError(t, r, fiber.StatusNotFound, "invite_not_found")
}

// writeTurn sends a contribution and returns the response.
func writeTurn(t *testing.T, app *fiber.App, p player, storyID int64, turn int, text string) result {
	t.Helper()
	body, err := json.Marshal(map[string]any{"turn": turn, "text": text})
	if err != nil {
		t.Fatal(err)
	}
	return send(t, app, "POST", storyPath(storyID, "/contributions"), string(body), p.cookie)
}

func TestTakingTurns(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, friend, stranger := newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word"`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", friend.cookie)

	// Out of turn: it's the host's turn first. Being out of turn is
	// reported before anything wrong with the text.
	wantError(t, writeTurn(t, app, friend, story.ID, 1, "Once"), fiber.StatusForbidden, "not_your_turn")
	wantError(t, writeTurn(t, app, friend, story.ID, 1, "Once upon"), fiber.StatusForbidden, "not_your_turn")
	// Not a member.
	wantError(t, writeTurn(t, app, stranger, story.ID, 1, "Once"), fiber.StatusNotFound, "story_not_found")
	// Breaking the limit.
	wantError(t, writeTurn(t, app, host, story.ID, 1, "Once upon"), fiber.StatusBadRequest, "contribution_not_one_word")
	wantError(t, writeTurn(t, app, host, story.ID, 1, "   "), fiber.StatusBadRequest, "contribution_empty")
	// No turn number.
	wantError(t, send(t, app, "POST", storyPath(story.ID, "/contributions"), `{"text":"Once"}`, host.cookie),
		fiber.StatusBadRequest, "invalid_body")

	r := writeTurn(t, app, host, story.ID, 1, " Once ")
	if r.status != fiber.StatusCreated || !strings.Contains(r.body, `"text":"Once"`) {
		t.Fatalf("host's turn: got %d %s", r.status, r.body)
	}
	// Sending turn 1 again is caught, even by the right person.
	wantError(t, writeTurn(t, app, host, story.ID, 1, "Once"), fiber.StatusConflict, "turn_taken")
	wantError(t, writeTurn(t, app, host, story.ID, 1, "Once more"), fiber.StatusConflict, "turn_taken")
	wantError(t, writeTurn(t, app, host, story.ID, 2, "upon"), fiber.StatusForbidden, "not_your_turn")

	r = writeTurn(t, app, friend, story.ID, 2, "upon")
	if r.status != fiber.StatusCreated {
		t.Fatalf("friend's turn: got %d %s", r.status, r.body)
	}

	got := decodeStory(t, send(t, app, "GET", storyPath(story.ID, ""), "", host.cookie).body)
	if len(got.Contributions) != 2 || got.Contributions[0].Text != "Once" || got.Contributions[1].Author.ID != friend.ID {
		t.Errorf("contributions = %+v", got.Contributions)
	}
	if got.CurrentTurn == nil || got.CurrentTurn.Number != 3 || got.CurrentTurn.UserID != host.ID {
		t.Errorf("currentTurn = %+v, want turn 3 for the host", got.CurrentTurn)
	}
}

func TestCharacterLimitIsEnforced(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host := newPlayer(t)
	story := createStory(t, app, host, `"limitType":"chars","limitChars":10`)

	wantError(t, writeTurn(t, app, host, story.ID, 1, strings.Repeat("ş", 11)), fiber.StatusBadRequest, "contribution_too_long")
	if r := writeTurn(t, app, host, story.ID, 1, strings.Repeat("ş", 10)); r.status != fiber.StatusCreated {
		t.Errorf("10 characters: got %d %s, want 201", r.status, r.body)
	}
}

func TestEndStory(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, friend, stranger, late := newPlayer(t), newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"sentence"`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", friend.cookie)
	endPath := storyPath(story.ID, "/end")

	wantError(t, send(t, app, "POST", endPath, "", friend.cookie), fiber.StatusForbidden, "not_host")
	wantError(t, send(t, app, "POST", endPath, "", stranger.cookie), fiber.StatusNotFound, "story_not_found")

	r := send(t, app, "POST", endPath, "", host.cookie)
	if r.status != fiber.StatusOK {
		t.Fatalf("host ends: got %d %s", r.status, r.body)
	}
	if got := decodeStory(t, r.body); got.Status != "finished" || got.CurrentTurn != nil {
		t.Errorf("after ending: status %q, currentTurn %+v; want finished, null", got.Status, got.CurrentTurn)
	}
	// A finished story's invite token is no use any more, so even the
	// host doesn't get it.
	if strings.Contains(r.body, "inviteToken") {
		t.Errorf("finished story still has an invite token: %s", r.body)
	}

	wantError(t, send(t, app, "POST", endPath, "", host.cookie), fiber.StatusConflict, "story_finished")
	wantError(t, writeTurn(t, app, host, story.ID, 1, "One more."), fiber.StatusConflict, "story_finished")
	// Even with text that breaks the limit (a line break in a sentence).
	wantError(t, writeTurn(t, app, host, story.ID, 1, "One\nmore."), fiber.StatusConflict, "story_finished")
	wantError(t, send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", late.cookie),
		fiber.StatusConflict, "story_finished")
}

func TestSkipTurn(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, friend, stranger := newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word"`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", friend.cookie)
	writeTurn(t, app, host, story.ID, 1, "Once")
	skipPath := storyPath(story.ID, "/skip")

	wantError(t, send(t, app, "POST", skipPath, `{"turn":2}`, friend.cookie), fiber.StatusForbidden, "not_host")
	wantError(t, send(t, app, "POST", skipPath, `{"turn":2}`, stranger.cookie), fiber.StatusNotFound, "story_not_found")
	wantError(t, send(t, app, "POST", skipPath, `{}`, host.cookie), fiber.StatusBadRequest, "invalid_body")
	wantError(t, send(t, app, "POST", skipPath, `{"turn":1}`, host.cookie), fiber.StatusConflict, "turn_taken")

	r := send(t, app, "POST", skipPath, `{"turn":2}`, host.cookie)
	if r.status != fiber.StatusOK {
		t.Fatalf("host skips the friend: got %d %s", r.status, r.body)
	}
	got := decodeStory(t, r.body)
	if got.CurrentTurn == nil || got.CurrentTurn.Number != 3 || got.CurrentTurn.UserID != host.ID {
		t.Errorf("currentTurn = %+v, want turn 3 for the host", got.CurrentTurn)
	}
	// The skip isn't shown as a contribution.
	if len(got.Contributions) != 1 {
		t.Errorf("contributions = %+v, want only turn 1", got.Contributions)
	}
	// The friend's page was still on turn 2.
	wantError(t, writeTurn(t, app, friend, story.ID, 2, "upon"), fiber.StatusConflict, "turn_taken")

	send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie)
	wantError(t, send(t, app, "POST", skipPath, `{"turn":3}`, host.cookie), fiber.StatusConflict, "story_finished")
}

func TestRemoveMember(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, friend, other, stranger := newPlayer(t), newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word"`)
	joinPath := "/api/invites/" + story.InviteToken + "/join"
	send(t, app, "POST", joinPath, "", friend.cookie)
	send(t, app, "POST", joinPath, "", other.cookie)
	writeTurn(t, app, host, story.ID, 1, "Once")
	removePath := func(p player) string { return storyPath(story.ID, fmt.Sprintf("/members/%d/remove", p.ID)) }

	wantError(t, send(t, app, "POST", removePath(other), `{"block":false}`, friend.cookie), fiber.StatusForbidden, "not_host")
	wantError(t, send(t, app, "POST", removePath(other), `{"block":false}`, stranger.cookie), fiber.StatusNotFound, "story_not_found")
	wantError(t, send(t, app, "POST", removePath(host), `{"block":false}`, host.cookie), fiber.StatusBadRequest, "cannot_remove_host")
	wantError(t, send(t, app, "POST", removePath(stranger), `{"block":false}`, host.cookie), fiber.StatusNotFound, "member_not_found")
	wantError(t, send(t, app, "POST", storyPath(story.ID, "/members/abc/remove"), `{"block":false}`, host.cookie),
		fiber.StatusNotFound, "member_not_found")
	// The choice must be explicit.
	wantError(t, send(t, app, "POST", removePath(friend), `{}`, host.cookie), fiber.StatusBadRequest, "invalid_body")

	// The friend has turn 2. Removed (and blocked), the turn passes on.
	r := send(t, app, "POST", removePath(friend), `{"block":true}`, host.cookie)
	if r.status != fiber.StatusOK {
		t.Fatalf("remove the friend: got %d %s", r.status, r.body)
	}
	got := decodeStory(t, r.body)
	if len(got.Members) != 2 || got.CurrentTurn == nil || got.CurrentTurn.UserID != other.ID {
		t.Errorf("after removing: members %+v, currentTurn %+v; want 2 members and the other's turn",
			got.Members, got.CurrentTurn)
	}

	// The friend's pages answer as if they'd never been a member.
	wantError(t, send(t, app, "GET", storyPath(story.ID, ""), "", friend.cookie), fiber.StatusNotFound, "story_not_found")
	wantError(t, writeTurn(t, app, friend, story.ID, 2, "upon"), fiber.StatusNotFound, "story_not_found")
	if r := send(t, app, "GET", "/api/stories", "", friend.cookie); strings.Contains(r.body, fmt.Sprintf(`"id":%d,`, story.ID)) {
		t.Errorf("story still in the removed member's list: %s", r.body)
	}
	// Blocked: the invite link refuses them.
	wantError(t, send(t, app, "POST", joinPath, "", friend.cookie), fiber.StatusForbidden, "join_blocked")

	// Removed without a block, the other may rejoin.
	if r := send(t, app, "POST", removePath(other), `{"block":false}`, host.cookie); r.status != fiber.StatusOK {
		t.Fatalf("remove the other: got %d %s", r.status, r.body)
	}
	if r := send(t, app, "POST", joinPath, "", other.cookie); r.status != fiber.StatusOK || !strings.Contains(r.body, `"alreadyMember":false`) {
		t.Errorf("rejoin: got %d %s", r.status, r.body)
	}

	send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie)
	wantError(t, send(t, app, "POST", removePath(other), `{"block":false}`, host.cookie), fiber.StatusConflict, "story_finished")
}
