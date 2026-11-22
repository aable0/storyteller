package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Contribution limit types (stories.limit_type).
const (
	LimitWord     = "word"
	LimitSentence = "sentence"
	LimitChars    = "chars"
)

// Story statuses (stories.status).
const (
	StatusActive   = "active"
	StatusFinished = "finished"
)

// Visibility modes (stories.visibility). In a blind story, members see
// only the last BlindWindow written contributions until it's finished.
const (
	VisibilityFull  = "full"
	VisibilityBlind = "blind"
)

// Errors returned by the story functions. Handlers check them with
// errors.Is and turn each into its own API error code.
var (
	// ErrStoryNotFound: no such story, or the user isn't a member of it.
	// The two cases are deliberately the same, so non-members can't find
	// out which story IDs exist.
	ErrStoryNotFound  = errors.New("story not found")
	ErrInviteNotFound = errors.New("invite not found")
	ErrStoryFinished  = errors.New("story is finished")
	ErrNotYourTurn    = errors.New("not your turn")
	// ErrTurnTaken: the contribution was written for a turn that's no
	// longer the current one (e.g. sent twice, or from a stale page).
	ErrTurnTaken = errors.New("turn already taken")
	ErrNotHost   = errors.New("only the host can do this")
	// ErrStoryNotFinished: only finished stories can be shared.
	ErrStoryNotFinished = errors.New("story is not finished")
	// ErrShareNotFound: no finished story has this share token.
	ErrShareNotFound = errors.New("shared story not found")
	// ErrMemberNotFound: the user to remove isn't a member of the story.
	ErrMemberNotFound = errors.New("member not found")
	// ErrCannotRemoveHost: the host can't be removed from their story.
	ErrCannotRemoveHost = errors.New("the host can't be removed")
	// ErrJoinBlocked: the host removed this user and blocked them.
	ErrJoinBlocked = errors.New("blocked from this story")
	// ErrContributionNotFound: the story has no written contribution
	// with that turn number that the user may see (it doesn't exist, was
	// skipped, or blind mode hides it).
	ErrContributionNotFound = errors.New("contribution not found")
	// ErrNotYourContribution: only a contribution's author can edit it.
	ErrNotYourContribution = errors.New("not your contribution")
	// ErrEditUnchanged: the new text is the same as the current one.
	ErrEditUnchanged = errors.New("edit changes nothing")
	// ErrEditRequestNotFound: no pending edit request with that ID in
	// the story (unknown, already decided, replaced, or dropped).
	ErrEditRequestNotFound = errors.New("edit request not found")
)

// UserRef is the public part of a user, as shown next to stories.
type UserRef struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

// StorySummary is one entry of a user's story list.
type StorySummary struct {
	ID         int64      `json:"id"`
	Title      string     `json:"title"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"createdAt"`
	FinishedAt *time.Time `json:"finishedAt"`
	// TurnHolder is the member who writes next, or nil once the story
	// is finished. The dashboard uses it for its "your turn" badges.
	TurnHolder *UserRef `json:"turnHolder"`
	// Members are the current members, in turn order.
	Members []UserRef `json:"members"`
	// PartCount is how many turns were written (skips don't count).
	PartCount int `json:"partCount"`
	// LastActivityAt is when anything last happened: the story was
	// made, a turn was written or skipped, a part was edited, or the
	// story ended.
	LastActivityAt time.Time `json:"lastActivityAt"`
	// Authors (the byline) and Opening (the start of the first part)
	// are only set for finished stories, for the library's cards. An
	// active story's list entry never carries any of its text, so
	// blind mode can't leak through it.
	Authors []UserRef `json:"authors,omitempty"`
	Opening *string   `json:"opening,omitempty"`
}

// openingLength is how many characters of the first part a finished
// story's list entry carries.
const openingLength = 140

// Member is a story member, in turn order.
type Member struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Position int    `json:"position"`
}

