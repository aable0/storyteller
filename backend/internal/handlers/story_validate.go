package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"storyteller/internal/db"
)

// Story rules. Lengths are counted in characters (runes), not bytes, so
// "ş" or "ğ" count as one, like the client's counter shows.
const (
	maxTitleLength = 100
	minLimitChars  = 10 // the same range is a CHECK rule in migration 00003
	maxLimitChars  = 2000
	minBlindWindow = 1 // the same range is a CHECK rule in migration 00007
	maxBlindWindow = 10

	maxWordLength     = 50  // characters in a "one word" turn
	maxSentenceLength = 300 // characters in a "one sentence" turn
)

// validateStoryInput cleans up a new story's fields (trims the title,
// and fills in the default visibility, "full") and checks them. It returns the cleaned request, or the first rule
// that was broken.
func validateStoryInput(req createStoryRequest) (createStoryRequest, *validationError) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || utf8.RuneCountInString(req.Title) > maxTitleLength {
		return req, &validationError{codeInvalidTitle, "Title must be 1-100 characters"}
	}

	switch req.LimitType {
	case db.LimitWord, db.LimitSentence:
		if req.LimitChars != nil {
			return req, &validationError{codeInvalidLimit, "limitChars is only allowed with limitType \"chars\""}
		}
	case db.LimitChars:
		if req.LimitChars == nil || *req.LimitChars < minLimitChars || *req.LimitChars > maxLimitChars {
			return req, &validationError{codeInvalidLimit,
				fmt.Sprintf("limitChars must be %d-%d", minLimitChars, maxLimitChars)}
		}
	default:
		return req, &validationError{codeInvalidLimit, `limitType must be "word", "sentence" or "chars"`}
	}

	switch req.Visibility {
	case "", db.VisibilityFull:
		req.Visibility = db.VisibilityFull
		if req.BlindWindow != nil {
			return req, &validationError{codeInvalidVisibility, "blindWindow is only allowed with visibility \"blind\""}
		}
	case db.VisibilityBlind:
		if req.BlindWindow == nil || *req.BlindWindow < minBlindWindow || *req.BlindWindow > maxBlindWindow {
			return req, &validationError{codeInvalidVisibility,
				fmt.Sprintf("blindWindow must be %d-%d", minBlindWindow, maxBlindWindow)}
		}
	default:
		return req, &validationError{codeInvalidVisibility, `visibility must be "full" or "blind"`}
	}
	return req, nil
}

// validateContribution cleans up a turn's text (trims it, and turns
// Windows line breaks into plain \n) and checks it against the story's
// contribution limit. It returns the cleaned text, or the first rule that
// was broken.
//
// "One word" means no whitespace inside (punctuation is fine: "dragon,").
// "One sentence" is a soft rule (README): only line breaks and very long
// texts are rejected, so "Dr. Who came." is allowed. "N characters" is
// strict.
func validateContribution(limitType string, limitChars *int, text string) (string, *validationError) {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return text, &validationError{codeContributionEmpty, "The text is empty"}
	}
	length := utf8.RuneCountInString(text)
	tooLong := &validationError{codeContributionTooLong, "The text is longer than this story allows"}

	switch limitType {
	case db.LimitWord:
		if strings.IndexFunc(text, unicode.IsSpace) >= 0 {
			return text, &validationError{codeContributionNotOneWord, "Only one word (no spaces) is allowed"}
		}
		if length > maxWordLength {
			return text, tooLong
		}
	case db.LimitSentence:
		if strings.ContainsAny(text, "\n\r") {
			return text, &validationError{codeContributionNotOneSentence, "A sentence can't contain line breaks"}
		}
		if length > maxSentenceLength {
			return text, tooLong
		}
	case db.LimitChars:
		if limitChars == nil || length > *limitChars {
			return text, tooLong
		}
	default:
		// The database only allows the three types above.
		return text, tooLong
	}
	return text, nil
}

// newToken returns a random, URL-safe token for an invite link or a
// public share link. 16 random bytes (128 bits) can't be guessed, and
// base64url turns them into 22 characters that need no escaping in a
// link.
func newToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
