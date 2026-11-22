package handlers

import (
	"errors"
	"log"

	"storyteller/internal/db"
	"storyteller/internal/live"
	"storyteller/internal/push"

	"github.com/gofiber/fiber/v2"
)

// editRequestsFor picks the edit requests a viewer may see: the host
// gets the pending ones (to answer them), anyone else only their own
// (to see how they were answered). A pending request whose text was
// hidden by blind mode is left out for the host: there's nothing to
// approve. Nobody ever gets another member's request.
func editRequestsFor(s db.Story, viewer db.User) []db.EditRequest {
	out := []db.EditRequest{}
	for _, r := range s.EditRequests {
		if s.Host.ID == viewer.ID {
			if r.Status == db.EditPending && r.ProposedText != nil {
				out = append(out, r)
			}
		} else if r.Requester.ID == viewer.ID {
			out = append(out, r)
		}
	}
	return out
}

type editContributionRequest struct {
	Text string `json:"text"`
}

// EditContribution changes the text of one of the current user's
// contributions: at once for the host, as an edit request for anyone
// else. It answers with the updated story.
func (h *Handler) EditContribution(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	// A turn that isn't a positive number matches no contribution. The
	// story checks still answer first, as for writing a turn.
	turn, err := c.ParamsInt("turn")
	if err != nil || turn < 1 {
		turn = 0
	}
	var req editContributionRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}
	user := currentUser(c)

	// The story is loaded for its limit, and so that a stale page hears
	// it's stale (404, finished, part gone) before any complaint about
	// the text. Only the visible contributions are in it, which is what
	// makes a part hidden by blind mode impossible to edit.
	story, err := db.GetStoryForMember(c.UserContext(), id, user.ID)
	if errors.Is(err, db.ErrStoryNotFound) {
		return storyNotFound(c)
	}
	if err != nil {
		log.Printf("edit contribution: load story: %v", err)
		return internalError(c)
	}
	if story.Status != db.StatusActive {
		return storyFinished(c)
	}
	var part *db.Contribution
	for i := range story.Contributions {
		if story.Contributions[i].Turn == turn {
			part = &story.Contributions[i]
		}
	}
	if part == nil {
		return contributionNotFound(c)
	}
	if part.Author.ID != user.ID {
		return notYourContribution(c)
	}
	text, verr := validateContribution(story.LimitType, story.LimitChars, req.Text)
	if verr != nil {
		return errorResponse(c, fiber.StatusBadRequest, verr.code, verr.message)
	}
	if text == part.Text {
		return editUnchanged(c)
	}

	// The same checks run again under the story's row lock.
	applied, err := db.EditContribution(c.UserContext(), id, user.ID, turn, text)
	switch {
	case errors.Is(err, db.ErrStoryNotFound):
		return storyNotFound(c)
	case errors.Is(err, db.ErrStoryFinished):
		return storyFinished(c)
	case errors.Is(err, db.ErrContributionNotFound):
		return contributionNotFound(c)
	case errors.Is(err, db.ErrNotYourContribution):
		return notYourContribution(c)
	case errors.Is(err, db.ErrEditUnchanged):
		return editUnchanged(c)
	case err != nil:
		log.Printf("edit contribution: %v", err)
		return internalError(c)
	}
	if applied {
		h.notifyMembers(c.UserContext(), id, live.EditApplied)
	} else {
		// Only the host (to answer it) and the requester's other tabs see
		// a request; nobody else's page changes.
		h.notifyUsers(id, live.EditRequested, story.Host.ID, user.ID)
		h.push.Notify([]int64{story.Host.ID}, push.Message{
			Kind: push.EditRequested, StoryID: id, Title: story.Title, Name: user.Username,
		})
	}
	return storyAfterChange(c, id, user, "edit contribution")
}

// ApproveEditRequest lets the host accept a member's edit: the proposed
// text replaces the contribution's text. It answers with the story.
func (h *Handler) ApproveEditRequest(c *fiber.Ctx) error {
	return h.decideEditRequest(c, true)
}

// RejectEditRequest lets the host turn down a member's edit. It answers
// with the story.
func (h *Handler) RejectEditRequest(c *fiber.Ctx) error {
	return h.decideEditRequest(c, false)
}

func (h *Handler) decideEditRequest(c *fiber.Ctx, approve bool) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	// Like the remove route's user ID: a non-numeric request ID matches
	// nothing, and the story checks answer first.
	requestID, err := c.ParamsInt("requestId")
	if err != nil {
		requestID = 0
	}
	user := currentUser(c)
	requesterID, err := db.DecideEditRequest(c.UserContext(), id, user.ID, int64(requestID), approve)
	switch {
	case errors.Is(err, db.ErrStoryNotFound):
		return storyNotFound(c)
	case errors.Is(err, db.ErrNotHost):
		return errorResponse(c, fiber.StatusForbidden, codeNotHost, "Only the host can answer edit requests")
	case errors.Is(err, db.ErrStoryFinished):
		return storyFinished(c)
	case errors.Is(err, db.ErrEditRequestNotFound):
		return errorResponse(c, fiber.StatusNotFound, codeEditRequestNotFound,
			"No such pending edit request: it was answered, replaced or dropped")
	case err != nil:
		log.Printf("decide edit request: %v", err)
		return internalError(c)
	}
	if approve {
		// The text changed, so everyone's page shows something new.
		h.notifyMembers(c.UserContext(), id, live.EditApplied)
	} else {
		h.notifyUsers(id, live.EditRejected, user.ID, requesterID)
	}
	h.pushEditDecided(c.UserContext(), id, user, requesterID, approve)
	return storyAfterChange(c, id, user, "decide edit request")
}

// WithdrawEditRequest lets a member take back their own pending edit
// request. It answers with the story.
func (h *Handler) WithdrawEditRequest(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	requestID, err := c.ParamsInt("requestId")
	if err != nil {
		requestID = 0
	}
	user := currentUser(c)
	hostID, err := db.WithdrawEditRequest(c.UserContext(), id, user.ID, int64(requestID))
	switch {
	case errors.Is(err, db.ErrStoryNotFound):
		return storyNotFound(c)
	case errors.Is(err, db.ErrStoryFinished):
		return storyFinished(c)
	case errors.Is(err, db.ErrEditRequestNotFound):
		return errorResponse(c, fiber.StatusNotFound, codeEditRequestNotFound,
			"No such pending edit request of yours: it was answered, replaced or dropped")
	case err != nil:
		log.Printf("withdraw edit request: %v", err)
		return internalError(c)
	}
	// The host's list loses the request; the requester's other tabs too.
	h.notifyUsers(id, live.EditWithdrawn, hostID, user.ID)
	return storyAfterChange(c, id, user, "withdraw edit request")
}

func contributionNotFound(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusNotFound, codeContributionNotFound,
		"No part of the story you can see has that turn number")
}

func notYourContribution(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusForbidden, codeNotYourContribution,
		"You can only edit your own parts of the story")
}

func editUnchanged(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusBadRequest, codeEditUnchanged, "The new text is the same as the old one")
}