// Contribution is one turn's text. Skipped turns aren't Contributions:
// they have no text, and no API response includes them.
type Contribution struct {
	Turn      int       `json:"turn"`
	Author    UserRef   `json:"author"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
	// EditedAt is when the text was last changed by an edit, or nil if
	// it never was.
	EditedAt *time.Time `json:"editedAt"`
}

// Story is a whole story: its settings, members and contributions.
// InviteToken, ShareToken and TurnPosition are tagged json:"-": the
// handler decides who sees the tokens, and sends the current turn in a
// friendlier shape.
type Story struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Status      string     `json:"status"`
	LimitType   string     `json:"limitType"`
	LimitChars  *int       `json:"limitChars"` // nil unless LimitType is LimitChars
	Visibility  string     `json:"visibility"`
	BlindWindow *int       `json:"blindWindow"` // nil unless Visibility is VisibilityBlind
	Host        UserRef    `json:"host"`
	CreatedAt   time.Time  `json:"createdAt"`
	FinishedAt  *time.Time `json:"finishedAt"`
	Members     []Member   `json:"members"`
	// Contributions are the written turns the viewer may see: all of
	// them, except in an active blind story (see applyBlindWindow).
	Contributions []Contribution `json:"contributions"`
	// HiddenCount is how many written turns blind mode leaves out of
	// Contributions: 0 for a full story or a finished one.
	HiddenCount int `json:"hiddenCount"`
	// Authors is the byline: the members in turn order, then anyone
	// who was removed but wrote at least one turn (see bylineAuthors).
	Authors []UserRef `json:"authors"`
	// EditRequests are the latest edit request for each contribution
	// that has one, in turn order, loaded only while the story is active.
	// A request whose contribution the viewer can't see has no
	// ProposedText (see hideRequestText). Tagged json:"-": requests
	// belong to their requester and the host, so the handler decides who
	// gets which (fail closed if it forgets).
	EditRequests []EditRequest `json:"-"`
	InviteToken  string        `json:"-"`
	ShareToken   *string       `json:"-"` // nil until a member shares the finished story
	TurnPosition int           `json:"-"`
	// NextTurn is the number the next turn gets: one more than the
	// highest turn number so far. It's loaded rather than counted from
	// Contributions, which won't always hold every turn.
	NextTurn int `json:"-"`
}

// Turn says which turn is next and who writes it.
type Turn struct {
	Number int   `json:"number"`
	UserID int64 `json:"userId"`
}

// CurrentTurn returns the next turn, or nil once the story is finished.
func (s Story) CurrentTurn() *Turn {
	if s.Status != StatusActive {
		return nil
	}
	for _, m := range s.Members {
		if m.Position == s.TurnPosition {
			return &Turn{Number: s.NextTurn, UserID: m.ID}
		}
	}
	// Can't happen: every write that changes the members or the turn
	// keeps turn_position pointing at a current member (see advanceTurn).
	return nil
}

// NewStory holds what's needed to create a story.
type NewStory struct {
	HostID      int64
	Title       string
	LimitType   string
	LimitChars  *int
	Visibility  string
	BlindWindow *int // only for VisibilityBlind
	InviteToken string
}

// CreateStory inserts a story and makes the host its first member
// (position 1, so the host takes the first turn). It returns the new ID.
func CreateStory(ctx context.Context, s NewStory) (int64, error) {
	var id int64
	// Both inserts happen in one transaction: there's never a story
	// without its host as a member.
	err := pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO stories (host_id, title, limit_type, limit_chars, visibility, blind_window, invite_token)
			 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			s.HostID, s.Title, s.LimitType, s.LimitChars, s.Visibility, s.BlindWindow, s.InviteToken).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert story: %w", err)
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO story_members (story_id, user_id, position) VALUES ($1, $2, 1)`,
			id, s.HostID)
		if err != nil {
			return fmt.Errorf("insert host as member: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("create story: %w", err)
	}
	return id, nil
}

