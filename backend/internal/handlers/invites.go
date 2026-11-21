package handlers

import (
	"errors"
	"log"

	"storyteller/internal/db"
	"storyteller/internal/live"

	"github.com/gofiber/fiber/v2"
)

// JoinStory adds the current user to the end of the turn order of the
// story whose invite token is in the URL. Joining a story you're already
// in is not an error: it answers alreadyMember: true, so opening the
// link again just leads back to the story.
func (h *Handler) JoinStory(c *fiber.Ctx) error {
	storyID, already, err := db.JoinByInvite(c.UserContext(), c.Params("token"), currentUser(c).ID)
	switch {
	case errors.Is(err, db.ErrInviteNotFound):
		return errorResponse(c, fiber.StatusNotFound, codeInviteNotFound, "No story has this invite link")
	case errors.Is(err, db.ErrJoinBlocked):
		return errorResponse(c, fiber.StatusForbidden, codeJoinBlocked,
			"The host removed you from this story, so you can't join it again")
	case errors.Is(err, db.ErrStoryFinished):
		return storyFinished(c)
	case err != nil:
		log.Printf("join story: %v", err)
		return internalError(c)
	}
	if !already {
		h.notifyMembers(c.UserContext(), storyID, live.MemberJoined)
	}
	return c.JSON(fiber.Map{
		"success":       true,
		"storyId":       storyID,
		"alreadyMember": already,
	})
}

func storyFinished(c *fiber.Ctx) error {
	return errorResponse(c, fiber.StatusConflict, codeStoryFinished, "This story is finished")
}
