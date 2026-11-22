package handlers_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"storyteller/internal/testdb"

	"github.com/gofiber/fiber/v2"
)

// editRequestJSON is one entry of a story's "editRequests".
type editRequestJSON struct {
	ID           int64   `json:"id"`
	Turn         int     `json:"turn"`
	Requester    userRef `json:"requester"`
	ProposedText *string `json:"proposedText"`
	Status       string  `json:"status"`
}

// storyEdits is the part of a story response the edit tests look at.
type storyEdits struct {
	Contributions []struct {
		Turn     int     `json:"turn"`
		Text     string  `json:"text"`
		EditedAt *string `json:"editedAt"`
	} `json:"contributions"`
	EditRequests []editRequestJSON `json:"editRequests"`
}

func decodeEdits(t *testing.T, body string) storyEdits {
	t.Helper()
	var v struct {
		Story *storyEdits `json:"story"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	if v.Story == nil {
		t.Fatalf("no story in %s", body)
	}
	if v.Story.EditRequests == nil {
		t.Fatalf("editRequests missing or null in %s", body)
	}
	return *v.Story
}

func editPart(t *testing.T, app *fiber.App, p player, storyID int64, turn int, text string) result {
	t.Helper()
	body, err := json.Marshal(map[string]any{"text": text})
	if err != nil {
		t.Fatal(err)
	}
	return send(t, app, "POST", storyPath(storyID, fmt.Sprintf("/contributions/%d/edit", turn)), string(body), p.cookie)
}

func decide(t *testing.T, app *fiber.App, p player, storyID, requestID int64, verb string) result {
	t.Helper()
	return send(t, app, "POST", storyPath(storyID, fmt.Sprintf("/edit-requests/%d/%s", requestID, verb)), "", p.cookie)
}

func getStory(t *testing.T, app *fiber.App, p player, storyID int64) result {
	t.Helper()
	return send(t, app, "GET", storyPath(storyID, ""), "", p.cookie)
}

// onlyRequest returns the single request in a story response.
func onlyRequest(t *testing.T, what string, r result) editRequestJSON {
	t.Helper()
	if r.status != fiber.StatusOK {
		t.Fatalf("%s: %d %s", what, r.status, r.body)
	}
	reqs := decodeEdits(t, r.body).EditRequests
	if len(reqs) != 1 {
		t.Fatalf("%s: requests %+v, want exactly one", what, reqs)
	}
	return reqs[0]
}

// requestOnTurn returns the request on turn `turn` in a story response.
func requestOnTurn(t *testing.T, what string, r result, turn int) editRequestJSON {
	t.Helper()
	if r.status != fiber.StatusOK {
		t.Fatalf("%s: %d %s", what, r.status, r.body)
	}
	for _, req := range decodeEdits(t, r.body).EditRequests {
		if req.Turn == turn {
			return req
		}
	}
	t.Fatalf("%s: no request on turn %d in %s", what, turn, r.body)
	return editRequestJSON{}
}

func textOfTurn(t *testing.T, r result, turn int) (text string, edited bool) {
	t.Helper()
	for _, c := range decodeEdits(t, r.body).Contributions {
		if c.Turn == turn {
			return c.Text, c.EditedAt != nil
		}
	}
	t.Fatalf("turn %d not in %s", turn, r.body)
	return "", false
}

func TestEditFlow(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, bob, cem := newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"chars","limitChars":100`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", bob.cookie)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", cem.cookie)
	writeTurn(t, app, host, story.ID, 1, "Once upon a time")
	writeTurn(t, app, bob, story.ID, 2, "there wsa a dragon")

	// Bob's edit becomes a request; the text doesn't change yet.
	r := editPart(t, app, bob, story.ID, 2, "  there was a dragon ")
	req := onlyRequest(t, "bob's edit", r)
	if req.Status != "pending" || req.Turn != 2 || req.Requester.ID != bob.ID ||
		req.ProposedText == nil || *req.ProposedText != "there was a dragon" {
		t.Fatalf("request = %+v, want bob's pending, trimmed text", req)
	}
	if text, edited := textOfTurn(t, r, 2); text != "there wsa a dragon" || edited {
		t.Fatalf("before approval: %q edited=%v", text, edited)
	}
	if got := onlyRequest(t, "host's view", getStory(t, app, host, story.ID)); got.ID != req.ID {
		t.Fatalf("host sees %+v, want %d", got, req.ID)
	}
	// Another member gets no requests at all, so not the proposed text.
	r = getStory(t, app, cem, story.ID)
	wantText(t, "cem's view", r, []string{"there was a dragon"}, []string{"there wsa a dragon"})
	if reqs := decodeEdits(t, r.body).EditRequests; len(reqs) != 0 {
		t.Errorf("cem sees %+v, want no requests", reqs)
	}

	// Approved: the text changes, and bob sees the answer.
	r = decide(t, app, host, story.ID, req.ID, "approve")
	if r.status != fiber.StatusOK {
		t.Fatalf("approve: %d %s", r.status, r.body)
	}
	if text, edited := textOfTurn(t, r, 2); text != "there was a dragon" || !edited {
		t.Fatalf("after approval: %q edited=%v", text, edited)
	}
	if reqs := decodeEdits(t, r.body).EditRequests; len(reqs) != 0 {
		t.Errorf("host still sees %+v after answering", reqs)
	}
	if got := onlyRequest(t, "bob after approval", getStory(t, app, bob, story.ID)); got.Status != "approved" {
		t.Errorf("bob sees %+v, want approved", got)
	}

	// Rejected: the text stays, and bob sees that too.
	req = onlyRequest(t, "bob's second edit", editPart(t, app, bob, story.ID, 2, "there was a cat"))
	r = decide(t, app, host, story.ID, req.ID, "reject")
	if text, _ := textOfTurn(t, r, 2); text != "there was a dragon" {
		t.Fatalf("after rejecting: %q", text)
	}
	if got := onlyRequest(t, "bob after rejection", getStory(t, app, bob, story.ID)); got.Status != "rejected" ||
		got.ProposedText == nil || *got.ProposedText != "there was a cat" {
		t.Errorf("bob sees %+v, want rejected with his text", got)
	}

	// The host's own edit applies at once, with no request.
	r = editPart(t, app, host, story.ID, 1, "Once upon a time,")
	if text, edited := textOfTurn(t, r, 1); text != "Once upon a time," || !edited {
		t.Fatalf("host's edit: %q edited=%v", text, edited)
	}
	if reqs := decodeEdits(t, r.body).EditRequests; len(reqs) != 0 {
		t.Errorf("host's edit made requests: %+v", reqs)
	}
}

