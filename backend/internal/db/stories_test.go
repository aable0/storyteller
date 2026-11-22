package db_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"storyteller/internal/db"
	"storyteller/internal/testdb"

	"github.com/jackc/pgx/v5/pgconn"
)

// newUser inserts a user with a unique name.
func newUser(t *testing.T, prefix string) db.User {
	t.Helper()
	name := testdb.UniqueName(prefix)
	u, err := db.CreateUser(context.Background(), name, name+"@example.com", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	return u
}

// newStory creates a "chars 280" story hosted by host.
func newStory(t *testing.T, host db.User) (id int64, token string) {
	t.Helper()
	token = testdb.UniqueName("invite")
	limit := 280
	id, err := db.CreateStory(context.Background(), db.NewStory{
		HostID: host.ID, Title: "Test story", LimitType: db.LimitChars,
		LimitChars: &limit, Visibility: db.VisibilityFull, InviteToken: token,
	})
	if err != nil {
		t.Fatalf("CreateStory: %v", err)
	}
	return id, token
}

func join(t *testing.T, token string, u db.User) {
	t.Helper()
	if _, _, err := db.JoinByInvite(context.Background(), token, u.ID); err != nil {
		t.Fatalf("%s joins: %v", u.Username, err)
	}
}

// currentTurn loads the story as `as` and returns its current turn.
func currentTurn(t *testing.T, storyID int64, as db.User) db.Turn {
	t.Helper()
	s, err := db.GetStoryForMember(context.Background(), storyID, as.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	turn := s.CurrentTurn()
	if turn == nil {
		t.Fatal("no current turn")
	}
	return *turn
}

// write makes whoever's turn it is write the current turn, and checks
// that it's `want`.
func write(t *testing.T, storyID int64, want db.User) {
	t.Helper()
	turn := currentTurn(t, storyID, want)
	if turn.UserID != want.ID {
		t.Fatalf("turn %d: it's user %d's turn, want %s (%d)", turn.Number, turn.UserID, want.Username, want.ID)
	}
	if _, err := db.AddContribution(context.Background(), storyID, want.ID, turn.Number,
		fmt.Sprintf("turn %d", turn.Number)); err != nil {
		t.Fatalf("turn %d by %s: %v", turn.Number, want.Username, err)
	}
}

func TestCreateStoryMakesHostFirstMember(t *testing.T) {
	testdb.Setup(t)
	host := newUser(t, "host")
	id, _ := newStory(t, host)

	s, err := db.GetStoryForMember(context.Background(), id, host.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	if s.Host.ID != host.ID || s.Status != db.StatusActive || s.LimitType != db.LimitChars ||
		s.LimitChars == nil || *s.LimitChars != 280 ||
		s.Visibility != db.VisibilityFull || s.BlindWindow != nil {
		t.Errorf("unexpected story %+v", s)
	}
	if len(s.Members) != 1 || s.Members[0].ID != host.ID || s.Members[0].Position != 1 {
		t.Errorf("members = %+v, want only the host at position 1", s.Members)
	}
	if len(s.Contributions) != 0 {
		t.Errorf("contributions = %+v, want none", s.Contributions)
	}
	if turn := s.CurrentTurn(); turn == nil || *turn != (db.Turn{Number: 1, UserID: host.ID}) {
		t.Errorf("current turn = %+v, want turn 1 for the host", turn)
	}

	list, err := db.ListStoriesForUser(context.Background(), host.ID)
	if err != nil {
		t.Fatalf("ListStoriesForUser: %v", err)
	}
	if len(list) == 0 || list[0].ID != id {
		t.Errorf("list = %+v, want story %d first", list, id)
	}
}

func TestNonMemberCantSeeStory(t *testing.T) {
	testdb.Setup(t)
	id, _ := newStory(t, newUser(t, "host"))
	stranger := newUser(t, "stranger")

	if _, err := db.GetStoryForMember(context.Background(), id, stranger.ID); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("non-member: got %v, want ErrStoryNotFound", err)
	}
	if _, err := db.GetStoryForMember(context.Background(), -1, stranger.ID); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("unknown story: got %v, want ErrStoryNotFound", err)
	}
	if _, err := db.AddContribution(context.Background(), id, stranger.ID, 1, "hi"); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("non-member writes: got %v, want ErrStoryNotFound", err)
	}
}

func TestTurnsRotateInJoinOrder(t *testing.T) {
	testdb.Setup(t)
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)

	for round := 0; round < 3; round++ {
		write(t, id, a)
		write(t, id, b)
		write(t, id, c)
	}
}

// The rule chosen for Phase 3 (docs/decisions.md): someone who joins
// goes to the end of the order and never takes a turn someone else was
// already shown.
func TestJoinAfterFullRoundKeepsCurrentTurn(t *testing.T) {
	testdb.Setup(t)
	a, b, c, d := newUser(t, "a"), newUser(t, "b"), newUser(t, "c"), newUser(t, "d")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	write(t, id, a)
	write(t, id, b)
	write(t, id, c)

	join(t, token, d) // it's A's turn again when D joins
	write(t, id, a)   // A keeps it
	write(t, id, b)
	write(t, id, c)
	write(t, id, d) // D comes after C
	write(t, id, a)
}

