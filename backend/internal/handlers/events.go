package handlers

import (
	"bufio"
	"context"
	"log"

	"storyteller/internal/db"
	"storyteller/internal/live"

	"github.com/gofiber/fiber/v2"
)

// Events opens the current user's live-update stream (Server-Sent
// Events). It stays open until the tab closes it, and says only which
// story changed and how; the page then refetches through the normal API.
func (h *Handler) Events(c *fiber.Ctx) error {
	// Read the user now: the stream below runs after this handler has
	// returned, when c may already be serving another request.
	userID := currentUser(c).ID

	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set(fiber.HeaderCacheControl, "no-cache")
	// Tells nginx-style proxies to pass each event on at once instead of
	// collecting the response first (needed once deployed behind one).
	c.Set("X-Accel-Buffering", "no")

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		h.hub.Serve(w, userID)
	})
	return nil
}

// notifyMembers tells every current member of the story, plus the extra
// users (e.g. someone just removed), that it changed. The change is
// already saved, so a failure here is only logged: the tabs still catch
// up on their next poll.
func (h *Handler) notifyMembers(ctx context.Context, storyID int64, kind string, extra ...int64) {
	ids, err := db.MemberIDs(ctx, storyID)
	if err != nil {
		log.Printf("live update %s for story %d: %v", kind, storyID, err)
		return
	}
	h.hub.Publish(live.Event{StoryID: storyID, Kind: kind}, append(ids, extra...)...)
}

// notifyUsers tells only the given users that the story changed, for
// changes that nobody else would see (edit requests).
func (h *Handler) notifyUsers(storyID int64, kind string, userIDs ...int64) {
	h.hub.Publish(live.Event{StoryID: storyID, Kind: kind}, userIDs...)
}
