package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"

	"storyteller/internal/db"
)

// Story rules. Lengths are counted in characters (runes), not bytes, so
// "ş" or "ğ" count as one, like the client's counter shows.
const (
	maxTitleLength = 100
	minLimitChars  = 10 // the same range is a CHECK rule in migration 00003
	maxLimitChars  = 2000
)

// validateStoryInput cleans up a new story's fields (trims the title)
// and checks them. It returns the cleaned request, or the first rule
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
	return req, nil
}

// newInviteToken returns a random, URL-safe invite token. 16 random
// bytes (128 bits) can't be guessed, and base64url turns them into 22
// characters that need no escaping in a link.
func newInviteToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
