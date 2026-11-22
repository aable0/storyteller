// Turns the backend's error codes (docs/api.md) into text for the user,
// in the current language. This is the only place that does it: a new
// API error code needs an entry here and an `error_*` message in both
// messages/en.json and messages/tr.json.

import { m } from '$lib/paraglide/messages';

const messages: Record<string, () => string> = {
	invalid_body: m.error_invalid_body,
	invalid_credentials: m.error_invalid_credentials,
	unauthenticated: m.error_unauthenticated,
	invalid_username: m.error_invalid_username,
	invalid_email: m.error_invalid_email,
	password_too_short: m.error_password_too_short,
	password_too_long: m.error_password_too_long,
	username_taken: m.error_username_taken,
	email_taken: m.error_email_taken,
	registration_code_invalid: m.error_registration_code_invalid,
	not_found: m.error_not_found,
	method_not_allowed: m.error_method_not_allowed,
	body_too_large: m.error_body_too_large,
	bad_request: m.error_bad_request,
	internal_error: m.error_internal_error,
	invalid_title: m.error_invalid_title,
	invalid_limit: m.error_invalid_limit,
	story_not_found: m.error_story_not_found,
	invite_not_found: m.error_invite_not_found,
	story_finished: m.error_story_finished,
	contribution_empty: m.error_contribution_empty,
	contribution_too_long: m.error_contribution_too_long,
	contribution_not_one_word: m.error_contribution_not_one_word,
	contribution_not_one_sentence: m.error_contribution_not_one_sentence,
	not_your_turn: m.error_not_your_turn,
	turn_taken: m.error_turn_taken,
	not_host: m.error_not_host,
	story_not_finished: m.error_story_not_finished,
	share_not_found: m.error_share_not_found,
	member_not_found: m.error_member_not_found,
	cannot_remove_host: m.error_cannot_remove_host,
	join_blocked: m.error_join_blocked,
	invalid_visibility: m.error_invalid_visibility,
	contribution_not_found: m.error_contribution_not_found,
	not_your_contribution: m.error_not_your_contribution,
	edit_unchanged: m.error_edit_unchanged,
	edit_request_not_found: m.error_edit_request_not_found,
	push_unavailable: m.error_push_unavailable,
	invalid_subscription: m.error_invalid_subscription,
	// Client-only: the browser's push service refused to subscribe.
	push_subscribe_failed: m.error_push_subscribe_failed,
	// Client-only: Brave's push service is off (see $lib/push.ts).
	push_brave_disabled: m.error_push_brave_disabled,
	network_error: m.error_network_error,
	// Client-side only (not from the API):
	passwords_dont_match: m.error_passwords_dont_match,
	turn_moved: m.error_turn_moved,
	field_required: m.error_field_required,
	limit_chars_range: m.error_limit_chars_range,
	blind_window_range: m.error_blind_window_range
};

/** The message for an error code, with a generic fallback. */
export function errorMessage(code: string): string {
	return (messages[code] ?? messages.internal_error)();
}
