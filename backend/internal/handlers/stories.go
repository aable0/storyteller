package handlers

import (
	"errors"
	"log"

	"storyteller/internal/db"

	"github.com/gofiber/fiber/v2"
)

type createStoryRequest struct {
	Title      string `json:"title"`
	LimitType  string `json:"limitType"`
	LimitChars *int   `json:"limitChars"` // only for limitType "chars"
}

// storyJSON is a story as the API sends it: the db.Story fields, plus
// the invite token (host only) and whose turn it is.
type storyJSON struct {
	db.Story
	InviteToken string   `json:"inviteToken,omitempty"`
	CurrentTurn *db.Turn `json:"currentTurn"` // null once finished
}

// storyResponse prepares a story for the user who asked for it.
func storyResponse(s db.Story, viewer db.User) storyJSON {
	out := storyJSON{Story: s, CurrentTurn: s.CurrentTurn()}
	// Only the host shares the invite link (README).
	if s.Host.ID == viewer.ID {
		out.InviteToken = s.InviteToken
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

	token, err := newInviteToken()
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
