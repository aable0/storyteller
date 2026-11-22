package handlers

import (
	"errors"
	"log"

	"storyteller/internal/db"
	"storyteller/internal/live"

	"github.com/gofiber/fiber/v2"
)

type createStoryRequest struct {
	Title      string `json:"title"`
	LimitType  string `json:"limitType"`
	LimitChars *int   `json:"limitChars"` // only for limitType "chars"
	// "full" or "blind"; empty means "full". Fixed once the story exists.
	Visibility  string `json:"visibility"`
	BlindWindow *int   `json:"blindWindow"` // only for visibility "blind"
}

// storyJSON is a story as the API sends it to a member: the db.Story
// fields, plus the invite token (host only), the share token (once the
// finished story has been shared), whose turn it is, and the edit
// requests this member may see.
type storyJSON struct {
	db.Story
	InviteToken  string           `json:"inviteToken,omitempty"`
	ShareToken   string           `json:"shareToken,omitempty"`
	CurrentTurn  *db.Turn         `json:"currentTurn"` // null once finished
	EditRequests []db.EditRequest `json:"editRequests"`
}

// storyResponse prepares a story for the user who asked for it.
func storyResponse(s db.Story, viewer db.User) storyJSON {
	out := storyJSON{Story: s, CurrentTurn: s.CurrentTurn(), EditRequests: editRequestsFor(s, viewer)}
	// Only the host shares the invite link (README), and only while
	// the story can still be joined.
	if s.Host.ID == viewer.ID && s.Status == db.StatusActive {
		out.InviteToken = s.InviteToken
	}
	// Every member may share a finished story, so every member sees its
	// public link once it exists.
	if s.ShareToken != nil {
		out.ShareToken = *s.ShareToken
	}
	return out
}

// CreateStory creates a story hosted by the current user.
func (h *Handler) CreateStory(c *fiber.Ctx) error {
	var req createStoryRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}
	req, verr := validateStoryInput(req)
	if verr != nil {
		return errorResponse(c, fiber.StatusBadRequest, verr.code, verr.message)
	}

	token, err := newToken()
	if err != nil {
		log.Printf("create story: invite token: %v", err)
		return internalError(c)
	}
	user := currentUser(c)
	id, err := db.CreateStory(c.UserContext(), db.NewStory{
		HostID:      user.ID,
		Title:       req.Title,
		LimitType:   req.LimitType,
		LimitChars:  req.LimitChars,
		Visibility:  req.Visibility,
		BlindWindow: req.BlindWindow,
		InviteToken: token,
	})
	if err != nil {
		log.Printf("create story: %v", err)
		return internalError(c)
	}

	story, err := db.GetStoryForMember(c.UserContext(), id, user.ID)
	if err != nil {
		log.Printf("create story: load it back: %v", err)
		return internalError(c)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"story":   storyResponse(story, user),
	})
}

// ListStories returns the stories the current user is a member of.
func (h *Handler) ListStories(c *fiber.Ctx) error {
	stories, err := db.ListStoriesForUser(c.UserContext(), currentUser(c).ID)
	if err != nil {
		log.Printf("list stories: %v", err)
		return internalError(c)
	}
	return c.JSON(fiber.Map{
		"success": true,
		"stories": stories,
	})
}

// GetStory returns a whole story to one of its members.
func (h *Handler) GetStory(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	user := currentUser(c)
	story, err := db.GetStoryForMember(c.UserContext(), id, user.ID)
	if errors.Is(err, db.ErrStoryNotFound) {
		return storyNotFound(c)
	}
	if err != nil {
		log.Printf("get story: %v", err)
		return internalError(c)
	}
	return c.JSON(fiber.Map{
		"success": true,
		"story":   storyResponse(story, user),
	})
}

