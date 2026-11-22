package db_test

import (
	"context"
	"errors"
	"testing"

	"storyteller/internal/db"
	"storyteller/internal/testdb"
)

// load loads the story as `as`.
func load(t *testing.T, storyID int64, as db.User) db.Story {
	t.Helper()
	s, err := db.GetStoryForMember(context.Background(), storyID, as.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember as %s: %v", as.Username, err)
	}
	return s
}

// part returns turn `turn` of the story as `as` sees it, or fails.
func part(t *testing.T, storyID int64, as db.User, turn int) db.Contribution {
	t.Helper()
	for _, c := range load(t, storyID, as).Contributions {
		if c.Turn == turn {
			return c
		}
	}
	t.Fatalf("turn %d not visible to %s", turn, as.Username)
	return db.Contribution{}
}

// request returns the latest edit request on turn `turn` as loaded for
// `as`, or nil.
func request(t *testing.T, storyID int64, as db.User, turn int) *db.EditRequest {
	t.Helper()
	for _, r := range load(t, storyID, as).EditRequests {
		if r.Turn == turn {
			return &r
		}
	}
	return nil
}

// edit calls EditContribution and fails the test on an error.
func edit(t *testing.T, storyID int64, u db.User, turn int, text string) (applied bool) {
	t.Helper()
	applied, err := db.EditContribution(context.Background(), storyID, u.ID, turn, text)
	if err != nil {
		t.Fatalf("%s edits turn %d: %v", u.Username, turn, err)
	}
	return applied
}

