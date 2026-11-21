// Turns the backend's error codes (docs/api.md) into text for the user.
// This is the only place that does it, so Phase 2 (i18n) only has to
// replace these English strings with translations.

const messages: Record<string, string> = {
	invalid_body: 'Something was wrong with the request. Please try again.',
	invalid_credentials: 'Wrong username or password.',
	unauthenticated: 'Please log in.',
	invalid_username: 'Usernames are 3–20 characters: letters, digits and _.',
	invalid_email: "That email address doesn't look right.",
	password_too_short: 'The password must be at least 8 characters.',
	password_too_long: 'The password is too long.',
	username_taken: 'That username is already taken.',
	email_taken: 'An account with that email already exists.',
	not_found: "That page or action doesn't exist.",
	method_not_allowed: "That action isn't possible here.",
	internal_error: 'Something went wrong on our side. Please try again.',
	network_error: "Can't reach the server. Check your connection and try again.",
	// Client-side only (not from the API):
	passwords_dont_match: "The passwords don't match."
};

/** The message for an error code, with a generic fallback. */
export function errorMessage(code: string): string {
	return messages[code] ?? messages.internal_error;
}
