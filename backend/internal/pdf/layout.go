package pdf

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The page and type sizes, in points (1/72 inch). The page is A5, a
// book's size, and the styles follow the library's book page
// (StoryReader.svelte): stone ink on cream paper, an amber drop cap.
const (
	pageWidth    = 419.53 // A5
	pageHeight   = 595.28
	marginX      = 52
	marginTop    = 60
	marginBottom = 64
	textWidth    = pageWidth - 2*marginX

	bodySize       = 11.5
	bodyLineHeight = 17
	titleSize      = 20
	titleLineGap   = 26
	metaSize       = 9.5
	metaLineGap    = 14
	ornamentSize   = 16
	pageNumberSize = 8.5

	// capHeight is how tall Newsreader's capitals are, as a share of
	// the font size (sCapHeight 1340 of 2000 units; TestCapHeight reads
	// it from the embedded font). The drop cap uses it to span
	// exactly dropCapLines lines: its top lines up with the first line's
	// capitals and its baseline sits on the last line's baseline.
	capHeight    = 0.67
	dropCapLines = 3
	dropCapSize  = ((dropCapLines-1)*bodyLineHeight + capHeight*bodySize) / capHeight
	dropCapGap   = 4

	// The ornament under the header and after the text, as in the
	// reader. Newsreader has no ornaments (no ⁂ or ❦), so it's three
	// spaced asterisks.
	ornament = "*   *   *"
)

type colour struct{ r, g, b uint8 }

// The reader's Tailwind colours.
var (
	paper    = colour{255, 251, 235} // amber-50
	stone900 = colour{28, 25, 23}
	stone500 = colour{120, 113, 108}
	stone400 = colour{168, 162, 158}
	amber900 = colour{120, 53, 15}
)

type fontName string

const (
	regular fontName = "serif"
	// The SemiBold cut, as the reader's font-semibold.
	bold fontName = "serif-bold"
)

type style struct {
	font   fontName
	size   float64
	colour colour
}

var (
	titleStyle      = style{bold, titleSize, stone900}
	metaStyle       = style{regular, metaSize, stone500}
	ornamentStyle   = style{regular, ornamentSize, stone400}
	bodyStyle       = style{regular, bodySize, stone900}
	dropCapStyle    = style{bold, dropCapSize, amber900}
	pageNumberStyle = style{regular, pageNumberSize, stone400}
)

// run is one piece of text placed on a page: page is 0-based, x is the
// left edge and y the baseline, from the page's top-left corner.
type run struct {
	page  int
	x, y  float64
	text  string
	style style
}

// measureFunc gives the width of text in a style, in points.
type measureFunc func(s style, text string) float64

// layout places every piece of the book on pages and returns the runs
// and the number of pages. It only measures text, it draws nothing, so
// the tests can run it with a fake measure. The book's text must already
// be limited to characters the font has (see keepDrawable).
func layout(b Book, measure measureFunc) (runs []run, pages int) {
	l := &layouter{measure: measure, pages: 1, y: marginTop}

	// Header: title, names, date, ornament. All centred. l.y is always
	// the baseline of the next thing to place.
	l.y += titleSize
	for i, line := range wrap(strings.Fields(b.Title), 0, fixedWidth(textWidth), l.measureIn(titleStyle)) {
		if i > 0 {
			l.y += titleLineGap
		}
		l.nextLine()
		l.centred(line, titleStyle)
	}
	l.y += 22
	if len(b.Authors) > 0 {
		names := strings.Fields(strings.Join(b.Authors, ", "))
		for _, line := range wrap(names, 0, fixedWidth(textWidth), l.measureIn(metaStyle)) {
			l.nextLine()
			l.centred(line, metaStyle)
			l.y += metaLineGap
		}
	}
	if b.FinishedAt != nil {
		// Language-free on purpose (no month names), and in UTC: the
		// server doesn't know the reader's time zone.
		l.nextLine()
		l.centred(b.FinishedAt.UTC().Format("02.01.2006"), metaStyle)
		l.y += metaLineGap
	}
	l.y += 10
	l.nextLine()
	l.centred(ornament, ornamentStyle)
	l.y += 34

	l.body(b.Parts)

	// The end: the ornament again, on a new page if it doesn't fit.
	l.y += 14
	l.nextLine()
	l.centred(ornament, ornamentStyle)

	// Page numbers, only when there's more than one page.
	if l.pages > 1 {
		for p := 0; p < l.pages; p++ {
			n := strconv.Itoa(p + 1)
			l.runs = append(l.runs, run{
				page:  p,
				x:     (pageWidth - measure(pageNumberStyle, n)) / 2,
				y:     pageHeight - marginBottom/2,
				text:  n,
				style: pageNumberStyle,
			})
		}
	}
	return l.runs, l.pages
}

type layouter struct {
	measure measureFunc
	runs    []run
	pages   int
	y       float64 // the baseline of the next line on the current page
}

func (l *layouter) measureIn(s style) func(string) float64 {
	return func(text string) float64 { return l.measure(s, text) }
}

