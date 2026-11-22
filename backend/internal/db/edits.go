package db

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// Edit request statuses (edit_requests.status).
const (
	EditPending  = "pending"
	EditApproved = "approved"
	EditRejected = "rejected"
	// EditDropped: the story ended first, or (blind mode) the
	// contribution dropped out of view before the host answered.
	EditDropped = "dropped"
)

// EditRequest is a member's request to change the text of one of their
// contributions. The host approves or rejects it.
type EditRequest struct {
	ID        int64   `json:"id"`
	Turn      int     `json:"turn"`
	Requester UserRef `json:"requester"`
	// ProposedText is nil when the viewer can't see the contribution
	// (blind mode): then the request's text is hidden too.
	ProposedText *string    `json:"proposedText"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"createdAt"`
	DecidedAt    *time.Time `json:"decidedAt"`
}

// latestEditRequests loads the newest edit request of each contribution
// in the story that has one, in turn order. A contribution has at most
// one pending request, and a new request always gets a higher ID than
// the older ones, so a pending request is always the newest.
func latestEditRequests(ctx context.Context, tx pgx.Tx, storyID int64) ([]EditRequest, error) {
	rows, err := tx.Query(ctx,
		`SELECT * FROM (
		     SELECT DISTINCT ON (r.contribution_id)
		            r.id, c.turn_number, u.id AS user_id, u.username, r.proposed_text, r.status,
		            r.created_at, r.decided_at
		     FROM edit_requests r
		     JOIN contributions c ON c.id = r.contribution_id
		     JOIN users u ON u.id = r.requester_id
		     WHERE c.story_id = $1
		     ORDER BY r.contribution_id, r.id DESC
		 ) latest ORDER BY turn_number`, storyID)
	if err != nil {
		return nil, fmt.Errorf("select edit requests: %w", err)
	}
	requests, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (EditRequest, error) {
		var r EditRequest
		var text string
		err := row.Scan(&r.ID, &r.Turn, &r.Requester.ID, &r.Requester.Username, &text,
			&r.Status, &r.CreatedAt, &r.DecidedAt)
		r.ProposedText = &text
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("select edit requests: %w", err)
	}
	return requests, nil
}

// hideRequestText removes the text of every edit request whose
// contribution isn't in the (already filtered) Contributions. In an
// active blind story that hides the proposed text of a part that left
// the window. For an approved request, the proposed text *is* the
// hidden part's text, so this matters even when nothing is pending.
// loadStory calls it right after applyBlindWindow.
func hideRequestText(s *Story) {
	visible := make(map[int]bool, len(s.Contributions))
	for _, c := range s.Contributions {
		visible[c.Turn] = true
	}
	for i := range s.EditRequests {
		if !visible[s.EditRequests[i].Turn] {
			s.EditRequests[i].ProposedText = nil
		}
	}
}

// writtenTurns returns the turn numbers of the story's written (not
// skipped) contributions, oldest first.
func writtenTurns(ctx context.Context, tx pgx.Tx, storyID int64) ([]int, error) {
	rows, err := tx.Query(ctx,
		`SELECT turn_number FROM contributions WHERE story_id = $1 AND NOT skipped ORDER BY turn_number`,
		storyID)
	if err != nil {
		return nil, fmt.Errorf("select written turns: %w", err)
	}
	turns, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return nil, fmt.Errorf("select written turns: %w", err)
	}
	return turns, nil
}

// hiddenTurns returns the written turns that blind mode hides right now,
// by the same rule members see (blindHiddenCount). The caller holds the
// story's row lock.
func hiddenTurns(ctx context.Context, tx pgx.Tx, storyID int64, story lockedStory) ([]int, error) {
	turns, err := writtenTurns(ctx, tx, storyID)
	if err != nil {
		return nil, err
	}
	return turns[:blindHiddenCount(story.visibility, story.status, story.blindWindow, len(turns))], nil
}

// dropHiddenRequests marks pending edit requests on hidden contributions
// "dropped". AddContribution calls it after each new turn, the only
// thing that moves the blind window.
func dropHiddenRequests(ctx context.Context, tx pgx.Tx, storyID int64, story lockedStory) error {
	hidden, err := hiddenTurns(ctx, tx, storyID, story)
	if err != nil || len(hidden) == 0 {
		return err
	}
	_, err = tx.Exec(ctx,
		`UPDATE edit_requests r SET status = 'dropped', decided_at = now()
		 FROM contributions c
		 WHERE c.id = r.contribution_id AND c.story_id = $1
		   AND r.status = 'pending' AND c.turn_number = ANY($2)`,
		storyID, hidden)
	if err != nil {
		return fmt.Errorf("drop hidden edit requests: %w", err)
	}
	return nil
}

