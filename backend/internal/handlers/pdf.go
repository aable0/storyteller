package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strings"

	"storyteller/internal/db"
	"storyteller/internal/pdf"

	"github.com/gofiber/fiber/v2"
)

// StoryPDF sends a finished story as a book PDF, to its members. The
// story comes from GetStoryForMember like every other read, so the same
// membership rules apply. Only finished stories have a PDF: an active
// blind story's hidden text can't reach one, and the book is final.
func (h *Handler) StoryPDF(c *fiber.Ctx) error {
	id, ok := storyID(c)
	if !ok {
		return storyNotFound(c)
	}
	story, err := db.GetStoryForMember(c.UserContext(), id, currentUser(c).ID)
	if errors.Is(err, db.ErrStoryNotFound) {
		return storyNotFound(c)
	}
	if err != nil {
		log.Printf("story pdf: %v", err)
		return internalError(c)
	}
	if story.Status != db.StatusFinished {
		return errorResponse(c, fiber.StatusConflict, codeStoryNotFinished,
			"Only finished stories have a PDF")
	}
	// Only for members: no shared caches should keep it.
	c.Set(fiber.HeaderCacheControl, "private, no-store")
	return sendBookPDF(c, story)
}

// SharedStoryPDF sends a shared story as a book PDF. Like the public
// page, it needs no login: the token is the permission.
func (h *Handler) SharedStoryPDF(c *fiber.Ctx) error {
	story, err := db.GetSharedStory(c.UserContext(), c.Params("token"))
	if errors.Is(err, db.ErrShareNotFound) {
		return errorResponse(c, fiber.StatusNotFound, codeShareNotFound, "No shared story has this link")
	}
	if err != nil {
		log.Printf("shared story pdf: %v", err)
		return internalError(c)
	}
	return sendBookPDF(c, story)
}

// sendBookPDF builds the PDF in memory (a story is small) so that a
// failure can still be answered with a JSON error instead of half a file.
func sendBookPDF(c *fiber.Ctx, story db.Story) error {
	book := pdf.Book{
		Title:      story.Title,
		FinishedAt: story.FinishedAt,
		Authors:    make([]string, 0, len(story.Authors)),
		Parts:      make([]string, 0, len(story.Contributions)),
	}
	for _, a := range story.Authors {
		book.Authors = append(book.Authors, a.Username)
	}
	for _, p := range story.Contributions {
		book.Parts = append(book.Parts, p.Text)
	}
	var out bytes.Buffer
	if err := pdf.Write(&out, book); err != nil {
		log.Printf("book pdf for story %d: %v", story.ID, err)
		return internalError(c)
	}
	c.Set(fiber.HeaderContentType, "application/pdf")
	c.Set(fiber.HeaderContentDisposition, pdfDisposition(story.Title))
	return c.Send(out.Bytes())
}

// pdfDisposition makes the download's file name from the title: a
// plain-ASCII `filename` for old clients, and the real title in
// `filename*` (RFC 6266 / RFC 8187, UTF-8 percent-encoded), which every
// current browser uses.
func pdfDisposition(title string) string {
	// Slashes and control characters don't belong in a file name.
	name := strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r < 0x20 || r == 0x7f {
			return '-'
		}
		return r
	}, strings.TrimSpace(title))
	if name == "" {
		name = "story"
	}
	return fmt.Sprintf(`attachment; filename="%s.pdf"; filename*=UTF-8''%s.pdf`,
		asciiFilename(name), percentEncode(name))
}

// turkishASCII spells Turkish letters without accents, so "Çay Şöleni"
// becomes "Cay Soleni" rather than "-ay -oleni".
var turkishASCII = strings.NewReplacer(
	"ç", "c", "Ç", "C", "ğ", "g", "Ğ", "G", "ı", "i", "İ", "I",
	"ö", "o", "Ö", "O", "ş", "s", "Ş", "S", "ü", "u", "Ü", "U",
)

// asciiFilename keeps letters, digits, spaces and a few safe marks, and
// turns anything else into "-" (runs of them into one).
func asciiFilename(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range turkishASCII.Replace(name) {
		ok := r < 0x80 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			strings.ContainsRune(" .,_-()!'", r))
		if ok {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteRune('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), " -.")
	if out == "" {
		return "story"
	}
	return out
}

// percentEncode encodes everything but RFC 8187's attr-char set.
func percentEncode(s string) string {
	const safe = "!#$&+-.^_`|~"
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(safe, c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