// ListStoriesForUser returns the stories the user is a member of,
// newest first, each with whose turn it is, its members, how many parts
// it has and when it last changed. Finished stories also get their
// byline and the start of their text.
func ListStoriesForUser(ctx context.Context, userID int64) ([]StorySummary, error) {
	// The turn holder is the member at the story's turn_position. The
	// LEFT JOINs leave tu.id and tu.username NULL for a finished story,
	// where nobody has the turn. GREATEST skips NULLs (no parts yet, no
	// edits, not finished).
	rows, err := DB.Query(ctx,
		`SELECT s.id, s.title, s.status, s.created_at, s.finished_at, tu.id, tu.username,
		        (SELECT count(*) FROM contributions c WHERE c.story_id = s.id AND NOT c.skipped),
		        GREATEST(s.created_at, s.finished_at,
		                 (SELECT max(GREATEST(c.created_at, c.edited_at)) FROM contributions c WHERE c.story_id = s.id)),
		        CASE WHEN s.status = 'finished' THEN
		            (SELECT c.text FROM contributions c WHERE c.story_id = s.id AND NOT c.skipped
		             ORDER BY c.turn_number LIMIT 1)
		        END
		 FROM stories s
		 JOIN story_members m ON m.story_id = s.id
		 LEFT JOIN story_members tm
		        ON tm.story_id = s.id AND tm.position = s.turn_position AND s.status = 'active'
		 LEFT JOIN users tu ON tu.id = tm.user_id
		 WHERE m.user_id = $1
		 ORDER BY s.created_at DESC, s.id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list stories: %w", err)
	}
	stories, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (StorySummary, error) {
		s := StorySummary{Members: []UserRef{}}
		var holderID *int64
		var holderName *string
		err := row.Scan(&s.ID, &s.Title, &s.Status, &s.CreatedAt, &s.FinishedAt, &holderID, &holderName,
			&s.PartCount, &s.LastActivityAt, &s.Opening)
		if holderID != nil && holderName != nil {
			s.TurnHolder = &UserRef{ID: *holderID, Username: *holderName}
		}
		if s.Opening != nil {
			opening := shorten(*s.Opening, openingLength)
			s.Opening = &opening
		}
		return s, err
	})
	if err != nil {
		return nil, fmt.Errorf("list stories: %w", err)
	}
	if len(stories) == 0 {
		return stories, nil
	}

	byID := make(map[int64]*StorySummary, len(stories))
	ids := make([]int64, 0, len(stories))
	for i := range stories {
		byID[stories[i].ID] = &stories[i]
		ids = append(ids, stories[i].ID)
	}
	if err := addSummaryMembers(ctx, ids, byID); err != nil {
		return nil, err
	}
	if err := addSummaryAuthors(ctx, ids, byID); err != nil {
		return nil, err
	}
	return stories, nil
}

// addSummaryMembers fills in every listed story's members, in turn
// order, with one query for the whole list.
func addSummaryMembers(ctx context.Context, ids []int64, byID map[int64]*StorySummary) error {
	rows, err := DB.Query(ctx,
		`SELECT m.story_id, u.id, u.username
		 FROM story_members m JOIN users u ON u.id = m.user_id
		 WHERE m.story_id = ANY($1)
		 ORDER BY m.story_id, m.position`, ids)
	if err != nil {
		return fmt.Errorf("list story members: %w", err)
	}
	var storyID int64
	var u UserRef
	_, err = pgx.ForEachRow(rows, []any{&storyID, &u.ID, &u.Username}, func() error {
		s := byID[storyID]
		s.Members = append(s.Members, u)
		return nil
	})
	if err != nil {
		return fmt.Errorf("list story members: %w", err)
	}
	return nil
}

// addSummaryAuthors fills in the byline of every finished story in the
// list (see bylineAuthors): its members, then removed members who
// wrote, in the order they first wrote. Only each author's first part
// is read, not the whole text.
func addSummaryAuthors(ctx context.Context, ids []int64, byID map[int64]*StorySummary) error {
	rows, err := DB.Query(ctx,
		`SELECT story_id, author_id, username FROM (
		     SELECT DISTINCT ON (c.story_id, c.author_id) c.story_id, c.author_id, u.username, c.turn_number
		     FROM contributions c
		     JOIN stories s ON s.id = c.story_id
		     JOIN users u ON u.id = c.author_id
		     WHERE c.story_id = ANY($1) AND s.status = 'finished' AND NOT c.skipped
		     ORDER BY c.story_id, c.author_id, c.turn_number
		 ) first_parts
		 ORDER BY story_id, turn_number`, ids)
	if err != nil {
		return fmt.Errorf("list story authors: %w", err)
	}
	writers := make(map[int64][]Contribution)
	var storyID int64
	var author UserRef
	_, err = pgx.ForEachRow(rows, []any{&storyID, &author.ID, &author.Username}, func() error {
		writers[storyID] = append(writers[storyID], Contribution{Author: author})
		return nil
	})
	if err != nil {
		return fmt.Errorf("list story authors: %w", err)
	}
	for _, s := range byID {
		if s.Status != StatusFinished {
			continue
		}
		members := make([]Member, len(s.Members))
		for i, m := range s.Members {
			members[i] = Member{ID: m.ID, Username: m.Username}
		}
		s.Authors = bylineAuthors(members, writers[s.ID])
	}
	return nil
}

// shorten cuts text to at most max characters (runes, not bytes), at a
// word break if there's one in the second half, and adds "…". Line
// breaks become spaces: it's shown as one line.
func shorten(text string, max int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	cut := max
	for i := max; i > max/2; i-- {
		if runes[i] == ' ' {
			cut = i
			break
		}
	}
	return strings.TrimRight(string(runes[:cut]), " ,;:") + "…"
}

// storyColumns is the SELECT list (and FROM) that loadStory scans.
// Callers add their own WHERE clause.
const storyColumns = `SELECT s.id, s.title, s.status, s.limit_type, s.limit_chars, s.visibility, s.blind_window,
        s.host_id, u.username, s.created_at, s.finished_at, s.invite_token, s.share_token, s.turn_position
 FROM stories s JOIN users u ON u.id = s.host_id`

// GetStoryForMember loads a whole story for one of its members. It
// returns ErrStoryNotFound if the story doesn't exist or the user isn't
// a member.
func GetStoryForMember(ctx context.Context, storyID, userID int64) (Story, error) {
	s, err := loadStory(ctx, storyColumns+`
		 WHERE s.id = $1
		   AND EXISTS (SELECT 1 FROM story_members WHERE story_id = s.id AND user_id = $2)`,
		storyID, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Story{}, ErrStoryNotFound
	}
	return s, err
}

// GetSharedStory loads the finished story with this share token, for
// anyone (no login needed). It returns ErrShareNotFound for an unknown
// token.
func GetSharedStory(ctx context.Context, token string) (Story, error) {
	s, err := loadStory(ctx, storyColumns+`
		 WHERE s.share_token = $1 AND s.status = 'finished'`, token)
	if errors.Is(err, pgx.ErrNoRows) {
		return Story{}, ErrShareNotFound
	}
	return s, err
}

// loadStory runs query (storyColumns plus a WHERE clause) to find one
// story, then loads its members and contributions. If no story matches
// it returns pgx.ErrNoRows, which the callers turn into their own error.
func loadStory(ctx context.Context, query string, args ...any) (Story, error) {
	var s Story
	// Four queries, read in one REPEATABLE READ transaction so they all
	// see the same moment: a contribution landing in between can't make
	// the turn number and the turn holder disagree.
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, DB, opts, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, query, args...).Scan(&s.ID, &s.Title, &s.Status, &s.LimitType,
			&s.LimitChars, &s.Visibility, &s.BlindWindow, &s.Host.ID, &s.Host.Username, &s.CreatedAt, &s.FinishedAt,
			&s.InviteToken, &s.ShareToken, &s.TurnPosition)
		if errors.Is(err, pgx.ErrNoRows) {
			return err // unwrapped, so the caller can recognise it
		}
		if err != nil {
			return fmt.Errorf("select story: %w", err)
		}

		rows, err := tx.Query(ctx,
			`SELECT u.id, u.username, m.position
			 FROM story_members m JOIN users u ON u.id = m.user_id
			 WHERE m.story_id = $1 ORDER BY m.position`, s.ID)
		if err != nil {
			return fmt.Errorf("select members: %w", err)
		}
		s.Members, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Member, error) {
			var m Member
			err := row.Scan(&m.ID, &m.Username, &m.Position)
			return m, err
		})
		if err != nil {
			return fmt.Errorf("select members: %w", err)
		}

		// Skipped turns have no text and aren't shown, so they're left
		// out; they only count towards NextTurn.
		rows, err = tx.Query(ctx,
			`SELECT c.turn_number, u.id, u.username, c.text, c.created_at, c.edited_at
			 FROM contributions c JOIN users u ON u.id = c.author_id
			 WHERE c.story_id = $1 AND NOT c.skipped ORDER BY c.turn_number`, s.ID)
		if err != nil {
			return fmt.Errorf("select contributions: %w", err)
		}
		s.Contributions, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Contribution, error) {
			var c Contribution
			err := row.Scan(&c.Turn, &c.Author.ID, &c.Author.Username, &c.Text, &c.CreatedAt, &c.EditedAt)
			return c, err
		})
		if err != nil {
			return fmt.Errorf("select contributions: %w", err)
		}

		s.NextTurn, err = nextTurn(ctx, tx, s.ID)
		if err != nil {
			return err
		}
		// The byline is built from every written turn, before blind mode
		// hides any, so a removed member whose text is hidden still
		// appears in it.
		s.Authors = bylineAuthors(s.Members, s.Contributions)

		// Edit requests only matter while the story can still change.
		if s.Status == StatusActive {
			s.EditRequests, err = latestEditRequests(ctx, tx, s.ID)
			if err != nil {
				return err
			}
		}
		applyBlindWindow(&s)
		hideRequestText(&s)
		return nil
	})
	if err != nil {
		return Story{}, err
	}
	return s, nil
}

// applyBlindWindow hides what blind mode hides: in an active blind story,
// only the last BlindWindow written turns stay in Contributions, and
// HiddenCount says how many were left out. Every story a member or a
// share link reads goes through loadStory, which calls this (and then
// hideRequestText) last, so the hidden text never leaves this package.
//
// Contributions holds written turns only (skips are filtered out in
// SQL), so skips don't use up the window. Finished stories show
// everything.
func applyBlindWindow(s *Story) {
	if hidden := blindHiddenCount(s.Visibility, s.Status, s.BlindWindow, len(s.Contributions)); hidden > 0 {
		s.Contributions = s.Contributions[hidden:]
		s.HiddenCount = hidden
	}
}

// blindHiddenCount is THE blind-mode rule: of a story's `written` turns
// (skips not counted), how many are hidden, starting from the oldest.
// applyBlindWindow uses it for what members see, and the edit functions
// use it under the row lock (see hiddenTurns), so the two can't
// disagree about which contributions are visible.
func blindHiddenCount(visibility, status string, window *int, written int) int {
	if visibility != VisibilityBlind || status != StatusActive {
		return 0
	}
	// A blind story always has a window (a CHECK rule). If one were ever
	// missing, hide everything rather than show everything.
	w := 0
	if window != nil {
		w = *window
	}
	return max(written-w, 0)
}

// bylineAuthors lists who wrote a story, for its byline: the current
// members in turn order, then removed users who wrote at least one turn,
// in the order they first wrote. A removed member's text stays in the
// story, so their name stays in the byline too. contributions must be
// the written turns only (no skips): someone who was only ever skipped
// and then removed wrote nothing.
func bylineAuthors(members []Member, contributions []Contribution) []UserRef {
	authors := make([]UserRef, 0, len(members))
	seen := make(map[int64]bool, len(members))
	for _, m := range members {
		authors = append(authors, UserRef{ID: m.ID, Username: m.Username})
		seen[m.ID] = true
	}
	for _, c := range contributions {
		if !seen[c.Author.ID] {
			authors = append(authors, c.Author)
			seen[c.Author.ID] = true
		}
	}
	return authors
}

// lockedStory is what the write functions read from a story while
// holding its row lock.
type lockedStory struct {
	hostID       int64
	status       string
	turnPosition int
	shareToken   *string
	visibility   string
	blindWindow  *int
}

// lockStory reads a story and locks its row until the transaction ends
// (SELECT ... FOR UPDATE). Every function that changes a story calls it
// first, so writes to the same story (a contribution, a join, ending it)
// happen one after another instead of interleaving. It returns
// ErrStoryNotFound if there's no such story.
func lockStory(ctx context.Context, tx pgx.Tx, storyID int64) (lockedStory, error) {
	var s lockedStory
	err := tx.QueryRow(ctx,
		`SELECT host_id, status, turn_position, share_token, visibility, blind_window
		 FROM stories WHERE id = $1 FOR UPDATE`,
		storyID).Scan(&s.hostID, &s.status, &s.turnPosition, &s.shareToken, &s.visibility, &s.blindWindow)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrStoryNotFound
	}
	if err != nil {
		return s, fmt.Errorf("lock story: %w", err)
	}
	return s, nil
}

// memberPosition returns the user's position in the story, or
// ErrStoryNotFound if they aren't a member.
func memberPosition(ctx context.Context, tx pgx.Tx, storyID, userID int64) (int, error) {
	var position int
	err := tx.QueryRow(ctx,
		`SELECT position FROM story_members WHERE story_id = $1 AND user_id = $2`,
		storyID, userID).Scan(&position)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrStoryNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("select member: %w", err)
	}
	return position, nil
}

// MemberIDs returns the user IDs of the story's current members, in
// turn order. Removed members aren't in it. An unknown story has none.
func MemberIDs(ctx context.Context, storyID int64) ([]int64, error) {
	rows, err := DB.Query(ctx,
		`SELECT user_id FROM story_members WHERE story_id = $1 ORDER BY position`, storyID)
	if err != nil {
		return nil, fmt.Errorf("select member IDs: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("read member IDs: %w", err)
	}
	return ids, nil
}

// nextTurn returns the number the story's next turn gets.
func nextTurn(ctx context.Context, tx pgx.Tx, storyID int64) (int, error) {
	var n int
	err := tx.QueryRow(ctx,
		`SELECT COALESCE(MAX(turn_number), 0) + 1 FROM contributions WHERE story_id = $1`,
		storyID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("select next turn: %w", err)
	}
	return n, nil
}

// advanceTurn passes the turn to the member after position `from`: the
// lowest position above it, or, past the end of the order, the lowest
// position of all. Positions can have gaps (1, 3, 4), so it can't just
// add one. `from` doesn't need to belong to a current member.
//
// This keeps the rule that turn_position always points at a current
// member: the host can never leave, so a story always has one.
func advanceTurn(ctx context.Context, tx pgx.Tx, storyID int64, from int) error {
	_, err := tx.Exec(ctx,
		`UPDATE stories SET turn_position = COALESCE(
		     (SELECT MIN(position) FROM story_members WHERE story_id = $1 AND position > $2),
		     (SELECT MIN(position) FROM story_members WHERE story_id = $1))
		 WHERE id = $1`,
		storyID, from)
	if err != nil {
		return fmt.Errorf("advance turn: %w", err)
	}
	return nil
}

// JoinByInvite adds the user to the end of the turn order of the story
// with this invite token. It returns the story's ID, and alreadyMember
// is true (with no error) if they were already in it.
//
// It returns ErrInviteNotFound for an unknown token, ErrJoinBlocked if
// the host removed and blocked them, and ErrStoryFinished if the story
// has ended (unless they're already a member).
func JoinByInvite(ctx context.Context, token string, userID int64) (storyID int64, alreadyMember bool, err error) {
	err = pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`SELECT id FROM stories WHERE invite_token = $1`, token).Scan(&storyID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInviteNotFound
		}
		if err != nil {
			return fmt.Errorf("find invite: %w", err)
		}
		story, err := lockStory(ctx, tx, storyID)
		if err != nil {
			return err
		}

		_, err = memberPosition(ctx, tx, storyID, userID)
		switch {
		case err == nil:
			alreadyMember = true
			return nil
		case !errors.Is(err, ErrStoryNotFound):
			return err
		}
		var blocked bool
		err = tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM story_blocks WHERE story_id = $1 AND user_id = $2)`,
			storyID, userID).Scan(&blocked)
		if err != nil {
			return fmt.Errorf("check block: %w", err)
		}
		if blocked {
			return ErrJoinBlocked
		}
		if story.status != StatusActive {
			return ErrStoryFinished
		}

		// The story row is locked, so no one else can join at the same
		// time and take the same position. MAX + 1, not COUNT + 1:
		// positions can have gaps, so the count may already be taken.
		// turn_position doesn't change: whoever's turn it was keeps it.
		_, err = tx.Exec(ctx,
			`INSERT INTO story_members (story_id, user_id, position)
			 SELECT $1, $2, MAX(position) + 1 FROM story_members WHERE story_id = $1`,
			storyID, userID)
		if err != nil {
			return fmt.Errorf("insert member: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, false, err
	}
	return storyID, alreadyMember, nil
}

// AddContribution saves the user's text as turn number `turn` of the
// story and passes the turn to the next member. The caller has already
// checked the text against the story's contribution limit.
//
// Errors: ErrStoryNotFound (no such story, or not a member),
// ErrStoryFinished, ErrTurnTaken (turn isn't the current turn number),
// ErrNotYourTurn.
func AddContribution(ctx context.Context, storyID, userID int64, turn int, text string) (Contribution, error) {
	var c Contribution
	err := pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		story, err := lockStory(ctx, tx, storyID)
		if err != nil {
			return err
		}
		position, err := memberPosition(ctx, tx, storyID, userID)
		if err != nil {
			return err
		}
		if story.status != StatusActive {
			return ErrStoryFinished
		}

		current, err := nextTurn(ctx, tx, storyID)
		if err != nil {
			return err
		}
		// The turn number is checked first: if it's stale, the page that
		// sent it is out of date, whoever's turn it is now.
		if turn != current {
			return ErrTurnTaken
		}
		if position != story.turnPosition {
			return ErrNotYourTurn
		}

		err = tx.QueryRow(ctx,
			`WITH c AS (
			     INSERT INTO contributions (story_id, author_id, text, turn_number)
			     VALUES ($1, $2, $3, $4) RETURNING author_id, created_at
			 )
			 SELECT u.username, c.created_at FROM c JOIN users u ON u.id = c.author_id`,
			storyID, userID, text, turn).Scan(&c.Author.Username, &c.CreatedAt)
		// The row lock makes a clash impossible here, but the unique rule
		// on (story_id, turn_number) is the last line of defence.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation &&
			pgErr.ConstraintName == "contributions_story_turn_key" {
			return ErrTurnTaken
		}
		if err != nil {
			return fmt.Errorf("insert contribution: %w", err)
		}

		// In a blind story, the new turn may push the oldest visible one
		// out of view. A pending edit request on it is dropped: the host
		// must never see hidden text, the original or the proposed one.
		if err := dropHiddenRequests(ctx, tx, storyID, story); err != nil {
			return err
		}
		return advanceTurn(ctx, tx, storyID, position)
	})
	if err != nil {
		return Contribution{}, err
	}
	c.Turn = turn
	c.Author.ID = userID
	c.Text = text
	return c, nil
}