// storyID reads the :id route parameter. ok is false if it isn't a
// positive number; callers answer that like an unknown story, since no
// story has that ID.
func storyID(c *fiber.Ctx) (id int64, ok bool) {
	n, err := c.ParamsInt("id")
	if err != nil || n <= 0 {
		return 0, false
	}
	return int64(n), true
}

// storyNotFound is the answer both for a story that doesn't exist and
// for one the user isn't a member of, so the two can't be told apart.
func storyNotFound(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusNotFound, codeStoryNotFound,
		"No such story, or you're not a member of it")
}

type contributionRequest struct {
	// The turn number the client is writing for. If it's no longer the
	// current turn (a double submit, or a stale page), the write fails
	// with turn_taken instead of landing on a later turn.
	Turn int    `json:"turn"`
	Text string `json:"text"`
}

// AddContribution writes the current user's turn.
func (h *Handler) AddContribution(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	var req contributionRequest
	if err := c.BodyParser(&req); err != nil || req.Turn < 1 {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}
	user := currentUser(c)

	// Load the story for its contribution limit, and to answer the
	// "page is out of date" errors (404, finished, turn moved on) before
	// any complaint about the text: a stale page should hear that it's
	// stale, so it refreshes. Loading the whole story is more than
	// needed, but cheap for a friend group's stories.
	story, err := db.GetStoryForMember(c.UserContext(), id, user.ID)
	if errors.Is(err, db.ErrStoryNotFound) {
		return storyNotFound(c)
	}
	if err != nil {
		log.Printf("add contribution: load story: %v", err)
		return internalError(c)
	}
	turn := story.CurrentTurn()
	switch {
	case turn == nil:
		return storyFinished(c)
	case req.Turn != turn.Number:
		return turnTaken(c)
	case turn.UserID != user.ID:
		return notYourTurn(c)
	}
	text, verr := validateContribution(story.LimitType, story.LimitChars, req.Text)
	if verr != nil {
		return errorResponse(c, fiber.StatusBadRequest, verr.code, verr.message)
	}

	// AddContribution checks the status and whose turn it is again,
	// under the story's row lock, so this is safe even if the story
	// changed in the moment since it was loaded above.
	contribution, err := db.AddContribution(c.UserContext(), id, user.ID, req.Turn, text)
	switch {
	case errors.Is(err, db.ErrStoryNotFound):
		return storyNotFound(c)
	case errors.Is(err, db.ErrStoryFinished):
		return storyFinished(c)
	case errors.Is(err, db.ErrTurnTaken):
		return turnTaken(c)
	case errors.Is(err, db.ErrNotYourTurn):
		return notYourTurn(c)
	case err != nil:
		log.Printf("add contribution: %v", err)
		return internalError(c)
	}
	h.notifyMembers(c.UserContext(), id, live.TurnWritten)
	h.pushTurnMoved(c.UserContext(), id, user, true)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success":      true,
		"contribution": contribution,
	})
}

// EndStory finishes a story. Only its host can do this, and afterwards
// nobody can write in it or join it. It answers with the updated story.
func (h *Handler) EndStory(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	user := currentUser(c)
	err := db.EndStory(c.UserContext(), id, user.ID)
	switch {
	case errors.Is(err, db.ErrStoryNotFound):
		return storyNotFound(c)
	case errors.Is(err, db.ErrNotHost):
		return errorResponse(c, fiber.StatusForbidden, codeNotHost, "Only the host can end the story")
	case errors.Is(err, db.ErrStoryFinished):
		return storyFinished(c)
	case err != nil:
		log.Printf("end story: %v", err)
		return internalError(c)
	}
	h.notifyMembers(c.UserContext(), id, live.StoryFinished)
	h.pushFinished(c.UserContext(), id, user)
	return storyAfterChange(c, id, user, "end story")
}

type skipRequest struct {
	// The turn number the host is skipping, as for a contribution: if
	// it's no longer the current turn, the skip fails with turn_taken
	// instead of skipping whoever is next.
	Turn int `json:"turn"`
}

