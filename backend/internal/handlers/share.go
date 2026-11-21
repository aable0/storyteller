package handlers

import (
	"errors"
	"log"
	"time"

	"storyteller/internal/db"

	"github.com/gofiber/fiber/v2"
)

// ShareStory gives a finished story its public read-only link (or
// returns the existing one) and answers with the link's token. Any
// member can do this.
func (h *Handler) ShareStory(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	candidate, err := newToken()
	if err != nil {
		log.Printf("share story: token: %v", err)
		return internalError(c)
	}
	token, err := db.ShareStory(c.UserContext(), id, currentUser(c).ID, candidate)
	switch {
	case errors.Is(err, db.ErrStoryNotFound):
		return storyNotFound(c)
	case errors.Is(err, db.ErrStoryNotFinished):
		return errorResponse(c, fiber.StatusConflict, codeStoryNotFinished,
			"Only finished stories can be shared")
	case err != nil:
		log.Printf("share story: %v", err)
		return internalError(c)
	}
	return c.JSON(fiber.Map{
		"success":    true,
		"shareToken": token,
	})
}

// publicStoryJSON is a shared story as anyone with the link sees it:
// only what's needed to read it. No IDs (of the story or of users), no
// invite token, nothing about turns or limits.
type publicStoryJSON struct {
	Title      string           `json:"title"`
	CreatedAt  time.Time        `json:"createdAt"`
	FinishedAt *time.Time       `json:"finishedAt"`
	Host       publicUserJSON   `json:"host"`
	Members    []publicUserJSON `json:"members"` // in turn order
	// The byline: the members, then removed members who wrote a turn.
	Authors       []publicUserJSON `json:"authors"`
	Contributions []publicPartJSON `json:"contributions"`
}

type publicUserJSON struct {
	Username string `json:"username"`
}

type publicPartJSON struct {
	Turn   int            `json:"turn"`
	Author publicUserJSON `json:"author"`
	Text   string         `json:"text"`
}

func publicStory(s db.Story) publicStoryJSON {
	out := publicStoryJSON{
		Title:         s.Title,
		CreatedAt:     s.CreatedAt,
		FinishedAt:    s.FinishedAt,
		Host:          publicUserJSON{Username: s.Host.Username},
		Members:       make([]publicUserJSON, 0, len(s.Members)),
		Authors:       make([]publicUserJSON, 0, len(s.Authors)),
		Contributions: make([]publicPartJSON, 0, len(s.Contributions)),
	}
	for _, m := range s.Members {
		out.Members = append(out.Members, publicUserJSON{Username: m.Username})
	}
	for _, a := range s.Authors {
		out.Authors = append(out.Authors, publicUserJSON{Username: a.Username})
	}
	for _, p := range s.Contributions {
		out.Contributions = append(out.Contributions, publicPartJSON{
			Turn:   p.Turn,
			Author: publicUserJSON{Username: p.Author.Username},
			Text:   p.Text,
		})
	}
	return out
}

// GetSharedStory returns a finished story by its share token. It needs
// no login: the token itself is the permission.
func (h *Handler) GetSharedStory(c *fiber.Ctx) error {
	story, err := db.GetSharedStory(c.UserContext(), c.Params("token"))
	switch {
	case errors.Is(err, db.ErrShareNotFound):
		return errorResponse(c, fiber.StatusNotFound, codeShareNotFound, "No shared story has this link")
	case err != nil:
		log.Printf("get shared story: %v", err)
		return internalError(c)
	}
	return c.JSON(fiber.Map{
		"success": true,
		"story":   publicStory(story),
	})
}