// EditContribution changes the text of the user's own contribution
// (turn number `turn`). For the host the edit applies at once (applied
// is true). For anyone else it becomes a pending edit request for the
// host to answer; an earlier pending request for the same contribution
// is replaced by this one, which gets a new ID. The caller has already
// checked the text against the story's contribution limit.
//
// Errors: ErrStoryNotFound (no such story, or not a member),
// ErrStoryFinished, ErrContributionNotFound (no written contribution
// with that turn, or blind mode hides it), ErrNotYourContribution,
// ErrEditUnchanged.
func EditContribution(ctx context.Context, storyID, userID int64, turn int, text string) (applied bool, err error) {
	err = pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		story, err := lockStory(ctx, tx, storyID)
		if err != nil {
			return err
		}
		if _, err := memberPosition(ctx, tx, storyID, userID); err != nil {
			return err
		}
		if story.status != StatusActive {
			return ErrStoryFinished
		}
		var contributionID, authorID int64
		var current string
		err = tx.QueryRow(ctx,
			`SELECT id, author_id, text FROM contributions
			 WHERE story_id = $1 AND turn_number = $2 AND NOT skipped`,
			storyID, turn).Scan(&contributionID, &authorID, &current)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrContributionNotFound
		}
		if err != nil {
			return fmt.Errorf("select contribution: %w", err)
		}
		hidden, err := hiddenTurns(ctx, tx, storyID, story)
		if err != nil {
			return err
		}
		if slices.Contains(hidden, turn) {
			return ErrContributionNotFound
		}
		if authorID != userID {
			return ErrNotYourContribution
		}
		if text == current {
			return ErrEditUnchanged
		}

		if userID == story.hostID {
			applied = true
			_, err = tx.Exec(ctx,
				`UPDATE contributions SET text = $2, edited_at = now() WHERE id = $1`,
				contributionID, text)
			if err != nil {
				return fmt.Errorf("edit contribution: %w", err)
			}
			return nil
		}

		// Delete, then insert, rather than update: the new text gets a
		// new ID, so a host answering from a page that still shows the
		// old text gets "not found" instead of approving text they never
		// saw.
		_, err = tx.Exec(ctx,
			`DELETE FROM edit_requests WHERE contribution_id = $1 AND status = 'pending'`,
			contributionID)
		if err != nil {
			return fmt.Errorf("replace edit request: %w", err)
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO edit_requests (contribution_id, requester_id, proposed_text) VALUES ($1, $2, $3)`,
			contributionID, userID, text)
		if err != nil {
			return fmt.Errorf("insert edit request: %w", err)
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return applied, nil
}

// DecideEditRequest lets the host answer a pending edit request: approve
// copies the proposed text into the contribution, reject leaves the
// contribution as it is.
//
// It returns the ID of the member who sent the request, so they can be
// told about the answer.
//
// Errors: ErrStoryNotFound (no such story, or not a member), ErrNotHost,
// ErrStoryFinished, ErrEditRequestNotFound (no pending request with that
// ID in this story, or blind mode hides its contribution).
func DecideEditRequest(ctx context.Context, storyID, userID, requestID int64, approve bool) (requesterID int64, err error) {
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
		var contributionID int64
		var turn int
		var text string
		err = tx.QueryRow(ctx,
			`SELECT c.id, c.turn_number, r.proposed_text, r.requester_id
			 FROM edit_requests r JOIN contributions c ON c.id = r.contribution_id
			 WHERE r.id = $1 AND c.story_id = $2 AND r.status = 'pending'`,
			requestID, storyID).Scan(&contributionID, &turn, &text, &requesterID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEditRequestNotFound
		}
		if err != nil {
			return fmt.Errorf("select edit request: %w", err)
		}
		// AddContribution drops requests whose part leaves the blind
		// window, so this can't be hidden; check anyway, under the lock.
		hidden, err := hiddenTurns(ctx, tx, storyID, story)
		if err != nil {
			return err
		}
		if slices.Contains(hidden, turn) {
			return ErrEditRequestNotFound
		}

		status := EditRejected
		if approve {
			status = EditApproved
			_, err = tx.Exec(ctx,
				`UPDATE contributions SET text = $2, edited_at = now() WHERE id = $1`,
				contributionID, text)
			if err != nil {
				return fmt.Errorf("apply edit: %w", err)
			}
		}
		_, err = tx.Exec(ctx,
			`UPDATE edit_requests SET status = $2, decided_at = now() WHERE id = $1`,
			requestID, status)
		if err != nil {
			return fmt.Errorf("decide edit request: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return requesterID, nil
}

// WithdrawEditRequest lets a member take back their own pending edit
// request before the host answers it. The request is deleted, the same
// way a newer request for the same part replaces it: it was never
// answered, so there's nothing to keep. The requester then sees the
// part's previous (answered) request again, if it had one.
//
// It returns the host's ID, so the host's page can be told.
//
// Errors: ErrStoryNotFound (no such story, or not a member),
// ErrStoryFinished, ErrEditRequestNotFound (no pending request with that
// ID in this story that this user sent).
func WithdrawEditRequest(ctx context.Context, storyID, userID, requestID int64) (hostID int64, err error) {
	err = pgx.BeginFunc(ctx, DB, func(tx pgx.Tx) error {
		story, err := lockStory(ctx, tx, storyID)
		if err != nil {
			return err
		}
		if _, err := memberPosition(ctx, tx, storyID, userID); err != nil {
			return err
		}
		if story.status != StatusActive {
			return ErrStoryFinished
		}
		tag, err := tx.Exec(ctx,
			`DELETE FROM edit_requests r USING contributions c
			 WHERE r.id = $1 AND r.contribution_id = c.id AND c.story_id = $2
			   AND r.requester_id = $3 AND r.status = 'pending'`,
			requestID, storyID, userID)
		if err != nil {
			return fmt.Errorf("withdraw edit request: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrEditRequestNotFound
		}
		hostID = story.hostID
		return nil
	})
	if err != nil {
		return 0, err
	}
	return hostID, nil
}