// SkipTurn passes over the current turn: it's recorded as skipped (so
// turn numbers stay in order) and the turn goes to the next member.
// Only the host can do it, for anyone's turn, their own included.
// `turn` is the turn number the host is skipping; like a contribution,
// it guards against skipping twice (a double click) or skipping a turn
// that was written in the meantime.
//
// Errors: ErrStoryNotFound (no such story, or not a member), ErrNotHost,
// ErrStoryFinished, ErrTurnTaken (turn isn't the current turn number).
func SkipTurn(ctx context.Context, storyID, userID int64, turn int) error {
	return pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		story, err := lockStory(ctx, tx, storyID)
		if err != nil {
			return err
		}
		if _, err := memberPosition(ctx, tx, storyID, userID); err != nil {
			return err
		}
		if story.hostID != userID {
			return ErrNotHost
		}
		if story.status != StatusActive {
			return ErrStoryFinished
		}
		current, err := nextTurn(ctx, tx, storyID)
		if err != nil {
			return err
		}
		if turn != current {
			return ErrTurnTaken
		}

		// The skip row's author is the member whose turn it was.
		tag, err := tx.Exec(ctx,
			`INSERT INTO contributions (story_id, author_id, turn_number, skipped)
			 SELECT $1, user_id, $3, true FROM story_members WHERE story_id = $1 AND position = $2`,
			storyID, story.turnPosition, turn)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation &&
			pgErr.ConstraintName == "contributions_story_turn_key" {
			return ErrTurnTaken
		}
		if err != nil {
			return fmt.Errorf("insert skip: %w", err)
		}
		if tag.RowsAffected() != 1 {
			// turn_position always points at a member (see advanceTurn),
			// so this would be a bug; refuse rather than skip nobody.
			return fmt.Errorf("insert skip: no member at turn position %d", story.turnPosition)
		}
		return advanceTurn(ctx, tx, storyID, story.turnPosition)
	})
}