func TestJoinMidRound(t *testing.T) {
	testdb.Setup(t)
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	write(t, id, a)

	join(t, token, c) // B is up
	write(t, id, b)
	write(t, id, c)
	write(t, id, a)
}

func TestWrongTurnIsRejected(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newStory(t, a)
	join(t, token, b)

	// Turn 1 is A's.
	if _, err := db.AddContribution(ctx, id, b.ID, 1, "me first"); !errors.Is(err, db.ErrNotYourTurn) {
		t.Errorf("B writes A's turn: got %v, want ErrNotYourTurn", err)
	}
	// A stale or future turn number.
	if _, err := db.AddContribution(ctx, id, a.ID, 2, "too early"); !errors.Is(err, db.ErrTurnTaken) {
		t.Errorf("wrong turn number: got %v, want ErrTurnTaken", err)
	}
	write(t, id, a)
	// A sends turn 1 again (a double submit).
	if _, err := db.AddContribution(ctx, id, a.ID, 1, "again"); !errors.Is(err, db.ErrTurnTaken) {
		t.Errorf("repeated turn: got %v, want ErrTurnTaken", err)
	}
}

func TestSingleMemberStory(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host := newUser(t, "solo")
	id, _ := newStory(t, host)

	// Alone, the host takes every turn…
	write(t, id, host)
	write(t, id, host)
	// …but a double submit of the same turn is still caught.
	if _, err := db.AddContribution(ctx, id, host.ID, 2, "again"); !errors.Is(err, db.ErrTurnTaken) {
		t.Errorf("repeated turn: got %v, want ErrTurnTaken", err)
	}
	if got := currentTurn(t, id, host); got.Number != 3 {
		t.Errorf("current turn = %d, want 3", got.Number)
	}
}

func TestJoinByInvite(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host, friend := newUser(t, "host"), newUser(t, "friend")
	id, token := newStory(t, host)

	gotID, already, err := db.JoinByInvite(ctx, token, friend.ID)
	if err != nil || gotID != id || already {
		t.Fatalf("first join: got (%d, %v, %v), want (%d, false, nil)", gotID, already, err, id)
	}
	// Joining again changes nothing.
	gotID, already, err = db.JoinByInvite(ctx, token, friend.ID)
	if err != nil || gotID != id || !already {
		t.Fatalf("second join: got (%d, %v, %v), want (%d, true, nil)", gotID, already, err, id)
	}
	// The host opening their own link is also "already a member".
	if _, already, err := db.JoinByInvite(ctx, token, host.ID); err != nil || !already {
		t.Errorf("host joins: got (%v, %v), want (true, nil)", already, err)
	}

	s, err := db.GetStoryForMember(ctx, id, friend.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	if len(s.Members) != 2 || s.Members[1].ID != friend.ID || s.Members[1].Position != 2 {
		t.Errorf("members = %+v, want the friend at position 2", s.Members)
	}

	if _, _, err := db.JoinByInvite(ctx, testdb.UniqueName("nope"), friend.ID); !errors.Is(err, db.ErrInviteNotFound) {
		t.Errorf("unknown token: got %v, want ErrInviteNotFound", err)
	}
}

func TestEndStory(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host, friend, late := newUser(t, "host"), newUser(t, "friend"), newUser(t, "late")
	id, token := newStory(t, host)
	join(t, token, friend)

	if err := db.EndStory(ctx, id, friend.ID); !errors.Is(err, db.ErrNotHost) {
		t.Errorf("member ends: got %v, want ErrNotHost", err)
	}
	if err := db.EndStory(ctx, id, late.ID); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("non-member ends: got %v, want ErrStoryNotFound", err)
	}
	if err := db.EndStory(ctx, id, host.ID); err != nil {
		t.Fatalf("host ends: %v", err)
	}
	if err := db.EndStory(ctx, id, host.ID); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("end twice: got %v, want ErrStoryFinished", err)
	}

	s, err := db.GetStoryForMember(ctx, id, host.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	if s.Status != db.StatusFinished || s.FinishedAt == nil || s.CurrentTurn() != nil {
		t.Errorf("after ending: status %q, finishedAt %v, turn %v", s.Status, s.FinishedAt, s.CurrentTurn())
	}

	if _, err := db.AddContribution(ctx, id, host.ID, 1, "more"); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("write after end: got %v, want ErrStoryFinished", err)
	}
	if _, _, err := db.JoinByInvite(ctx, token, late.ID); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("join after end: got %v, want ErrStoryFinished", err)
	}
	// A member opening the link of a finished story still gets to it.
	if _, already, err := db.JoinByInvite(ctx, token, friend.ID); err != nil || !already {
		t.Errorf("member opens link after end: got (%v, %v), want (true, nil)", already, err)
	}
}

// The API path never reaches the unique rule (the row lock and the turn
// check come first), so test the rule itself with a direct insert.
func TestDuplicateTurnViolatesConstraint(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host := newUser(t, "host")
	id, _ := newStory(t, host)
	write(t, id, host)

	_, err := db.DB.Exec(ctx,
		`INSERT INTO contributions (story_id, author_id, text, turn_number) VALUES ($1, $2, 'dup', 1)`,
		id, host.ID)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "contributions_story_turn_key" {
		t.Errorf("duplicate turn: got %v, want a contributions_story_turn_key violation", err)
	}
}

