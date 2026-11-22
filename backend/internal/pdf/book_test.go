package pdf

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/signintech/gopdf"
)

// fakeMeasure makes every character half the font size wide, so the
// layout tests don't depend on the font.
func fakeMeasure(s style, text string) float64 {
	return float64(utf8.RuneCountInString(text)) * s.size / 2
}

// perChar measures 1 point per character.
func perChar(text string) float64 { return float64(utf8.RuneCountInString(text)) }

func TestWrap(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		width func(int) float64
		want  []string
	}{
		{"fits on one line", []string{"a", "bb", "c"}, fixedWidth(10), []string{"a bb c"}},
		{"breaks between words", []string{"aaa", "bbb", "ccc"}, fixedWidth(7), []string{"aaa bbb", "ccc"}},
		{"breaks a word longer than a line", []string{"abcdefghij", "k"}, fixedWidth(4), []string{"abcd", "efgh", "ij k"}},
		{"breaks between characters, not bytes", []string{"çğıöşü"}, fixedWidth(4), []string{"çğıö", "şü"}},
		{"always moves on, even if no character fits", []string{"ab"}, fixedWidth(0), []string{"a", "b"}},
		{"line widths by index", []string{"aa", "bb", "cc", "dd"}, func(i int) float64 {
			if i == 0 {
				return 2 // narrower first line, as beside the drop cap
			}
			return 5
		}, []string{"aa", "bb cc", "dd"}},
		{"no words", nil, fixedWidth(5), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := wrap(tt.words, 0, tt.width, perChar); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSplitDropCap(t *testing.T) {
	tests := []struct{ word, cap, rest string }{
		{"Once", "O", "nce"},
		{"İstanbul", "İ", "stanbul"},
		{"“Hello", "“H", "ello"}, // an opening quote goes with the letter
		{"—Yes", "—Y", "es"},
		{"A", "A", ""},
		{"7th", "7", "th"},
		// No letter or digit first: no drop cap.
		{"...", "", "..."},
		{"—", "", "—"},
		{"…and", "…a", "nd"},
		{"“😀”", "", "“😀”"},
	}
	for _, tt := range tests {
		cap, rest := splitDropCap(tt.word)
		if cap != tt.cap || rest != tt.rest {
			t.Errorf("splitDropCap(%q) = %q, %q; want %q, %q", tt.word, cap, rest, tt.cap, tt.rest)
		}
	}
}

// The drop cap's size depends on capHeight matching the embedded font.
func TestCapHeight(t *testing.T) {
	table := func(tag string) []byte {
		t.Helper()
		n := int(binary.BigEndian.Uint16(regularTTF[4:6]))
		for i := range n {
			entry := regularTTF[12+16*i : 28+16*i]
			if string(entry[:4]) == tag {
				offset := binary.BigEndian.Uint32(entry[8:12])
				return regularTTF[offset:]
			}
		}
		t.Fatalf("the font has no %q table", tag)
		return nil
	}
	unitsPerEm := float64(binary.BigEndian.Uint16(table("head")[18:20]))
	capUnits := float64(int16(binary.BigEndian.Uint16(table("OS/2")[88:90])))
	if got := capUnits / unitsPerEm; math.Abs(got-capHeight) > 0.002 {
		t.Errorf("the font's cap height is %.4f of the size, but capHeight is %.4f", got, capHeight)
	}
}

// The letters a Turkish story needs are all in the font.
func TestFontHasTurkish(t *testing.T) {
	doc := &gopdf.GoPdf{}
	doc.Start(gopdf.Config{PageSize: *gopdf.PageSizeA5})
	if err := doc.AddTTFFontData(string(regular), regularTTF); err != nil {
		t.Fatal(err)
	}
	if err := doc.AddTTFFontData(string(bold), boldTTF); err != nil {
		t.Fatal(err)
	}
	g := newGlyphs(doc)
	for _, r := range "ğüşıöçĞÜŞİÖÇâî“”‘’…—*" {
		if !g.has(r) {
			t.Errorf("the font has no %q", r)
		}
	}
	if g.err != nil {
		t.Fatal(g.err)
	}
}

func TestKeepDrawable(t *testing.T) {
	noEmoji := func(r rune) bool { return r < 0x2000 }
	got := keepDrawable("Çay 😀 time\tnow\nnext\u200dline\u0007", noEmoji)
	if want := "Çay  time now\nnextline"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLayoutShortStory(t *testing.T) {
	at := time.Date(2026, 11, 21, 23, 30, 0, 0, time.FixedZone("TR", 3*60*60))
	runs, pages := layout(Book{
		Title:      "Tea",
		Authors:    []string{"alice", "bob"},
		FinishedAt: &at,
		Parts:      []string{"Once upon a time.", "The end."},
	}, fakeMeasure)
	if pages != 1 {
		t.Fatalf("pages: got %d, want 1", pages)
	}
	texts := runTexts(runs)
	// The date is in UTC: 23:30 in Turkey is 20:30 UTC, the same day.
	for _, want := range []string{"Tea", "alice, bob", "21.11.2026", "O", "nce upon a time. The end."} {
		if !contains(texts, want) {
			t.Errorf("missing %q in %q", want, texts)
		}
	}
	if n := count(texts, ornament); n != 2 {
		t.Errorf("ornaments: got %d, want 2 (under the header and at the end)", n)
	}
	// A single page has no page number.
	for _, r := range runs {
		if r.style == pageNumberStyle {
			t.Errorf("unexpected page number %q on a one-page book", r.text)
		}
	}
}

func TestLayoutDropCapIndentsThreeLines(t *testing.T) {
	runs, _ := layout(Book{Title: "T", Parts: []string{strings.Repeat("word ", 200)}}, fakeMeasure)
	var capRun *run
	var body []run
	for i, r := range runs {
		switch r.style {
		case dropCapStyle:
			capRun = &runs[i]
		case bodyStyle:
			body = append(body, r)
		}
	}
	if capRun == nil || capRun.text != "w" {
		t.Fatalf("drop cap: got %+v, want \"w\"", capRun)
	}
	if len(body) < dropCapLines+1 {
		t.Fatalf("only %d body lines", len(body))
	}
	for i, r := range body[:dropCapLines] {
		if r.x <= marginX {
			t.Errorf("line %d beside the drop cap starts at x=%v, want it indented", i, r.x)
		}
	}
	if body[dropCapLines].x != marginX {
		t.Errorf("line %d starts at x=%v, want the margin %v", dropCapLines, body[dropCapLines].x, marginX)
	}
	// The drop cap's baseline is the third line's.
	if capRun.y != body[dropCapLines-1].y {
		t.Errorf("drop cap baseline %v, want the third line's %v", capRun.y, body[dropCapLines-1].y)
	}
	if !strings.HasPrefix(body[0].text, "ord") {
		t.Errorf("first line %q should continue the word after the drop cap", body[0].text)
	}
}

func TestLayoutLongStoryHasPageNumbers(t *testing.T) {
	parts := make([]string, 300)
	for i := range parts {
		parts[i] = "Another sentence in a long story."
	}
	runs, pages := layout(Book{Title: "Long", Parts: parts}, fakeMeasure)
	if pages < 2 {
		t.Fatalf("pages: got %d, want more than 1", pages)
	}
	numbers := map[int]string{}
	for _, r := range runs {
		if r.page < 0 || r.page >= pages {
			t.Fatalf("run %q on page %d of %d", r.text, r.page, pages)
		}
		if r.y > pageHeight-marginBottom && r.style != pageNumberStyle {
			t.Errorf("run %q at y=%v runs into the bottom margin", r.text, r.y)
		}
		if r.style == pageNumberStyle {
			numbers[r.page] = r.text
		}
	}
	for p := 0; p < pages; p++ {
		if numbers[p] == "" {
			t.Errorf("page %d has no page number", p+1)
		}
	}
	if numbers[1] != "2" {
		t.Errorf("second page's number: got %q, want \"2\"", numbers[1])
	}
}

func TestLayoutEmptyAndTinyStories(t *testing.T) {
	runs, pages := layout(Book{Title: "Nothing"}, fakeMeasure)
	if pages != 1 || count(runTexts(runs), ornament) != 2 {
		t.Errorf("empty story: %d pages, runs %q", pages, runTexts(runs))
	}
	for _, r := range runs {
		if r.style == dropCapStyle || r.style == bodyStyle {
			t.Errorf("empty story has text %q", r.text)
		}
	}

	runs, _ = layout(Book{Title: "One", Parts: []string{"A"}}, fakeMeasure)
	if !contains(runTexts(runs), "A") {
		t.Errorf("one-letter story: runs %q", runTexts(runs))
	}

	// A line break inside a part starts a new line.
	runs, _ = layout(Book{Title: "Lines", Parts: []string{"First line\nsecond line"}}, fakeMeasure)
	if texts := runTexts(runs); !contains(texts, "irst line") || !contains(texts, "second line") {
		t.Errorf("line break: runs %q", texts)
	}

	// Text that starts with only punctuation gets no drop cap, and keeps
	// its first word whole.
	runs, _ = layout(Book{Title: "Dots", Parts: []string{"... and then nothing."}}, fakeMeasure)
	for _, r := range runs {
		if r.style == dropCapStyle {
			t.Errorf("punctuation-only start has a drop cap %q", r.text)
		}
	}
	if texts := runTexts(runs); !contains(texts, "... and then nothing.") {
		t.Errorf("punctuation-only start: runs %q", texts)
	}
}

// A header too tall for one page (a long title and a long byline) moves
// on to the next page instead of running off the bottom, and the drop
// cap starts where its three lines fit.
func TestLayoutTallHeader(t *testing.T) {
	authors := make([]string, 120)
	for i := range authors {
		authors[i] = "someone_" + strings.Repeat("x", i%10)
	}
	runs, pages := layout(Book{
		Title:   strings.Repeat("Long title ", 30),
		Authors: authors,
		Parts:   []string{strings.Repeat("word ", 300)},
	}, fakeMeasure)
	if pages < 2 {
		t.Fatalf("pages: got %d, want the header to spill onto a second page", pages)
	}
	var capRun *run
	var body []run
	for i, r := range runs {
		if r.style != pageNumberStyle && r.y > pageHeight-marginBottom {
			t.Errorf("run %q at y=%v runs into the bottom margin", r.text, r.y)
		}
		switch r.style {
		case dropCapStyle:
			capRun = &runs[i]
		case bodyStyle:
			body = append(body, r)
		}
	}
	if capRun == nil || len(body) < dropCapLines {
		t.Fatalf("drop cap %+v, %d body lines", capRun, len(body))
	}
	for i, r := range body[:dropCapLines] {
		if r.page != capRun.page {
			t.Errorf("line %d beside the drop cap is on page %d, the drop cap on page %d", i, r.page+1, capRun.page+1)
		}
	}
}

const turkish = "Ejderhanın çay partisi: ŞIK İstanbul ışıkları, ğüşıöç."

// A failing glyph check is an error, not a quietly emptied text: here
// no fonts are loaded, so the check can't run.
func TestGlyphsReportTheirError(t *testing.T) {
	doc := &gopdf.GoPdf{}
	doc.Start(gopdf.Config{PageSize: *gopdf.PageSizeA5})
	g := newGlyphs(doc)
	if g.has('A') {
		t.Error("has('A') without fonts: got true")
	}
	if g.err == nil {
		t.Error("no error recorded for a failed check")
	}
}

func TestWrite(t *testing.T) {
	at := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	book := Book{
		Title:      "Çay Partisi 🐉",
		Authors:    []string{"alice", "Çağrı"},
		FinishedAt: &at,
		Parts:      []string{turkish, "An emoji 😀 is left out.\nA new line.", "Ελληνικά και кириллица are left out.", strings.Repeat("x", 300)},
	}
	var out bytes.Buffer
	if err := Write(&out, book); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !bytes.HasPrefix(out.Bytes(), []byte("%PDF-")) {
		t.Fatalf("output doesn't start with %%PDF-: %q", out.Bytes()[:min(20, out.Len())])
	}
	if !bytes.Contains(out.Bytes(), []byte("/FontFile2")) {
		t.Error("the font isn't embedded")
	}

	var empty bytes.Buffer
	if err := Write(&empty, Book{Title: "Empty"}); err != nil {
		t.Fatalf("Write (empty story): %v", err)
	}

	// The text itself can only be read back with a PDF tool: the text in
	// the file is glyph numbers of the embedded font, not letters.
	pdftotext, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext not installed; skipping the text check")
	}
	path := filepath.Join(t.TempDir(), "book.pdf")
	if err := os.WriteFile(path, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	text, err := exec.Command(pdftotext, path, "-").Output()
	if err != nil {
		t.Fatalf("pdftotext: %v", err)
	}
	// Join the lines so the check doesn't depend on where they wrap.
	got := strings.Join(strings.Fields(string(text)), " ")
	for _, want := range []string{"Çay Partisi", "alice, Çağrı", "21.11.2026", "jderhanın çay partisi: ŞIK İstanbul ışıkları, ğüşıöç.", "An emoji is left out.", "A new line.", "are left out."} {
		if !strings.Contains(got, want) {
			t.Errorf("PDF text is missing %q:\n%s", want, got)
		}
	}
	if strings.ContainsAny(got, "😀🐉") {
		t.Errorf("emoji should be left out:\n%s", got)
	}
	// Newsreader has no Greek or Cyrillic.
	if strings.ContainsAny(got, "Ελкир") {
		t.Errorf("Greek and Cyrillic should be left out:\n%s", got)
	}
}

func runTexts(runs []run) []string {
	texts := make([]string, len(runs))
	for i, r := range runs {
		texts[i] = r.text
	}
	return texts
}

func contains(texts []string, want string) bool {
	for _, t := range texts {
		if t == want {
			return true
		}
	}
	return false
}

func count(texts []string, want string) int {
	n := 0
	for _, t := range texts {
		if t == want {
			n++
		}
	}
	return n
}
