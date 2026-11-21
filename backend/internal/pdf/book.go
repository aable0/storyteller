// Package pdf makes a finished story's book PDF: the library's book
// page (title, names, date, the text with a drop cap) on cream A5 pages.
//
// The PDF has no words of its own (no "Written by", no "The End"), so
// it needs no translations: the server doesn't know the reader's
// language. It never shows author colours or edit marks.
//
// The font, Noto Serif (SIL Open Font License, see fonts/OFL.txt), is
// embedded in the binary, so Turkish and other Latin, Greek and Cyrillic
// text renders the same on any server. Only the characters used are
// written into each PDF. Characters the font lacks (emoji, for example)
// are left out.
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
	//go:embed fonts/NotoSerif-Regular.ttf
	regularTTF []byte
	//go:embed fonts/NotoSerif-Bold.ttf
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

	has, err := glyphChecker(doc)
	if err != nil {
		return err
	}
	b = drawable(b, has)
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

// glyphChecker reports whether both fonts (regular and bold) can draw a
// character. Text can end up in either one (the drop cap is bold), so a
// character must be in both.
func glyphChecker(doc *gopdf.GoPdf) (func(rune) bool, error) {
	var fails error
	known := map[rune]bool{}
	has := func(r rune) bool {
		if ok, seen := known[r]; seen {
			return ok
		}
		ok := true
		for _, f := range []fontName{regular, bold} {
			if err := doc.SetFont(string(f), "", bodySize); err != nil {
				fails = err
				return false
			}
			in, err := doc.IsCurrFontContainGlyph(r)
			if err != nil {
				fails = err
				return false
			}
			ok = ok && in
		}
		known[r] = ok
		return ok
	}
	// Check one character now, so a broken font fails here rather than
	// quietly leaving out every character.
	if !has('A') || fails != nil {
		return nil, fmt.Errorf("pdf: font check: %v", fails)
	}
	return func(r rune) bool { return fails == nil && has(r) }, nil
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
