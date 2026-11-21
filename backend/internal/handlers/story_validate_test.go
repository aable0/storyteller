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

func TestNewInviteToken(t *testing.T) {
	a, err := newInviteToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newInviteToken()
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