func (l *layouter) add(x float64, text string, s style) {
	l.runs = append(l.runs, run{page: l.pages - 1, x: x, y: l.y, text: text, style: s})
}

func (l *layouter) centred(text string, s style) {
	l.add((pageWidth-l.measure(s, text))/2, text, s)
}

// nextLine starts a new page if the line at l.y would run into the
// bottom margin.
func (l *layouter) nextLine() { l.needLines(1) }

// needLines starts a new page unless n body lines from l.y fit on this
// one. The drop cap uses it so it never straddles a page break.
func (l *layouter) needLines(n int) {
	if l.y+float64(n-1)*bodyLineHeight > pageHeight-marginBottom {
		l.pages++
		l.y = marginTop + bodySize
	}
}

// body lays out the story text: the parts joined by spaces, as in the
// reader, with a line break wherever a part has one. The first letter
// becomes a drop cap, and the first lines leave room for it.
func (l *layouter) body(parts []string) {
	paragraphs := strings.Split(strings.Join(parts, " "), "\n")
	measure := l.measureIn(bodyStyle)
	line := 0         // lines laid out so far, across paragraphs
	capTried := false // whether the first word was looked at for a drop cap
	capLine := -1     // the line the drop cap starts on, once placed
	capIndent := 0.0  // how far the lines beside the drop cap are indented
	width := func(i int) float64 {
		if capLine >= 0 && i >= capLine && i < capLine+dropCapLines {
			return textWidth - capIndent
		}
		return textWidth
	}

	for _, paragraph := range paragraphs {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			// An empty line in the text stays an empty line.
			l.nextLine()
			line++
			l.y += bodyLineHeight
			continue
		}
		if !capTried {
			capTried = true
			// A text that doesn't start with a letter or digit gets no drop
			// cap (see splitDropCap).
			if cap, rest := splitDropCap(words[0]); cap != "" {
				if rest == "" {
					words = words[1:]
				} else {
					words[0] = rest
				}
				l.needLines(dropCapLines)
				capLine = line
				capIndent = l.measure(dropCapStyle, cap) + dropCapGap
				// Its baseline is on the last line it spans.
				l.runs = append(l.runs, run{
					page: l.pages - 1, x: marginX, y: l.y + (dropCapLines-1)*bodyLineHeight,
					text: cap, style: dropCapStyle,
				})
				if len(words) == 0 {
					// The whole text was one letter.
					line++
					l.y += bodyLineHeight
					continue
				}
			}
		}
		for _, text := range wrap(words, line, width, measure) {
			l.nextLine()
			x := float64(marginX)
			if w := width(line); w < textWidth {
				x += textWidth - w
			}
			l.add(x, text, bodyStyle)
			line++
			l.y += bodyLineHeight
		}
	}
	// A short text still needs the space the drop cap takes.
	if capLine >= 0 && line < capLine+dropCapLines {
		l.y += float64(capLine+dropCapLines-line) * bodyLineHeight
	}
}

// splitDropCap takes the first letter off a word, like CSS
// ::first-letter: punctuation in front of it (an opening quote or a
// dash) goes with it. A word that doesn't have a letter or digit right
// after that punctuation ("...", "—", an emoji) gets no drop cap: cap is
// "" and rest is the whole word. The reader uses the same rule
// (hasDropCap in client/src/lib/stories.ts).
func splitDropCap(word string) (cap, rest string) {
	i := 0
	for i < len(word) {
		r, size := utf8.DecodeRuneInString(word[i:])
		i += size
		if unicode.IsPunct(r) {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return word[:i], word[i:]
		}
		break
	}
	return "", word
}

func fixedWidth(w float64) func(int) float64 {
	return func(int) float64 { return w }
}

// wrap fills lines with words, greedily. Line i (counting from first)
// may be width(i) wide. A word that's too long for a line on its own is
// broken between characters.
func wrap(words []string, first int, width func(int) float64, measure func(string) float64) []string {
	var lines []string
	current := ""
	for _, word := range words {
		for word != "" {
			candidate := word
			if current != "" {
				candidate = current + " " + word
			}
			max := width(first + len(lines))
			if measure(candidate) <= max {
				current, word = candidate, ""
				continue
			}
			if current != "" {
				lines = append(lines, current)
				current = ""
				continue
			}
			// The word alone is too wide: keep as many characters as fit
			// (at least one, so this always moves on).
			cut := fitPrefix(word, max, measure)
			lines = append(lines, word[:cut])
			word = word[cut:]
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

// fitPrefix returns the byte length of the longest prefix of word (at
// least one character) that's no wider than max.
func fitPrefix(word string, max float64, measure func(string) float64) int {
	_, cut := utf8.DecodeRuneInString(word)
	for i, r := range word {
		end := i + utf8.RuneLen(r)
		if i > 0 && measure(word[:end]) > max {
			break
		}
		cut = end
	}
	return cut
}

// keepDrawable leaves out the characters the font can't draw (emoji,
// for example), so they don't turn into gaps or boxes. Line breaks stay,
// and any other whitespace becomes a plain space.
func keepDrawable(s string, has func(rune) bool) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r) || !has(r):
			return -1 // left out
		}
		return r
	}, s)
}
