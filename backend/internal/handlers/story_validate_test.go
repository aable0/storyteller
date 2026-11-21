package handlers

import (
	"strings"
	"testing"
)

func TestValidateStoryInput(t *testing.T) {
	n := func(v int) *int { return &v }
	tests := []struct {
		name string
		req  createStoryRequest
		code string // "" means valid
	}{
		{"word", createStoryRequest{Title: "Dragons", LimitType: "word"}, ""},
		{"sentence", createStoryRequest{Title: "Dragons", LimitType: "sentence"}, ""},
		{"chars", createStoryRequest{Title: "Dragons", LimitType: "chars", LimitChars: n(280)}, ""},
		{"chars at minimum", createStoryRequest{Title: "x", LimitType: "chars", LimitChars: n(10)}, ""},
		{"chars at maximum", createStoryRequest{Title: "x", LimitType: "chars", LimitChars: n(2000)}, ""},
		{"title of 100 Turkish letters", createStoryRequest{Title: strings.Repeat("ş", 100), LimitType: "word"}, ""},

		{"empty title", createStoryRequest{Title: "", LimitType: "word"}, codeInvalidTitle},
		{"blank title", createStoryRequest{Title: "  \t ", LimitType: "word"}, codeInvalidTitle},
		{"title too long", createStoryRequest{Title: strings.Repeat("a", 101), LimitType: "word"}, codeInvalidTitle},
		{"missing type", createStoryRequest{Title: "x"}, codeInvalidLimit},
		{"unknown type", createStoryRequest{Title: "x", LimitType: "paragraph"}, codeInvalidLimit},
		{"chars without number", createStoryRequest{Title: "x", LimitType: "chars"}, codeInvalidLimit},
		{"chars too small", createStoryRequest{Title: "x", LimitType: "chars", LimitChars: n(9)}, codeInvalidLimit},
		{"chars too big", createStoryRequest{Title: "x", LimitType: "chars", LimitChars: n(2001)}, codeInvalidLimit},
		{"number with word", createStoryRequest{Title: "x", LimitType: "word", LimitChars: n(50)}, codeInvalidLimit},

		{"full", createStoryRequest{Title: "x", LimitType: "word", Visibility: "full"}, ""},
		{"blind at minimum", createStoryRequest{Title: "x", LimitType: "word", Visibility: "blind", BlindWindow: n(1)}, ""},
		{"blind at maximum", createStoryRequest{Title: "x", LimitType: "word", Visibility: "blind", BlindWindow: n(10)}, ""},
		{"blind without window", createStoryRequest{Title: "x", LimitType: "word", Visibility: "blind"}, codeInvalidVisibility},
		{"blind window 0", createStoryRequest{Title: "x", LimitType: "word", Visibility: "blind", BlindWindow: n(0)}, codeInvalidVisibility},
		{"blind window 11", createStoryRequest{Title: "x", LimitType: "word", Visibility: "blind", BlindWindow: n(11)}, codeInvalidVisibility},
		{"window with full", createStoryRequest{Title: "x", LimitType: "word", Visibility: "full", BlindWindow: n(3)}, codeInvalidVisibility},
		{"window without mode", createStoryRequest{Title: "x", LimitType: "word", BlindWindow: n(3)}, codeInvalidVisibility},
		{"unknown mode", createStoryRequest{Title: "x", LimitType: "word", Visibility: "secret"}, codeInvalidVisibility},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, verr := validateStoryInput(tt.req)
			got := ""
			if verr != nil {
				got = verr.code
			}
			if got != tt.code {
				t.Errorf("got %q, want %q", got, tt.code)
			}
		})
	}
}

func TestValidateStoryInputTrimsTitle(t *testing.T) {
	req, verr := validateStoryInput(createStoryRequest{Title: "  Dragons \n", LimitType: "word"})
	if verr != nil || req.Title != "Dragons" {
		t.Errorf("got %q, %v; want \"Dragons\", nil", req.Title, verr)
	}
}

// A story created without a visibility mode is "full", as stories were
// before blind mode existed.
func TestValidateStoryInputDefaultsToFull(t *testing.T) {
	req, verr := validateStoryInput(createStoryRequest{Title: "x", LimitType: "word"})
	if verr != nil || req.Visibility != "full" {
		t.Errorf("got %q, %v; want \"full\", nil", req.Visibility, verr)
	}
}

func TestNewToken(t *testing.T) {
	a, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 22 || a == b {
		t.Errorf("tokens %q and %q: want two different 22-character tokens", a, b)
	}
	if strings.ContainsAny(a, "+/=") {
		t.Errorf("token %q isn't URL-safe", a)
	}
}

func TestValidateContribution(t *testing.T) {
	n := func(v int) *int { return &v }
	tests := []struct {
		name       string
		limitType  string
		limitChars *int
		text       string
		code       string // "" means valid
	}{
		{"word", "word", nil, "dragon", ""},
		{"word with punctuation", "word", nil, "dragon,", ""},
		{"Turkish word", "word", nil, "çığlık", ""},
		{"emoji word", "word", nil, "🐉", ""},
		{"word with surrounding spaces", "word", nil, "  dragon \n", ""},
		{"two words", "word", nil, "red dragon", codeContributionNotOneWord},
		{"word with a tab", "word", nil, "red\tdragon", codeContributionNotOneWord},
		{"word with a no-break space", "word", nil, "red dragon", codeContributionNotOneWord},
		{"50-letter word", "word", nil, strings.Repeat("ş", 50), ""},
		{"51-letter word", "word", nil, strings.Repeat("ş", 51), codeContributionTooLong},

		{"sentence", "sentence", nil, "The dragon sneezed.", ""},
		{"abbreviation is fine (soft rule)", "sentence", nil, "Dr. Who met the dragon. It was rude.", ""},
		{"sentence with a line break", "sentence", nil, "The dragon\nsneezed.", codeContributionNotOneSentence},
		{"sentence with a Windows line break", "sentence", nil, "The dragon\r\nsneezed.", codeContributionNotOneSentence},
		{"300-character sentence", "sentence", nil, strings.Repeat("a", 300), ""},
		{"301-character sentence", "sentence", nil, strings.Repeat("a", 301), codeContributionTooLong},

		// 10 Turkish letters are 20 bytes: the limit counts characters.
		{"chars at the limit", "chars", n(10), strings.Repeat("ğ", 10), ""},
		{"chars over the limit", "chars", n(10), strings.Repeat("ğ", 11), codeContributionTooLong},
		{"emoji count as one", "chars", n(10), strings.Repeat("🐉", 10), ""},
		{"chars may have line breaks", "chars", n(50), "Line one.\n\nLine two.", ""},
		{"surrounding spaces don't count", "chars", n(10), "   0123456789   ", ""},

		{"empty", "chars", n(10), "", codeContributionEmpty},
		{"only whitespace", "sentence", nil, " \n\t ", codeContributionEmpty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, verr := validateContribution(tt.limitType, tt.limitChars, tt.text)
			got := ""
			if verr != nil {
				got = verr.code
			}
			if got != tt.code {
				t.Errorf("got %q, want %q", got, tt.code)
			}
		})
	}
}

func TestValidateContributionCleansText(t *testing.T) {
	n := 50
	got, verr := validateContribution("chars", &n, "  one\r\ntwo \n")
	if verr != nil || got != "one\ntwo" {
		t.Errorf("got %q, %v; want \"one\\ntwo\", nil", got, verr)
	}
}