// SkipTurn lets the host pass over the current turn (anyone's, their own
// included). It answers with the updated story.
func (h *Handler) SkipTurn(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	var req skipRequest
	if err := c.BodyParser(&req); err != nil || req.Turn < 1 {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}
	user := currentUser(c)
	err := db.SkipTurn(c.UserContext(), id, user.ID, req.Turn)
	switch {
	case errors.Is(err, db.ErrStoryNotFound):
		return storyNotFound(c)
	case errors.Is(err, db.ErrNotHost):
		return errorResponse(c, fiber.StatusForbidden, codeNotHost, "Only the host can skip a turn")
	case errors.Is(err, db.ErrStoryFinished):
		return storyFinished(c)
	case errors.Is(err, db.ErrTurnTaken):
		return turnTaken(c)
	case err != nil:
		log.Printf("skip turn: %v", err)
		return internalError(c)
	}
	h.notifyMembers(c.UserContext(), id, live.TurnSkipped)
	h.pushTurnMoved(c.UserContext(), id, user, false)
	return storyAfterChange(c, id, user, "skip turn")
}

type removeMemberRequest struct {
	// Required, so the host's choice is always explicit: true blocks
	// them from joining again, false lets them rejoin with the invite
	// link.
	Block *bool `json:"block"`
}

// RemoveMember lets the host take a member out of the story (anyone but
// themselves). It answers with the updated story.
func (h *Handler) RemoveMember(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	user := currentUser(c)
	// A non-numeric user ID matches no member. It's still passed on, so
	// the story checks (member? host? active?) answer first, as usual.
	targetID, err := c.ParamsInt("userId")
	if err != nil {
		targetID = 0
	}
	var req removeMemberRequest
	if err := c.BodyParser(&req); err != nil || req.Block == nil {
		return errorResponse(c, fiber.StatusBadRequest, codeInvalidBody, "Invalid request body")
	}
	heldTurn, err := db.RemoveMember(c.UserContext(), id, user.ID, int64(targetID), *req.Block)
	switch {
	case errors.Is(err, db.ErrStoryNotFound):
		return storyNotFound(c)
	case errors.Is(err, db.ErrNotHost):
		return errorResponse(c, fiber.StatusForbidden, codeNotHost, "Only the host can remove members")
	case errors.Is(err, db.ErrStoryFinished):
		return storyFinished(c)
	case errors.Is(err, db.ErrCannotRemoveHost):
		return errorResponse(c, fiber.StatusBadRequest, codeCannotRemoveHost,
			"The host can't be removed from their own story")
	case errors.Is(err, db.ErrMemberNotFound):
		return errorResponse(c, fiber.StatusNotFound, codeMemberNotFound,
			"That user isn't a member of this story")
	case err != nil:
		log.Printf("remove member: %v", err)
		return internalError(c)
	}
	// The removed member hears it too, so their open page finds out it
	// lost access.
	h.notifyMembers(c.UserContext(), id, live.MemberRemoved, int64(targetID))
	if heldTurn {
		// Like a skip: the turn moved on. They're no longer a member, so
		// they hear nothing.
		h.pushTurnMoved(c.UserContext(), id, user, false)
	}
	return storyAfterChange(c, id, user, "remove member")
}

// storyAfterChange answers an action that changes the story (end, skip,
// remove, edits) with the story as it is now.
func storyAfterChange(c *fiber.Ctx, id int64, user db.User, action string) error {
	story, err := db.GetStoryForMember(c.UserContext(), id, user.ID)
	if err != nil {
		log.Printf("%s: load it back: %v", action, err)
		return internalError(c)
	}
	return c.JSON(fiber.Map{
		"success": true,
		"story":   storyResponse(story, user),
	})
}

func turnTaken(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusConflict, codeTurnTaken, "That turn is already over: it was written or skipped")
}

func notYourTurn(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusForbidden, codeNotYourTurn, "It's not your turn")
}