func TestLimitCharsConstraint(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host := newUser(t, "host")
	tooBig, some := 5000, 100
	cases := []db.NewStory{
		{LimitType: db.LimitChars, LimitChars: &tooBig},
		{LimitType: db.LimitChars, LimitChars: nil},
		{LimitType: db.LimitWord, LimitChars: &some},
		{LimitType: "paragraph"},
	}
	for _, s := range cases {
		s.HostID, s.Title, s.InviteToken = host.ID, "Bad", testdb.UniqueName("invite")
		s.Visibility = db.VisibilityFull
		if _, err := db.CreateStory(ctx, s); err == nil {
			t.Errorf("CreateStory(%s, %v) succeeded, want a check violation", s.LimitType, s.LimitChars)
		}
	}
}

// The handler checks the visibility mode first; the CHECK rules in
// migration 00007 are the backstop.
func TestVisibilityConstraint(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host := newUser(t, "host")
	zero, three, eleven := 0, 3, 11
	cases := []struct {
		visibility string
		window     *int
		constraint string
	}{
		{"", nil, "stories_visibility_check"},
		{"secret", nil, "stories_visibility_check"},
		{db.VisibilityBlind, nil, "stories_blind_window_check"},
		{db.VisibilityBlind, &zero, "stories_blind_window_check"},
		{db.VisibilityBlind, &eleven, "stories_blind_window_check"},
		{db.VisibilityFull, &three, "stories_blind_window_check"},
	}
	for _, c := range cases {
		_, err := db.CreateStory(ctx, db.NewStory{
			HostID: host.ID, Title: "Bad", LimitType: db.LimitWord,
			Visibility: c.visibility, BlindWindow: c.window, InviteToken: testdb.UniqueName("invite"),
		})
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != c.constraint {
			t.Errorf("CreateStory(%q, %v): got %v, want a %s violation", c.visibility, c.window, err, c.constraint)
		}
	}
}

// findSummary returns the story with this ID from the user's list.
func findSummary(t *testing.T, u db.User, storyID int64) db.StorySummary {
	t.Helper()
	list, err := db.ListStoriesForUser(context.Background(), u.ID)
	if err != nil {
		t.Fatalf("ListStoriesForUser: %v", err)
	}
	for _, s := range list {
		if s.ID == storyID {
			return s
		}
	}
	t.Fatalf("story %d not in %s's list", storyID, u.Username)
	return db.StorySummary{}
}

