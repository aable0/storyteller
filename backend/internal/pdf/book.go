// Package pdf makes a finished story's book PDF: the library's book
// page (title, names, date, the text with a drop cap) on cream A5 pages.
//
// The PDF has no words of its own (no "Written by", no "The End"), so
// it needs no translations: the server doesn't know the reader's
// language. It never shows author colours or edit marks.
//
// The font is Newsreader, the app's story font (SIL Open Font License,
// see fonts/OFL.txt): its static "16pt" (text) cut, Regular and
// SemiBold, embedded in the binary, so the PDF looks like the reader on
// any server. It covers Latin, including Turkish, but not Greek or
// Cyrillic. Only the characters used are written into each PDF.
// Characters the font lacks (Greek, Cyrillic, emoji) are left out.
package pdf

import (
	_ "embed"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/signintech/gopdf"
)

var (
	//go:embed fonts/Newsreader16pt-Regular.ttf
	regularTTF []byte
	//go:embed fonts/Newsreader16pt-SemiBold.ttf
	boldTTF []byte
)

// Book is what goes into the PDF.
type Book struct {
	Title string
	// Authors is the byline, in order.
	Authors []string
	// FinishedAt is shown as a date, if set.
	FinishedAt *time.Time
	// Parts are the story's contributions in turn order. A line break
	// inside a part starts a new line.
	Parts []string
}

// Write writes b as a PDF to w.
func Write(w io.Writer, b Book) error {
	doc := &gopdf.GoPdf{}
	doc.Start(gopdf.Config{PageSize: *gopdf.PageSizeA5})
	if err := doc.AddTTFFontData(string(regular), regularTTF); err != nil {
		return fmt.Errorf("pdf: load regular font: %w", err)
	}
	if err := doc.AddTTFFontData(string(bold), boldTTF); err != nil {
		return fmt.Errorf("pdf: load bold font: %w", err)
	}

	g := newGlyphs(doc)
	// A font without "A" is the wrong file, not a story full of emoji.
	if !g.has('A') && g.err == nil {
		return fmt.Errorf("pdf: the embedded font has no %q", 'A')
	}
	b = drawable(b, g.has)
	if g.err != nil {
		return fmt.Errorf("pdf: font check: %w", g.err)
	}
	doc.SetInfo(gopdf.PdfInfo{
		Title:   b.Title,
		Author:  strings.Join(b.Authors, ", "),
		Creator: "StoryTeller",
	})

	// gopdf only fails to measure when no font is set; keep the first
	// error and report it after the layout.
	var measureErr error
	measure := func(s style, text string) float64 {
		if err := doc.SetFont(string(s.font), "", s.size); err != nil {
			measureErr = err
			return 0
		}
		width, err := doc.MeasureTextWidth(text)
		if err != nil && measureErr == nil {
			measureErr = err
		}
		return width
	}
	runs, pages := layout(b, measure)
	if measureErr != nil {
		return fmt.Errorf("pdf: measure text: %w", measureErr)
	}

	byPage := make([][]run, pages)
	for _, r := range runs {
		byPage[r.page] = append(byPage[r.page], r)
	}
	for _, pageRuns := range byPage {
		doc.AddPage()
		doc.SetFillColor(paper.r, paper.g, paper.b)
		doc.RectFromUpperLeftWithStyle(0, 0, pageWidth, pageHeight, "F")
		for _, r := range pageRuns {
			if err := doc.SetFont(string(r.style.font), "", r.style.size); err != nil {
				return fmt.Errorf("pdf: set font: %w", err)
			}
			doc.SetTextColor(r.style.colour.r, r.style.colour.g, r.style.colour.b)
			// gopdf's Text puts the baseline at y.
			doc.SetXY(r.x, r.y)
			if err := doc.Text(r.text); err != nil {
				return fmt.Errorf("pdf: draw text: %w", err)
			}
		}
	}

	if _, err := doc.WriteTo(w); err != nil {
		return fmt.Errorf("pdf: write: %w", err)
	}
	return nil
}

// glyphs reports whether both fonts (regular and bold) can draw a
// character. Text can end up in either one (the drop cap is bold), so a
// character must be in both. If a check fails, it remembers the first
// error and answers false from then on; Write checks err afterwards, so
// a failing check can't quietly empty the text.
type glyphs struct {
	doc   *gopdf.GoPdf
	known map[rune]bool
	err   error
}

func newGlyphs(doc *gopdf.GoPdf) *glyphs {
	return &glyphs{doc: doc, known: map[rune]bool{}}
}

func (g *glyphs) has(r rune) bool {
	if g.err != nil {
		return false
	}
	if ok, seen := g.known[r]; seen {
		return ok
	}
	ok := true
	for _, f := range []fontName{regular, bold} {
		if err := g.doc.SetFont(string(f), "", bodySize); err != nil {
			g.err = err
			return false
		}
		in, err := g.doc.IsCurrFontContainGlyph(r)
		if err != nil {
			g.err = err
			return false
		}
		ok = ok && in
	}
	g.known[r] = ok
	return ok
}

// drawable returns b with every character the font can't draw left out.
func drawable(b Book, has func(rune) bool) Book {
	out := Book{
		Title:      strings.TrimSpace(keepDrawable(b.Title, has)),
		FinishedAt: b.FinishedAt,
		Authors:    make([]string, len(b.Authors)),
		Parts:      make([]string, len(b.Parts)),
	}
	for i, a := range b.Authors {
		out.Authors[i] = keepDrawable(a, has)
	}
	for i, p := range b.Parts {
		out.Parts[i] = keepDrawable(p, has)
	}
	return out
}
