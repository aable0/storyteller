package handlers

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Signup rules. The client checks the same rules in the form; these are
// the ones that actually count.
const (
	minPasswordLength = 8   // characters
	maxPasswordBytes  = 72  // bcrypt ignores anything after 72 bytes
	maxEmailLength    = 254 // the practical limit for an email address
)

// usernamePattern: 3–20 ASCII letters, digits or underscores.
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)

// validationError says which rule a signup broke. code goes into the
// API response's "code" field.
type validationError struct {
	code    string
	message string
}

// validateRegister cleans up the signup fields (trims spaces, lowercases
// the email) and checks them. It returns the cleaned request, or the
// first rule that was broken.
func validateRegister(req registerRequest) (registerRequest, *validationError) {
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if !usernamePattern.MatchString(req.Username) {
		return req, &validationError{codeInvalidUsername,
			"Username must be 3-20 characters: letters, digits and _"}
	}
	if !validEmail(req.Email) {
		return req, &validationError{codeInvalidEmail, "Email address is not valid"}
	}
	// The password is used exactly as typed: spaces are allowed.
	if utf8.RuneCountInString(req.Password) < minPasswordLength {
		return req, &validationError{codePasswordTooShort, "Password must be at least 8 characters"}
	}
	if len(req.Password) > maxPasswordBytes {
		return req, &validationError{codePasswordTooLong, "Password is longer than 72 bytes"}
	}
	return req, nil
}

// validEmail is deliberately loose: it only catches obvious typos.
// Without sending a confirmation email there's no way to know an
// address really exists.
func validEmail(email string) bool {
	if email == "" || len(email) > maxEmailLength {
		return false
	}
	addr, err := mail.ParseAddress(email)
	// ParseAddress also accepts forms like "Bob <bob@example.com>";
	// requiring the result to equal the input allows only the bare address.
	if err != nil || addr.Address != email {
		return false
	}
	at := strings.LastIndex(email, "@")
	domain := email[at+1:]
	return strings.Contains(domain, ".") && !strings.HasSuffix(domain, ".")
}