func TestListShowsTurnHolder(t *testing.T) {
	testdb.Setup(t)
	host, friend := newUser(t, "host"), newUser(t, "friend")
	id, token := newStory(t, host)
	join(t, token, friend)

	if s := findSummary(t, friend, id); s.TurnHolder == nil || s.TurnHolder.ID != host.ID ||
		s.TurnHolder.Username != host.Username || s.FinishedAt != nil {
		t.Errorf("new story: turnHolder %+v, finishedAt %v, want the host and nil", s.TurnHolder, s.FinishedAt)
	}
	write(t, id, host)
	if s := findSummary(t, host, id); s.TurnHolder == nil || s.TurnHolder.ID != friend.ID {
		t.Errorf("after the host's turn: turnHolder %+v, want the friend", s.TurnHolder)
	}

	if err := db.EndStory(context.Background(), id, host.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	if s := findSummary(t, friend, id); s.TurnHolder != nil || s.FinishedAt == nil || s.Status != db.StatusFinished {
		t.Errorf("finished: turnHolder %+v, finishedAt %v, status %q", s.TurnHolder, s.FinishedAt, s.Status)
	}
}

func TestListShowsMembersPartsAndActivity(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)

	s := findSummary(t, b, id)
	if s.PartCount != 0 || !s.LastActivityAt.Equal(s.CreatedAt) {
		t.Errorf("new story: partCount %d, lastActivityAt %v, want 0 and the creation time %v",
			s.PartCount, s.LastActivityAt, s.CreatedAt)
	}
	var names []string
	for _, m := range s.Members {
		names = append(names, m.Username)
	}
	if want := fmt.Sprint([]string{a.Username, b.Username, c.Username}); fmt.Sprint(names) != want {
		t.Errorf("members = %v, want %v (turn order)", names, want)
	}

	write(t, id, a)
	write(t, id, b)
	skip(t, id, a, c) // a skip isn't a part, but it is activity
	s = findSummary(t, a, id)
	if s.PartCount != 2 {
		t.Errorf("partCount = %d, want 2 (the skip doesn't count)", s.PartCount)
	}
	if !s.LastActivityAt.After(s.CreatedAt) {
		t.Errorf("lastActivityAt %v isn't after the creation %v", s.LastActivityAt, s.CreatedAt)
	}
	if s.Opening != nil || s.Authors != nil {
		t.Errorf("active story: opening %v, authors %v, want neither (no text in the list)", s.Opening, s.Authors)
	}

	if err := db.EndStory(ctx, id, a.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	s = findSummary(t, c, id)
	if s.Opening == nil || *s.Opening != "turn 1" {
		t.Errorf("finished: opening = %v, want the first part", s.Opening)
	}
	if s.FinishedAt == nil || s.LastActivityAt.Before(*s.FinishedAt) {
		t.Errorf("finished: lastActivityAt %v, want at least finishedAt %v", s.LastActivityAt, s.FinishedAt)
	}
}

func TestListNeverSendsBlindText(t *testing.T) {
	testdb.Setup(t)
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newBlindStory(t, a, 1)
	join(t, token, b)
	write(t, id, a)
	write(t, id, b)
	if s := findSummary(t, b, id); s.Opening != nil || s.PartCount != 2 {
		t.Errorf("blind story: opening %v, partCount %d, want no text and 2", s.Opening, s.PartCount)
	}
}

func TestListAuthorsOfFinishedStory(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b, c, d := newUser(t, "a"), newUser(t, "b"), newUser(t, "c"), newUser(t, "d")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	join(t, token, d)
	write(t, id, a)
	write(t, id, b)
	skip(t, id, a, c)
	write(t, id, d)
	remove(t, id, a, b, false) // wrote: stays in the byline
	remove(t, id, a, c, true)  // only skipped: leaves it
	if err := db.EndStory(ctx, id, a.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}

	// The same byline as the story itself (TestAuthorsIncludeRemovedWriters).
	full, err := db.GetStoryForMember(ctx, id, a.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	if got, want := fmt.Sprint(findSummary(t, a, id).Authors), fmt.Sprint(full.Authors); got != want {
		t.Errorf("list authors = %v, want the story's byline %v", got, want)
	}
}

func TestShorten(t *testing.T) {
	long := strings.Repeat("çay ", 50) // 200 characters, 2 bytes for each ç
	got := db.Shorten(long, 140)
	if n := utf8.RuneCountInString(got); n > 141 || !strings.HasSuffix(got, "…") {
		t.Errorf("Shorten: %d characters (%q), want at most 140 plus …", n, got)
	}
	if strings.HasSuffix(got, " …") || strings.Contains(got, "  ") {
		t.Errorf("Shorten: %q should cut at a word break, without a trailing space", got)
	}
	if got := db.Shorten("short\nline", 140); got != "short line" {
		t.Errorf("Shorten(short text) = %q, want it whole, on one line", got)
	}
}

func TestShareStory(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host, friend, stranger := newUser(t, "host"), newUser(t, "friend"), newUser(t, "stranger")
	id, token := newStory(t, host)
	join(t, token, friend)
	write(t, id, host)

	if _, err := db.ShareStory(ctx, id, host.ID, testdb.UniqueName("share")); !errors.Is(err, db.ErrStoryNotFinished) {
		t.Errorf("share an active story: got %v, want ErrStoryNotFinished", err)
	}
	if err := db.EndStory(ctx, id, host.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	if _, err := db.ShareStory(ctx, id, stranger.ID, testdb.UniqueName("share")); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("non-member shares: got %v, want ErrStoryNotFound", err)
	}

	// Any member can share, and sharing again returns the same link.
	first := testdb.UniqueName("share")
	got, err := db.ShareStory(ctx, id, friend.ID, first)
	if err != nil || got != first {
		t.Fatalf("friend shares: got (%q, %v), want (%q, nil)", got, err, first)
	}
	again, err := db.ShareStory(ctx, id, host.ID, testdb.UniqueName("share"))
	if err != nil || again != first {
		t.Errorf("share again: got (%q, %v), want the first token %q", again, err, first)
	}

	// Anyone can read it by the token, members or not.
	s, err := db.GetSharedStory(ctx, first)
	if err != nil {
		t.Fatalf("GetSharedStory: %v", err)
	}
	if s.ID != id || len(s.Members) != 2 || len(s.Contributions) != 1 || s.ShareToken == nil || *s.ShareToken != first {
		t.Errorf("shared story: %+v", s)
	}
	if _, err := db.GetSharedStory(ctx, testdb.UniqueName("nope")); !errors.Is(err, db.ErrShareNotFound) {
		t.Errorf("unknown token: got %v, want ErrShareNotFound", err)
	}
	// The read link is not an invite link.
	if _, _, err := db.JoinByInvite(ctx, first, stranger.ID); !errors.Is(err, db.ErrInviteNotFound) {
		t.Errorf("join with the share token: got %v, want ErrInviteNotFound", err)
	}
}

func TestShareTokenOnlyOnFinishedStories(t *testing.T) {
	testdb.Setup(t)
	id, _ := newStory(t, newUser(t, "host"))
	_, err := db.DB.Exec(context.Background(),
		`UPDATE stories SET share_token = $2 WHERE id = $1`, id, testdb.UniqueName("share"))
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "stories_share_token_check" {
		t.Errorf("share token on an active story: got %v, want a stories_share_token_check violation", err)
	}
}

// dropMember deletes a member row directly, to leave a gap in the
// positions the way removing a member does. It must not be the member
// whose turn it is (the real removal passes the turn on first).
func dropMember(t *testing.T, storyID int64, u db.User) {
	t.Helper()
	if _, err := db.DB.Exec(context.Background(),
		`DELETE FROM story_members WHERE story_id = $1 AND user_id = $2`, storyID, u.ID); err != nil {
		t.Fatalf("drop %s: %v", u.Username, err)
	}
}

// positions returns the story's member positions by username.
func positions(t *testing.T, storyID int64, as db.User) map[string]int {
	t.Helper()
	s, err := db.GetStoryForMember(context.Background(), storyID, as.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	out := map[string]int{}
	for _, m := range s.Members {
		out[m.Username] = m.Position
	}
	return out
}

// Positions 1, 3, 4: the turn goes to the next remaining position, and
// wraps from the highest back to the lowest.
func TestTurnOrderWithGapInTheMiddle(t *testing.T) {
	testdb.Setup(t)
	a, b, c, d := newUser(t, "a"), newUser(t, "b"), newUser(t, "c"), newUser(t, "d")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	join(t, token, d)
	dropMember(t, id, b)

	for round := 0; round < 2; round++ {
		write(t, id, a)
		write(t, id, c)
		write(t, id, d)
	}
}

// Positions 1, 2, 4: after the gap the turn reaches 4, and from 4 it
// wraps to 1 (not "4 mod 3 + 1" = 2).
func TestTurnOrderWithGapBeforeTheLast(t *testing.T) {
	testdb.Setup(t)
	a, b, c, d := newUser(t, "a"), newUser(t, "b"), newUser(t, "c"), newUser(t, "d")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	join(t, token, d)
	dropMember(t, id, c)

	for round := 0; round < 2; round++ {
		write(t, id, a)
		write(t, id, b)
		write(t, id, d)
	}
}

// With positions 1 and 3, a newcomer gets 4: "count + 1" would be 3,
// which is taken.
func TestJoinAfterGapGoesToTheEnd(t *testing.T) {
	testdb.Setup(t)
	a, b, c, e := newUser(t, "a"), newUser(t, "b"), newUser(t, "c"), newUser(t, "e")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	dropMember(t, id, b)

	join(t, token, e)
	if got := positions(t, id, a)[e.Username]; got != 4 {
		t.Errorf("newcomer position = %d, want 4", got)
	}
	write(t, id, a)
	write(t, id, c)
	write(t, id, e)
	write(t, id, a)
}

// skip makes the host skip the current turn, and checks it was `want`'s.
func skip(t *testing.T, storyID int64, host, want db.User) {
	t.Helper()
	turn := currentTurn(t, storyID, host)
	if turn.UserID != want.ID {
		t.Fatalf("turn %d: it's user %d's turn, want %s (%d)", turn.Number, turn.UserID, want.Username, want.ID)
	}
	if err := db.SkipTurn(context.Background(), storyID, host.ID, turn.Number); err != nil {
		t.Fatalf("skip turn %d of %s: %v", turn.Number, want.Username, err)
	}
}

func TestSkipTurn(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)

	write(t, id, a)   // turn 1
	skip(t, id, a, b) // turn 2: B is skipped
	write(t, id, c)   // turn 3
	skip(t, id, a, a) // turn 4: the host skips their own turn
	write(t, id, b)   // turn 5

	// The skipped member's late write (still for turn 2) is stale.
	if _, err := db.AddContribution(ctx, id, b.ID, 2, "late"); !errors.Is(err, db.ErrTurnTaken) {
		t.Errorf("late write after a skip: got %v, want ErrTurnTaken", err)
	}

	s, err := db.GetStoryForMember(ctx, id, a.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	// Skips aren't contributions; the turn numbers keep counting them.
	var turns []int
	for _, c := range s.Contributions {
		turns = append(turns, c.Turn)
	}
	if fmt.Sprint(turns) != "[1 3 5]" {
		t.Errorf("contribution turns = %v, want [1 3 5]", turns)
	}
	if turn := s.CurrentTurn(); turn == nil || *turn != (db.Turn{Number: 6, UserID: c.ID}) {
		t.Errorf("current turn = %+v, want turn 6 for C", turn)
	}

	var skips int
	if err := db.DB.QueryRow(ctx,
		`SELECT COUNT(*) FROM contributions WHERE story_id = $1 AND skipped AND text IS NULL`,
		id).Scan(&skips); err != nil {
		t.Fatalf("count skips: %v", err)
	}
	if skips != 2 {
		t.Errorf("skip rows = %d, want 2", skips)
	}
}

func TestSkipTurnRules(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host, friend, stranger := newUser(t, "host"), newUser(t, "friend"), newUser(t, "stranger")
	id, token := newStory(t, host)
	join(t, token, friend)

	if err := db.SkipTurn(ctx, id, friend.ID, 1); !errors.Is(err, db.ErrNotHost) {
		t.Errorf("member skips: got %v, want ErrNotHost", err)
	}
	if err := db.SkipTurn(ctx, id, stranger.ID, 1); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("non-member skips: got %v, want ErrStoryNotFound", err)
	}
	if err := db.SkipTurn(ctx, id, host.ID, 2); !errors.Is(err, db.ErrTurnTaken) {
		t.Errorf("future turn: got %v, want ErrTurnTaken", err)
	}
	skip(t, id, host, host)
	// The same skip again (a double click) doesn't skip the friend too.
	if err := db.SkipTurn(ctx, id, host.ID, 1); !errors.Is(err, db.ErrTurnTaken) {
		t.Errorf("repeated skip: got %v, want ErrTurnTaken", err)
	}
	if got := currentTurn(t, id, host); got != (db.Turn{Number: 2, UserID: friend.ID}) {
		t.Errorf("current turn = %+v, want turn 2 for the friend", got)
	}

	if err := db.EndStory(ctx, id, host.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	if err := db.SkipTurn(ctx, id, host.ID, 2); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("finished story: got %v, want ErrStoryFinished", err)
	}
}

// A skip row has no text, and a written turn always has text.
func TestSkippedTextConstraint(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host := newUser(t, "host")
	id, _ := newStory(t, host)

	for _, tc := range []struct {
		name string
		sql  string
	}{
		{"skip with text", `INSERT INTO contributions (story_id, author_id, text, turn_number, skipped) VALUES ($1, $2, 'x', 1, true)`},
		{"turn without text", `INSERT INTO contributions (story_id, author_id, turn_number) VALUES ($1, $2, 1)`},
	} {
		_, err := db.DB.Exec(ctx, tc.sql, id, host.ID)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != "contributions_skipped_text_check" {
			t.Errorf("%s: got %v, want a contributions_skipped_text_check violation", tc.name, err)
		}
	}
}

// remove has the host remove target, and returns whether target held
// the turn.
func remove(t *testing.T, storyID int64, host, target db.User, block bool) bool {
	t.Helper()
	heldTurn, err := db.RemoveMember(context.Background(), storyID, host.ID, target.ID, block)
	if err != nil {
		t.Fatalf("remove %s: %v", target.Username, err)
	}
	return heldTurn
}

func TestRemoveTurnHolderPassesTheTurn(t *testing.T) {
	testdb.Setup(t)
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	write(t, id, a)

	if !remove(t, id, a, b, false) { // B had the turn
		t.Error("removing B: heldTurn = false, want true")
	}
	write(t, id, c) // turn 2 goes to C
	write(t, id, a)

	// The last position holding the turn wraps round to the first.
	if !remove(t, id, a, c, false) { // C has the turn now (A wrote last)
		t.Error("removing C: heldTurn = false, want true")
	}
	write(t, id, a)
}

func TestRemoveOtherMemberKeepsTheTurn(t *testing.T) {
	testdb.Setup(t)
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	write(t, id, a)

	if remove(t, id, a, c, false) { // B has the turn and keeps it
		t.Error("removing C: heldTurn = true, want false")
	}
	write(t, id, b)
	write(t, id, a)
	write(t, id, b)
}

func TestRemovedMemberLosesAccess(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host, friend := newUser(t, "host"), newUser(t, "friend")
	id, token := newStory(t, host)
	join(t, token, friend)
	write(t, id, host)
	write(t, id, friend)
	remove(t, id, host, friend, false)

	if _, err := db.GetStoryForMember(ctx, id, friend.ID); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("GetStoryForMember: got %v, want ErrStoryNotFound", err)
	}
	if _, err := db.AddContribution(ctx, id, friend.ID, 3, "hi"); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("AddContribution: got %v, want ErrStoryNotFound", err)
	}
	if err := db.SkipTurn(ctx, id, friend.ID, 3); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("SkipTurn: got %v, want ErrStoryNotFound", err)
	}
	list, err := db.ListStoriesForUser(ctx, friend.ID)
	if err != nil {
		t.Fatalf("ListStoriesForUser: %v", err)
	}
	for _, s := range list {
		if s.ID == id {
			t.Errorf("story %d still in the removed member's list", id)
		}
	}

	// Their turn stays, under their name.
	s, err := db.GetStoryForMember(ctx, id, host.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	if len(s.Contributions) != 2 || s.Contributions[1].Author != (db.UserRef{ID: friend.ID, Username: friend.Username}) {
		t.Errorf("contributions = %+v, want turn 2 still by %s", s.Contributions, friend.Username)
	}
	if len(s.Members) != 1 {
		t.Errorf("members = %+v, want only the host", s.Members)
	}

	// Not even after the story is finished (the library).
	if err := db.EndStory(ctx, id, host.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	if _, err := db.ShareStory(ctx, id, friend.ID, testdb.UniqueName("share")); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("ShareStory: got %v, want ErrStoryNotFound", err)
	}
	if _, err := db.GetStoryForMember(ctx, id, friend.ID); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("finished: GetStoryForMember: got %v, want ErrStoryNotFound", err)
	}
}