// RemoveMember takes the target user out of the story. Only the host can
// do it, only while the story is active, and never to themselves. The
// target's contributions stay, under their name. If it was their turn,
// the turn passes to the next member. With block, the invite link
// refuses them from now on; without it, they may join again (at the end
// of the order, like anyone). heldTurn says whether it was their turn,
// i.e. whether the turn moved on to someone else.
//
// Errors: ErrStoryNotFound (no such story, or the host isn't a member),
// ErrNotHost, ErrStoryFinished, ErrCannotRemoveHost, ErrMemberNotFound.
func RemoveMember(ctx context.Context, storyID, userID, targetID int64, block bool) (heldTurn bool, err error) {
	err = pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		story, err := lockStory(ctx, tx, storyID)
		if err != nil {
			return err
		}
		if _, err := memberPosition(ctx, tx, storyID, userID); err != nil {
			return err
		}
		if story.hostID != userID {
			return ErrNotHost
		}
		if story.status != StatusActive {
			return ErrStoryFinished
		}
		if targetID == story.hostID {
			return ErrCannotRemoveHost
		}

		var position int
		err = tx.QueryRow(ctx,
			`DELETE FROM story_members WHERE story_id = $1 AND user_id = $2 RETURNING position`,
			storyID, targetID).Scan(&position)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMemberNotFound
		}
		if err != nil {
			return fmt.Errorf("delete member: %w", err)
		}
		if block {
			_, err = tx.Exec(ctx,
				`INSERT INTO story_blocks (story_id, user_id) VALUES ($1, $2)`, storyID, targetID)
			if err != nil {
				return fmt.Errorf("block member: %w", err)
			}
		}
		// Their pending edit requests go (deleted rather than marked
		// "dropped": if they rejoin, "dropped" should still only ever
		// mean that blind mode hid the part).
		_, err = tx.Exec(ctx,
			`DELETE FROM edit_requests r USING contributions c
			 WHERE c.id = r.contribution_id AND c.story_id = $1
			   AND r.requester_id = $2 AND r.status = 'pending'`,
			storyID, targetID)
		if err != nil {
			return fmt.Errorf("delete edit requests: %w", err)
		}
		// Their position is gone now; advanceTurn finds the next one
		// after it, so the turn goes to whoever came after them.
		if position == story.turnPosition {
			heldTurn = true
			return advanceTurn(ctx, tx, storyID, position)
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return heldTurn, nil
}

