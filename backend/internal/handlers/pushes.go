package handlers

import (
	"context"
	"log"

	"storyteller/internal/db"
	"storyteller/internal/push"

	"github.com/gofiber/fiber/v2"
)

// Who gets which push notification. Every function here runs after the
// change is saved, next to the live-update call, and only logs a
// failure: the action has happened, and a missed notification is not
// worth failing the request for. The person who did the action never
// gets a notification about it.

// pushTurnMoved tells the members that the turn moved on: the new turn
// holder gets "your turn"; everyone else gets "<writer> wrote a turn"
// (written) or "the turn passed to <holder>" (a skip, or the turn
// holder was removed). The holder never gets both.
func (h *Handler) pushTurnMoved(ctx context.Context, storyID int64, actor db.User, written bool) {
	story, err := db.GetStoryForMember(ctx, storyID, actor.ID)
	if err != nil {
		log.Printf("push for story %d: load it: %v", storyID, err)
		return
	}
	turn := story.CurrentTurn()
	if turn == nil {
		return
	}
	var holder string
	var others []int64
	for _, m := range story.Members {
		switch m.ID {
		case turn.UserID:
			holder = m.Username
		case actor.ID:
		default:
			others = append(others, m.ID)
		}
	}
	if turn.UserID != actor.ID {
		h.push.Notify([]int64{turn.UserID},
			push.Message{Kind: push.YourTurn, StoryID: storyID, Title: story.Title})
	}
	msg := push.Message{Kind: push.TurnWritten, StoryID: storyID, Title: story.Title, Name: actor.Username}
	if !written {
		msg.Kind, msg.Name = push.TurnPassed, holder
	}
	h.push.Notify(others, msg)
}

// pushFinished tells every member but the host that the story ended.
func (h *Handler) pushFinished(ctx context.Context, storyID int64, host db.User) {
	story, err := db.GetStoryForMember(ctx, storyID, host.ID)
	if err != nil {
		log.Printf("push for story %d: load it: %v", storyID, err)
		return
	}
	var others []int64
	for _, m := range story.Members {
		if m.ID != host.ID {
			others = append(others, m.ID)
		}
	}
	h.push.Notify(others, push.Message{Kind: push.StoryFinished, StoryID: storyID, Title: story.Title})
}

// pushEditDecided tells the requester that the host approved or
// rejected their edit.
func (h *Handler) pushEditDecided(ctx context.Context, storyID int64, host db.User, requesterID int64, approved bool) {
	story, err := db.GetStoryForMember(ctx, storyID, host.ID)
	if err != nil {
		log.Printf("push for story %d: load it: %v", storyID, err)
		return
	}
	kind := push.EditRejected
	if approved {
		kind = push.EditApproved
	}
	h.push.Notify([]int64{requesterID}, push.Message{Kind: kind, StoryID: storyID, Title: story.Title})
}

// TestPush sends a test notification to every browser where the user
// turned notifications on, and waits for the push services' answers, so
// the Settings page can say whether it went out. The answer counts them:
// sent (accepted), gone (that subscription no longer exists, now
// deleted) and failed (see the server log).
func (h *Handler) TestPush(c *fiber.Ctx) error {
	if !h.cfg.PushEnabled() {
		return pushUnavailable(c)
	}
	res, err := h.push.NotifyNow(c.UserContext(), []int64{currentUser(c).ID}, push.Message{Kind: push.Test})
	if err != nil {
		log.Printf("test push: %v", err)
		return internalError(c)
	}
	return c.JSON(fiber.Map{"success": true, "sent": res.Sent, "gone": res.Gone, "failed": res.Failed})
}