func TestRejoinAfterRemoval(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	write(t, id, a)

	remove(t, id, a, b, false) // allowed to rejoin
	storyID, already, err := db.JoinByInvite(ctx, token, b.ID)
	if err != nil || storyID != id || already {
		t.Fatalf("rejoin: got (%d, %v, %v), want (%d, false, nil)", storyID, already, err, id)
	}
	// B is now after C: positions 1 (A), 3 (C), 4 (B).
	if got := positions(t, id, a); got[b.Username] != 4 || got[c.Username] != 3 {
		t.Errorf("positions = %v, want C at 3 and B at 4", got)
	}
	write(t, id, c)
	write(t, id, b)
	write(t, id, a)
	write(t, id, c)
}

func TestBlockedMemberCantRejoin(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host, friend, other := newUser(t, "host"), newUser(t, "friend"), newUser(t, "other")
	id, token := newStory(t, host)
	join(t, token, friend)
	join(t, token, other)

	remove(t, id, host, friend, true)
	if _, _, err := db.JoinByInvite(ctx, token, friend.ID); !errors.Is(err, db.ErrJoinBlocked) {
		t.Errorf("blocked rejoin: got %v, want ErrJoinBlocked", err)
	}
	if _, err := db.GetStoryForMember(ctx, id, friend.ID); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("blocked: GetStoryForMember: got %v, want ErrStoryNotFound", err)
	}
	// Also after the story has finished.
	if err := db.EndStory(ctx, id, host.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	if _, _, err := db.JoinByInvite(ctx, token, friend.ID); !errors.Is(err, db.ErrJoinBlocked) {
		t.Errorf("blocked rejoin after the end: got %v, want ErrJoinBlocked", err)
	}
}