// EndStory marks the story finished. Only the host can do it.
//
// Errors: ErrStoryNotFound (no such story, or not a member), ErrNotHost,
// ErrStoryFinished (already ended).
func EndStory(ctx context.Context, storyID, userID int64) error {
	return pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		story, err := lockStory(ctx, tx, storyID)
		if err != nil {
			return err
		}
		if _, err := memberPosition(ctx, tx, storyID, userID); err != nil {
			return err
		}
		if story.hostID != userID {
			return ErrNotHost
		}
		if story.status != StatusActive {
			return ErrStoryFinished
		}
		_, err = tx.Exec(ctx,
			`UPDATE stories SET status = 'finished', finished_at = now() WHERE id = $1`, storyID)
		if err != nil {
			return fmt.Errorf("end story: %w", err)
		}
		// Edits lock once the story is finished, so nothing can answer
		// a pending request any more.
		_, err = tx.Exec(ctx,
			`UPDATE edit_requests r SET status = 'dropped', decided_at = now()
			 FROM contributions c
			 WHERE c.id = r.contribution_id AND c.story_id = $1 AND r.status = 'pending'`,
			storyID)
		if err != nil {
			return fmt.Errorf("drop edit requests: %w", err)
		}
		return nil
	})
}

// ShareStory gives a finished story its public read-only link and
// returns the link's token. Any member can do it. If the story already
// has a token, that one is returned and newToken is unused, so two
// members sharing at the same moment get the same link.
//
// Errors: ErrStoryNotFound (no such story, or not a member),
// ErrStoryNotFinished.
func ShareStory(ctx context.Context, storyID, userID int64, newToken string) (string, error) {
	var token string
	err := pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		story, err := lockStory(ctx, tx, storyID)
		if err != nil {
			return err
		}
		if _, err := memberPosition(ctx, tx, storyID, userID); err != nil {
			return err
		}
		if story.status != StatusFinished {
			return ErrStoryNotFinished
		}
		if story.shareToken != nil {
			token = *story.shareToken
			return nil
		}
		_, err = tx.Exec(ctx, `UPDATE stories SET share_token = $2 WHERE id = $1`, storyID, newToken)
		if err != nil {
			return fmt.Errorf("set share token: %w", err)
		}
		token = newToken
		return nil
	})
	if err != nil {
		return "", err
	}
	return token, nil
}