func TestEditErrors(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, bob, stranger := newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"word"`)
	send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", bob.cookie)
	writeTurn(t, app, host, story.ID, 1, "Once")
	writeTurn(t, app, bob, story.ID, 2, "upon")
	send(t, app, "POST", storyPath(story.ID, "/skip"), `{"turn":3}`, host.cookie)

	edit := func(p player, turn, body string) result {
		return send(t, app, "POST", storyPath(story.ID, "/contributions/"+turn+"/edit"), body, p.cookie)
	}
	wantError(t, edit(stranger, "1", `{"text":"x"}`), fiber.StatusNotFound, "story_not_found")
	wantError(t, edit(bob, "1", `{"text":`), fiber.StatusBadRequest, "invalid_body")
	wantError(t, edit(bob, "abc", `{"text":"x"}`), fiber.StatusNotFound, "contribution_not_found")
	wantError(t, edit(host, "3", `{"text":"x"}`), fiber.StatusNotFound, "contribution_not_found") // skipped
	wantError(t, edit(host, "9", `{"text":"x"}`), fiber.StatusNotFound, "contribution_not_found")
	// Someone else's part is refused before the text is looked at.
	wantError(t, edit(host, "2", `{"text":"two words"}`), fiber.StatusForbidden, "not_your_contribution")
	wantError(t, edit(bob, "1", `{"text":"x"}`), fiber.StatusForbidden, "not_your_contribution")
	wantError(t, edit(bob, "2", `{"text":"two words"}`), fiber.StatusBadRequest, "contribution_not_one_word")
	wantError(t, edit(bob, "2", `{"text":"  "}`), fiber.StatusBadRequest, "contribution_empty")
	wantError(t, edit(bob, "2", `{"text":" upon "}`), fiber.StatusBadRequest, "edit_unchanged")

	req := onlyRequest(t, "request", edit(bob, "2", `{"text":"upon,"}`))
	wantError(t, decide(t, app, bob, story.ID, req.ID, "approve"), fiber.StatusForbidden, "not_host")
	wantError(t, decide(t, app, stranger, story.ID, req.ID, "approve"), fiber.StatusNotFound, "story_not_found")
	wantError(t, decide(t, app, host, story.ID, req.ID+1000000, "reject"), fiber.StatusNotFound, "edit_request_not_found")
	wantError(t, send(t, app, "POST", storyPath(story.ID, "/edit-requests/abc/approve"), "", host.cookie),
		fiber.StatusNotFound, "edit_request_not_found")

	// A replaced request can't be answered.
	newer := onlyRequest(t, "replace", edit(bob, "2", `{"text":"upon!"}`))
	wantError(t, decide(t, app, host, story.ID, req.ID, "approve"), fiber.StatusNotFound, "edit_request_not_found")

	// Only the requester can withdraw a request, and only a pending one.
	wantError(t, decide(t, app, host, story.ID, newer.ID, "withdraw"), fiber.StatusNotFound, "edit_request_not_found")
	wantError(t, decide(t, app, stranger, story.ID, newer.ID, "withdraw"), fiber.StatusNotFound, "story_not_found")
	wantError(t, decide(t, app, bob, story.ID, req.ID, "withdraw"), fiber.StatusNotFound, "edit_request_not_found")
	wantError(t, send(t, app, "POST", storyPath(story.ID, "/edit-requests/abc/withdraw"), "", bob.cookie),
		fiber.StatusNotFound, "edit_request_not_found")
	if r := decide(t, app, bob, story.ID, newer.ID, "withdraw"); r.status != fiber.StatusOK ||
		len(decodeEdits(t, r.body).EditRequests) != 0 {
		t.Fatalf("withdraw: %d %s, want the story without the request", r.status, r.body)
	}
	if reqs := decodeEdits(t, getStory(t, app, host, story.ID).body).EditRequests; len(reqs) != 0 {
		t.Errorf("the host still sees %+v after the withdrawal", reqs)
	}
	newer = onlyRequest(t, "send again", edit(bob, "2", `{"text":"upon!"}`))

	// Finished: everything locks, and "finished" is said before the text
	// is looked at.
	send(t, app, "POST", storyPath(story.ID, "/end"), "", host.cookie)
	wantError(t, edit(bob, "2", `{"text":"two words"}`), fiber.StatusConflict, "story_finished")
	wantError(t, edit(host, "1", `{"text":"Twice"}`), fiber.StatusConflict, "story_finished")
	wantError(t, decide(t, app, host, story.ID, newer.ID, "approve"), fiber.StatusConflict, "story_finished")
	wantError(t, decide(t, app, bob, story.ID, newer.ID, "withdraw"), fiber.StatusConflict, "story_finished")
	if reqs := decodeEdits(t, getStory(t, app, bob, story.ID).body).EditRequests; len(reqs) != 0 {
		t.Errorf("finished story shows requests: %+v", reqs)
	}
}

// Edits pass the same limit as turns.
func TestEditLimits(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	for _, tc := range []struct{ limit, ok, bad, code string }{
		{`"limitType":"word"`, "dragon,", "two words", "contribution_not_one_word"},
		{`"limitType":"sentence"`, "A dragon came.", "A line\nbreak.", "contribution_not_one_sentence"},
		{`"limitType":"chars","limitChars":10`, "ten chars!", "eleven chars", "contribution_too_long"},
	} {
		host := newPlayer(t)
		story := createStory(t, app, host, tc.limit)
		writeTurn(t, app, host, story.ID, 1, "first")
		wantError(t, editPart(t, app, host, story.ID, 1, tc.bad), fiber.StatusBadRequest, tc.code)
		if r := editPart(t, app, host, story.ID, 1, tc.ok); r.status != fiber.StatusOK {
			t.Errorf("%s: edit to %q: %d %s", tc.limit, tc.ok, r.status, r.body)
		}
	}
}

// No edit request text reaches anyone who mustn't see it: other members
// never get someone else's request, and in an active blind story no
// response holds the text (original or proposed) of a hidden part. The
// checks are on raw bodies, like TestBlindStoryNeverSendsHiddenText.
func TestEditRequestsNeverLeak(t *testing.T) {
	testdb.Setup(t)
	app := newTestApp()
	host, bob, cem := newPlayer(t), newPlayer(t), newPlayer(t)
	story := createStory(t, app, host, `"limitType":"chars","limitChars":100,"visibility":"blind","blindWindow":3`)
	for _, p := range []player{bob, cem} {
		send(t, app, "POST", "/api/invites/"+story.InviteToken+"/join", "", p.cookie)
	}
	write := func(p player, turn int, text string) result { return writeTurn(t, app, p, story.ID, turn, text) }
	get := func(p player) result { return getStory(t, app, p, story.ID) }

	// Turns 1-3 (host, bob, cem); all visible with a window of 3.
	write(host, 1, "mk-one")
	write(bob, 2, "mk-two")
	write(cem, 3, "mk-three")

	// Bob's edit to 2 is approved: "mk-twofix" is now the text of turn 2.
	// Cem's edit to 3 is rejected.
	r := editPart(t, app, bob, story.ID, 2, "mk-twofix")
	wantText(t, "bob requests", r, nil, []string{"mk-twofix"})
	wantText(t, "cem meanwhile", get(cem), []string{"mk-twofix"}, []string{"mk-two"})
	approved := onlyRequest(t, "host sees bob's", get(host))
	wantText(t, "approve", decide(t, app, host, story.ID, approved.ID, "approve"), nil, []string{"mk-twofix"})
	r = editPart(t, app, cem, story.ID, 3, "mk-threefix")
	wantText(t, "bob meanwhile", get(bob), []string{"mk-threefix"}, nil)
	rejected := onlyRequest(t, "host sees cem's", get(host))
	wantText(t, "reject", decide(t, app, host, story.ID, rejected.ID, "reject"), []string{"mk-threefix"}, nil)

	// Turns 4 and 5 push 1 and 2 out (visible: 3, 4, 5). Bob's approved
	// request is about a hidden part now, and its text *is* that part.
	write(host, 4, "mk-four")
	wantText(t, "write 5", write(bob, 5, "mk-five"), []string{"mk-one", "mk-twofix"}, nil)
	for _, p := range []player{host, bob, cem} {
		wantText(t, "get as "+p.Username, get(p), []string{"mk-one", "mk-two", "mk-twofix"}, []string{"mk-three", "mk-five"})
	}
	if got := onlyRequest(t, "bob's answered request", get(bob)); got.Status != "approved" || got.ProposedText != nil {
		t.Errorf("bob sees %+v, want approved with no text", got)
	}

	// Bob asks to edit 5. Only the host and bob see the proposal.
	pending := requestOnTurn(t, "bob requests 5", editPart(t, app, bob, story.ID, 5, "mk-fivefix"), 5)
	wantText(t, "host sees it", get(host), nil, []string{"mk-fivefix"})
	wantText(t, "cem doesn't", get(cem), []string{"mk-fivefix"}, nil)

	// Turn 6 pushes 3 out: cem's rejected text goes with it.
	wantText(t, "write 6", write(cem, 6, "mk-six"), []string{"mk-three", "mk-threefix"}, nil)
	wantText(t, "cem after 6", get(cem), []string{"mk-three", "mk-threefix", "mk-fivefix"}, []string{"mk-five", "mk-six"})

	// Turns 7 and 8 push 5 out before the host answers: bob's pending
	// request is dropped, and neither text of turn 5 is sent to anyone.
	write(host, 7, "mk-seven")
	wantText(t, "write 8", write(bob, 8, "mk-eight"), []string{"mk-five", "mk-fivefix"}, []string{"mk-eight"})
	hidden := []string{"mk-one", "mk-two", "mk-three", "mk-five", "mk-fivefix", "mk-twofix", "mk-threefix"}
	for _, p := range []player{host, bob, cem} {
		wantText(t, "after 8 as "+p.Username, get(p), hidden, []string{"mk-six", "mk-seven", "mk-eight"})
	}
	if reqs := decodeEdits(t, get(host).body).EditRequests; len(reqs) != 0 {
		t.Errorf("host still sees %+v", reqs)
	}
	if got := requestOnTurn(t, "bob after 8", get(bob), 5); got.ID != pending.ID || got.Status != "dropped" ||
		got.ProposedText != nil {
		t.Errorf("bob sees %+v, want request %d dropped with no text", got, pending.ID)
	}
	r = decide(t, app, host, story.ID, pending.ID, "approve")
	wantError(t, r, fiber.StatusNotFound, "edit_request_not_found")
	r2 := editPart(t, app, bob, story.ID, 5, "x")
	wantError(t, r2, fiber.StatusNotFound, "contribution_not_found")
	for _, text := range hidden {
		if strings.Contains(r.body, text) || strings.Contains(r2.body, text) {
			t.Errorf("an error body leaks %q: %s %s", text, r.body, r2.body)
		}
	}
}