func TestRemoveMemberRules(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	host, friend, stranger := newUser(t, "host"), newUser(t, "friend"), newUser(t, "stranger")
	id, token := newStory(t, host)
	join(t, token, friend)

	if _, err := db.RemoveMember(ctx, id, friend.ID, host.ID, false); !errors.Is(err, db.ErrNotHost) {
		t.Errorf("member removes the host: got %v, want ErrNotHost", err)
	}
	if _, err := db.RemoveMember(ctx, id, stranger.ID, friend.ID, false); !errors.Is(err, db.ErrStoryNotFound) {
		t.Errorf("non-member removes: got %v, want ErrStoryNotFound", err)
	}
	if _, err := db.RemoveMember(ctx, id, host.ID, host.ID, false); !errors.Is(err, db.ErrCannotRemoveHost) {
		t.Errorf("host removes themselves: got %v, want ErrCannotRemoveHost", err)
	}
	if _, err := db.RemoveMember(ctx, id, host.ID, stranger.ID, true); !errors.Is(err, db.ErrMemberNotFound) {
		t.Errorf("remove a non-member: got %v, want ErrMemberNotFound", err)
	}
	// Blocking a non-member must not have recorded a block.
	if _, _, err := db.JoinByInvite(ctx, token, stranger.ID); err != nil {
		t.Errorf("stranger joins after a failed remove: %v", err)
	}

	remove(t, id, host, friend, false)
	if _, err := db.RemoveMember(ctx, id, host.ID, friend.ID, false); !errors.Is(err, db.ErrMemberNotFound) {
		t.Errorf("remove twice: got %v, want ErrMemberNotFound", err)
	}

	if err := db.EndStory(ctx, id, host.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	if _, err := db.RemoveMember(ctx, id, host.ID, stranger.ID, false); !errors.Is(err, db.ErrStoryFinished) {
		t.Errorf("finished story: got %v, want ErrStoryFinished", err)
	}
}

// Several removals and rejoins in a row keep the order consistent.
func TestTurnOrderAfterRemovalsAndRejoins(t *testing.T) {
	testdb.Setup(t)
	a, b, c, d := newUser(t, "a"), newUser(t, "b"), newUser(t, "c"), newUser(t, "d")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	join(t, token, d)

	write(t, id, a)
	write(t, id, b)
	remove(t, id, a, c, false) // C had the turn: D is next
	write(t, id, d)
	join(t, token, c)          // C rejoins at the end: A, B, D, C
	remove(t, id, a, b, false) // A, D, C
	write(t, id, a)
	write(t, id, d)
	write(t, id, c)
	join(t, token, b) // B rejoins at the end: A, D, C, B
	skip(t, id, a, a)
	write(t, id, d)
	write(t, id, c)
	write(t, id, b)
	write(t, id, a)
}

func TestAuthorsIncludeRemovedWriters(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b, c, d := newUser(t, "a"), newUser(t, "b"), newUser(t, "c"), newUser(t, "d")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	join(t, token, d)

	write(t, id, a)
	write(t, id, b)
	skip(t, id, a, c) // C never writes
	write(t, id, d)
	remove(t, id, a, b, false) // wrote: stays in the byline
	remove(t, id, a, c, true)  // only skipped: leaves the byline

	s, err := db.GetStoryForMember(ctx, id, a.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	var names []string
	for _, u := range s.Authors {
		names = append(names, u.Username)
	}
	want := fmt.Sprint([]string{a.Username, d.Username, b.Username})
	if fmt.Sprint(names) != want {
		t.Errorf("authors = %v, want %v (members first, then removed writers)", names, want)
	}
}

// newBlindStory creates a blind "chars 280" story hosted by host, where
// members see the last n written turns.
func newBlindStory(t *testing.T, host db.User, n int) (id int64, token string) {
	t.Helper()
	token = testdb.UniqueName("invite")
	limit := 280
	id, err := db.CreateStory(context.Background(), db.NewStory{
		HostID: host.ID, Title: "Blind story", LimitType: db.LimitChars, LimitChars: &limit,
		Visibility: db.VisibilityBlind, BlindWindow: &n, InviteToken: token,
	})
	if err != nil {
		t.Fatalf("CreateStory: %v", err)
	}
	return id, token
}

// visible loads the story as `as` and returns the turn numbers of the
// contributions they can see, and how many are hidden.
func visible(t *testing.T, storyID int64, as db.User) (turns []int, hidden int) {
	t.Helper()
	s, err := db.GetStoryForMember(context.Background(), storyID, as.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember as %s: %v", as.Username, err)
	}
	return contributionTurns(s), s.HiddenCount
}

func contributionTurns(s db.Story) []int {
	turns := []int{}
	for _, c := range s.Contributions {
		turns = append(turns, c.Turn)
	}
	return turns
}

func TestBlindWindow(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	a, b, c, d := newUser(t, "a"), newUser(t, "b"), newUser(t, "c"), newUser(t, "d")
	id, token := newBlindStory(t, a, 2)
	join(t, token, b)
	join(t, token, c)

	write(t, id, a)   // 1
	write(t, id, b)   // 2
	write(t, id, c)   // 3: C's only text
	skip(t, id, a, a) // 4
	write(t, id, b)   // 5
	skip(t, id, a, c) // 6
	write(t, id, a)   // 7
	skip(t, id, a, b) // 8: the latest turn is a skip

	// The window is the last 2 *written* turns: skips (4, 6, 8) don't use
	// it up, and everyone, the host included, sees the same.
	for _, u := range []db.User{a, b, c} {
		turns, hidden := visible(t, id, u)
		if fmt.Sprint(turns) != "[5 7]" || hidden != 3 {
			t.Errorf("as %s: turns %v, %d hidden; want [5 7], 3 hidden", u.Username, turns, hidden)
		}
	}
	// The next turn still counts the skips.
	if turn := currentTurn(t, id, a); turn.Number != 9 {
		t.Errorf("next turn = %d, want 9", turn.Number)
	}

	// C's text is all hidden, but once removed, C stays in the byline:
	// it's built before the window is applied.
	remove(t, id, a, c, false)
	s, err := db.GetStoryForMember(ctx, id, a.ID)
	if err != nil {
		t.Fatalf("GetStoryForMember: %v", err)
	}
	var names []string
	for _, u := range s.Authors {
		names = append(names, u.Username)
	}
	if want := fmt.Sprint([]string{a.Username, b.Username, c.Username}); fmt.Sprint(names) != want {
		t.Errorf("authors = %v, want %v", names, want)
	}

	// A newcomer sees only the window too.
	join(t, token, d)
	if turns, hidden := visible(t, id, d); fmt.Sprint(turns) != "[5 7]" || hidden != 3 {
		t.Errorf("newcomer: turns %v, %d hidden; want [5 7], 3 hidden", turns, hidden)
	}

	// Once it's finished, everything shows, to members and on the share link.
	if err := db.EndStory(ctx, id, a.ID); err != nil {
		t.Fatalf("EndStory: %v", err)
	}
	if turns, hidden := visible(t, id, b); fmt.Sprint(turns) != "[1 2 3 5 7]" || hidden != 0 {
		t.Errorf("finished: turns %v, %d hidden; want [1 2 3 5 7], 0 hidden", turns, hidden)
	}
	shareToken, err := db.ShareStory(ctx, id, a.ID, testdb.UniqueName("share"))
	if err != nil {
		t.Fatalf("ShareStory: %v", err)
	}
	shared, err := db.GetSharedStory(ctx, shareToken)
	if err != nil {
		t.Fatalf("GetSharedStory: %v", err)
	}
	if turns := contributionTurns(shared); fmt.Sprint(turns) != "[1 2 3 5 7]" || shared.HiddenCount != 0 {
		t.Errorf("shared: turns %v, %d hidden; want [1 2 3 5 7], 0 hidden", turns, shared.HiddenCount)
	}
}

func TestBlindWindowNotFullYet(t *testing.T) {
	testdb.Setup(t)
	a, b := newUser(t, "a"), newUser(t, "b")
	id, token := newBlindStory(t, a, 3)
	join(t, token, b)

	if turns, hidden := visible(t, id, a); len(turns) != 0 || hidden != 0 {
		t.Errorf("empty story: turns %v, %d hidden; want none", turns, hidden)
	}
	write(t, id, a)
	skip(t, id, a, b)
	write(t, id, a)
	if turns, hidden := visible(t, id, b); fmt.Sprint(turns) != "[1 3]" || hidden != 0 {
		t.Errorf("turns %v, %d hidden; want [1 3], 0 hidden", turns, hidden)
	}
}

func TestFullStoryShowsEverything(t *testing.T) {
	testdb.Setup(t)
	a := newUser(t, "a")
	id, _ := newStory(t, a)
	for range 12 {
		write(t, id, a)
	}
	if turns, hidden := visible(t, id, a); len(turns) != 12 || hidden != 0 {
		t.Errorf("turns %v, %d hidden; want all 12, 0 hidden", turns, hidden)
	}
}

func TestMemberIDs(t *testing.T) {
	testdb.Setup(t)
	a, b, c := newUser(t, "a"), newUser(t, "b"), newUser(t, "c")
	id, token := newStory(t, a)
	join(t, token, b)
	join(t, token, c)
	remove(t, id, a, b, false)

	got, err := db.MemberIDs(context.Background(), id)
	if err != nil {
		t.Fatalf("MemberIDs: %v", err)
	}
	// In turn order, without the removed member.
	if want := []int64{a.ID, c.ID}; !slices.Equal(got, want) {
		t.Errorf("MemberIDs = %v, want %v", got, want)
	}

	got, err = db.MemberIDs(context.Background(), id+1000000)
	if err != nil || len(got) != 0 {
		t.Errorf("unknown story: %v, %v; want none", got, err)
	}
}