// requestStatus reads a request's status straight from the table, for
// requests a loaded story no longer shows.
func requestStatus(t *testing.T, id int64) string {
	t.Helper()
	var status string
	if err := db.DB.QueryRow(context.Background(),
		`SELECT status FROM edit_requests WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatalf("select request %d: %v", id, err)
	}
	return status
}

func TestEditRequestApproved(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b) // "turn 2"

	if applied := edit(t, id, b, 2, "better turn 2"); applied {
		t.Fatal("a member's edit applied at once, want a request")
	}
	if got := part(t, id, a, 2); got.Text != "turn 2" || got.EditedAt != nil {
		t.Fatalf("before approval: %q, editedAt %v; want unchanged", got.Text, got.EditedAt)
	}
	r := request(t, id, a, 2)
	if r == nil || r.Status != db.EditPending || r.ProposedText == nil || *r.ProposedText != "better turn 2" ||
		r.Requester.ID != b.ID {
		t.Fatalf("request = %+v, want pending from b with the new text", r)
	}

	requester, err := db.DecideEditRequest(ctx, id, a.ID, r.ID, true)
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if requester != b.ID {
		t.Errorf("approve returned requester %d, want b (%d)", requester, b.ID)
	}
	if got := part(t, id, b, 2); got.Text != "better turn 2" || got.EditedAt == nil {
		t.Fatalf("after approval: %q, editedAt %v; want the new text, edited", got.Text, got.EditedAt)
	}
	if r := request(t, id, b, 2); r == nil || r.Status != db.EditApproved || r.DecidedAt == nil {
		t.Fatalf("request = %+v, want approved", r)
	}
	// Answered once: a second answer finds nothing pending.
	if _, err := db.DecideEditRequest(ctx, id, a.ID, r.ID, false); !errors.Is(err, db.ErrEditRequestNotFound) {
		t.Fatalf("second answer: %v, want ErrEditRequestNotFound", err)
	}
}

func TestEditRequestRejected(t *testing.T) {
	testdb.Setup(t)
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b)

	edit(t, id, b, 2, "nope")
	r := request(t, id, a, 2)
	requester, err := db.DecideEditRequest(context.Background(), id, a.ID, r.ID, false)
	if err != nil {
		t.Fatalf("reject: %v", err)
	}
	if requester != b.ID {
		t.Errorf("reject returned requester %d, want b (%d)", requester, b.ID)
	}
	if got := part(t, id, b, 2); got.Text != "turn 2" || got.EditedAt != nil {
		t.Fatalf("after rejection: %q, editedAt %v; want unchanged", got.Text, got.EditedAt)
	}
	if r := request(t, id, b, 2); r == nil || r.Status != db.EditRejected {
		t.Fatalf("request = %+v, want rejected", r)
	}

	// A new request after a rejection is pending again (and is the one
	// the story shows).
	edit(t, id, b, 2, "please?")
	if r := request(t, id, a, 2); r == nil || r.Status != db.EditPending || *r.ProposedText != "please?" {
		t.Fatalf("request = %+v, want the new pending one", r)
	}
}

func TestWithdrawEditRequest(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	write(t, id, a)
	write(t, id, b)

	// An answered request first, then a pending one on the same part.
	edit(t, id, b, 2, "first try")
	if _, err := db.DecideEditRequest(ctx, id, a.ID, request(t, id, a, 2).ID, false); err != nil {
		t.Fatalf("reject: %v", err)
	}
	edit(t, id, b, 2, "second try")
	pending := request(t, id, a, 2)

	// Only the requester can take it back.
	for _, u := range []db.User{a, c} {
		if _, err := db.WithdrawEditRequest(ctx, id, u.ID, pending.ID); !errors.Is(err, db.ErrEditRequestNotFound) {
			t.Errorf("withdraw by %s: %v, want ErrEditRequestNotFound", u.Username, err)
		}
	}
	host, err := db.WithdrawEditRequest(ctx, id, b.ID, pending.ID)
	if err != nil || host != a.ID {
		t.Fatalf("withdraw: host %d, %v; want a (%d)", host, err, a.ID)
	}
	// The part's latest request is the earlier answer again (the
	// handler shows it to the requester; the host only gets pending
	// ones). The text is unchanged.
	if r := request(t, id, b, 2); r == nil || r.ID == pending.ID || r.Status != db.EditRejected {
		t.Errorf("latest request = %+v, want the earlier rejected one", r)
	}
	if got := part(t, id, b, 2); got.Text != "turn 2" {
		t.Errorf("text = %q, want it unchanged", got.Text)
	}
	if _, err := db.WithdrawEditRequest(ctx, id, b.ID, pending.ID); !errors.Is(err, db.ErrEditRequestNotFound) {
		t.Errorf("withdraw twice: %v, want ErrEditRequestNotFound", err)
	}

	edit(t, id, b, 2, "third try")
	third := request(t, id, b, 2)
	if err := db.EndStory(ctx, id, a.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	if _, err := db.WithdrawEditRequest(ctx, id, b.ID, third.ID); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("withdraw after the end: %v, want ErrStoryFinished", err)
	}
}

// A second request replaces the pending one under a new ID, so a host
// answering from a stale page can't approve text they never saw.
func TestEditRequestReplaced(t *testing.T) {
	testdb.Setup(t)
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b)

	edit(t, id, b, 2, "first idea")
	old := request(t, id, a, 2)
	edit(t, id, b, 2, "second idea")
	r := request(t, id, a, 2)
	if r.ID == old.ID || *r.ProposedText != "second idea" || r.Status != db.EditPending {
		t.Fatalf("after replacing: %+v (old ID %d), want a new pending request", r, old.ID)
	}
	_, err := db.DecideEditRequest(context.Background(), id, a.ID, old.ID, true)
	if !errors.Is(err, db.ErrEditRequestNotFound) {
		t.Fatalf("approve the replaced request: %v, want ErrEditRequestNotFound", err)
	}
	if got := part(t, id, a, 2); got.Text != "turn 2" {
		t.Fatalf("text = %q, want unchanged", got.Text)
	}
}

func TestHostEditAppliesAtOnce(t *testing.T) {
	testdb.Setup(t)
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)

	if applied := edit(t, id, a, 1, "a better start"); !applied {
		t.Fatal("the host's edit didn't apply at once")
	}
	if got := part(t, id, b, 1); got.Text != "a better start" || got.EditedAt == nil {
		t.Fatalf("after the host's edit: %q, editedAt %v", got.Text, got.EditedAt)
	}
	if reqs := load(t, id, a).EditRequests; len(reqs) != 0 {
		t.Fatalf("requests = %+v, want none", reqs)
	}
}

func TestEditRules(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b)
	skip(t, id, a, a) // turn 3 is a skip

	cases := []struct {
		name string
		user db.User
		turn int
		text string
		want error
	}{
		{"host edits a member's text", a, 2, "x", db.ErrNotYourContribution},
		{"member edits the host's text", b, 1, "x", db.ErrNotYourContribution},
		{"not a member", c, 1, "x", db.ErrStoryNotFound},
		{"a skipped turn", a, 3, "x", db.ErrContributionNotFound},
		{"no such turn", b, 9, "x", db.ErrContributionNotFound},
		{"same text", b, 2, "turn 2", db.ErrEditUnchanged},
	}
	for _, tc := range cases {
		if _, err := db.EditContribution(ctx, id, tc.user.ID, tc.turn, tc.text); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}

	// Answering: only the host, and only a pending request of this story.
	edit(t, id, b, 2, "fixed")
	r := request(t, id, a, 2)
	if _, err := db.DecideEditRequest(ctx, id, b.ID, r.ID, true); !errors.Is(err, db.ErrNotHost) {
		t.Errorf("member approves: %v, want ErrNotHost", err)
	}
	if _, err := db.DecideEditRequest(ctx, id, c.ID, r.ID, true); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("non-member approves: %v, want ErrStoryNotFound", err)
	}
	other, _ := newStory(t, a)
	if _, err := db.DecideEditRequest(ctx, other, a.ID, r.ID, true); !errors.Is(err, db.ErrEditRequestNotFound) {
		t.Errorf("approve through another story: %v, want ErrEditRequestNotFound", err)
	}
	if _, err := db.DecideEditRequest(ctx, id, a.ID, r.ID+1000000, true); !errors.Is(err, db.ErrEditRequestNotFound) {
		t.Errorf("unknown request: %v, want ErrEditRequestNotFound", err)
	}
}

// A pending request never holds up the turns.
func TestTurnsGoOnWhileRequestPending(t *testing.T) {
	testdb.Setup(t)
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b)
	edit(t, id, b, 2, "fixed")
	write(t, id, a)
	write(t, id, b)
	write(t, id, a)
	r := request(t, id, a, 2)
	if r == nil || r.Status != db.EditPending {
		t.Fatalf("request = %+v, want still pending", r)
	}
	if _, err := db.DecideEditRequest(context.Background(), id, a.ID, r.ID, true); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if got := part(t, id, a, 2); got.Text != "fixed" {
		t.Fatalf("text = %q", got.Text)
	}
}

func TestEditsLockWhenFinished(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b)
	edit(t, id, b, 2, "fixed")
	r := request(t, id, a, 2)

	if err := db.EndStory(ctx, id, a.ID); err != nil {
		t.Fatalf("end: %v", err)
	}
	if got := requestStatus(t, r.ID); got != db.EditDropped {
		t.Errorf("pending request after the end: %q, want dropped", got)
	}
	if reqs := load(t, id, b).EditRequests; reqs != nil {
		t.Errorf("a finished story loaded requests: %+v", reqs)
	}
	if _, err := db.EditContribution(ctx, id, a.ID, 1, "late"); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("host edit after the end: %v, want ErrStoryFinished", err)
	}
	if _, err := db.EditContribution(ctx, id, b.ID, 2, "late"); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("request after the end: %v, want ErrStoryFinished", err)
	}
	if _, err := db.DecideEditRequest(ctx, id, a.ID, r.ID, true); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("approve after the end: %v, want ErrStoryFinished", err)
	}
	if got := part(t, id, a, 2); got.Text != "turn 2" {
		t.Errorf("text = %q, want unchanged", got.Text)
	}
}

func TestRemovingRequesterDeletesTheirPendingRequests(t *testing.T) {
	testdb.Setup(t)
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	write(t, id, a)
	write(t, id, b)
	write(t, id, c)
	edit(t, id, b, 2, "b's fix")
	edit(t, id, c, 3, "c's fix")

	remove(t, id, a, b, false)
	if r := request(t, id, a, 2); r != nil {
		t.Errorf("b's request after removing b: %+v, want gone", r)
	}
	if r := request(t, id, a, 3); r == nil || r.Status != db.EditPending {
		t.Errorf("c's request: %+v, want still pending", r)
	}
	// Rejoining doesn't bring it back.
	join(t, token, b)
	if r := request(t, id, b, 2); r != nil {
		t.Errorf("b's request after rejoining: %+v, want gone", r)
	}
}

// In a blind story only visible parts can be edited, and a request
// whose part leaves the window is dropped, with its text hidden.
func TestBlindEdits(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newBlindStory(t, a, 2)
	join(t, token, b)
	write(t, id, a) // 1
	write(t, id, b) // 2
	skip(t, id, a, a)
	write(t, id, b) // 4: visible now are 2 and 4

	// The oldest visible part can be edited; the one before can't.
	edit(t, id, b, 2, "b fixes 2")
	pending := request(t, id, a, 2)
	if _, err := db.EditContribution(ctx, id, a.ID, 1, "x"); !errors.Is(err, db.ErrContributionNotFound) {
		t.Errorf("edit a hidden part: %v, want ErrContributionNotFound", err)
	}

	// b's turn 4 gets an answered request too: approved while visible.
	edit(t, id, b, 4, "b fixes 4")
	approved := request(t, id, a, 4)
	if _, err := db.DecideEditRequest(ctx, id, a.ID, approved.ID, true); err != nil {
		t.Fatalf("approve 4: %v", err)
	}

	write(t, id, a) // 5: turn 2 leaves the window
	if got := requestStatus(t, pending.ID); got != db.EditDropped {
		t.Fatalf("request on the hidden part: %q, want dropped", got)
	}
	r := request(t, id, b, 2)
	if r == nil || r.Status != db.EditDropped || r.ProposedText != nil {
		t.Fatalf("requester sees %+v, want dropped with no text", r)
	}
	if _, err := db.DecideEditRequest(ctx, id, a.ID, pending.ID, true); !errors.Is(err, db.ErrEditRequestNotFound) {
		t.Errorf("approve the dropped request: %v, want ErrEditRequestNotFound", err)
	}
	if _, err := db.EditContribution(ctx, id, b.ID, 2, "again"); !errors.Is(err, db.ErrContributionNotFound) {
		t.Errorf("edit the now hidden part: %v, want ErrContributionNotFound", err)
	}

	write(t, id, b) // 6: turn 4 leaves the window too
	if r := request(t, id, b, 4); r == nil || r.Status != db.EditApproved || r.ProposedText != nil {
		t.Fatalf("approved request on a hidden part: %+v, want approved with no text", r)
	}
}

// loadStory hides a request's text whenever its part is hidden, even if
// the request is somehow still pending (AddContribution normally drops
// it first). This checks that guard on its own.
func TestHiddenRequestTextIsCleared(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newBlindStory(t, a, 1)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b) // only turn 2 is visible
	_, err := db.DB.Exec(ctx,
		`INSERT INTO edit_requests (contribution_id, requester_id, proposed_text)
		 SELECT id, author_id, 'sneaky' FROM contributions WHERE story_id = $1 AND turn_number = 1`, id)
	if err != nil {
		t.Fatalf("insert request: %v", err)
	}
	for _, u := range []db.User{a, b} {
		r := request(t, id, u, 1)
		if r == nil || r.Status != db.EditPending || r.ProposedText != nil {
			t.Errorf("as %s: %+v, want pending with no text", u.Username, r)
		}
	}
	// And the host can't answer it.
	r := request(t, id, a, 1)
	if _, err := db.DecideEditRequest(ctx, id, a.ID, r.ID, true); !errors.Is(err, db.ErrEditRequestNotFound) {
		t.Errorf("approve a hidden request: %v, want ErrEditRequestNotFound", err)
	}
}

func TestEditRequestStatusConstraints(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b)
	edit(t, id, b, 2, "fixed")
	r := request(t, id, a, 2)

	for _, q := range []string{
		`UPDATE edit_requests SET status = 'maybe', decided_at = now() WHERE id = $1`,
		`UPDATE edit_requests SET status = 'approved' WHERE id = $1`, // no decided_at
		`UPDATE edit_requests SET decided_at = now() WHERE id = $1`,  // pending, decided
		`INSERT INTO edit_requests (contribution_id, requester_id, proposed_text)
		 SELECT contribution_id, requester_id, 'twin' FROM edit_requests WHERE id = $1`, // a second pending
	} {
		if _, err := db.DB.Exec(ctx, q, r.ID); err == nil {
			t.Errorf("accepted: %s", q)
		}
	}
}
