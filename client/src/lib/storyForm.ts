// The new-story form's own checks, run before sending, with the
// server's rules (backend/internal/handlers/story_validate.go) and its
// error codes, so a message reads the same whichever side caught it.
// Same approach as authForms.ts: the form uses `novalidate`. Two codes
// are the client's own, to say which numbers are allowed:
// `limit_chars_range` and `blind_window_range` (the server's
// `invalid_limit` and `invalid_visibility` cover more cases).

import type { FieldErrors } from '$lib/authForms';
import {
	BLIND_WINDOW_MAX,
	BLIND_WINDOW_MIN,
	LIMIT_CHARS_MAX,
	LIMIT_CHARS_MIN,
	TITLE_MAX,
	charCount,
	type LimitType,
	type Visibility
} from '$lib/stories';

export type NewStoryField = 'title' | 'limitChars' | 'blindWindow';

/** The form as typed: the numbers are text until they're checked. */
export interface NewStoryForm {
	title: string;
	limitType: LimitType;
	limitChars: string;
	visibility: Visibility;
	blindWindow: string;
}

/** A whole number from what was typed, or null if it isn't one. */
function wholeNumber(text: string): number | null {
	const trimmed = text.trim();
	return /^\d{1,6}$/.test(trimmed) ? Number(trimmed) : null;
}

function inRange(text: string, min: number, max: number): boolean {
	const n = wholeNumber(text);
	return n !== null && n >= min && n <= max;
}

export function checkNewStory(form: NewStoryForm): FieldErrors<NewStoryField> {
	const errors: FieldErrors<NewStoryField> = {};
	// The server trims the title and counts characters, not bytes.
	const title = form.title.trim();
	if (title === '') errors.title = 'field_required';
	else if (charCount(title) > TITLE_MAX) errors.title = 'invalid_title';

	if (form.limitType === 'chars') {
		if (form.limitChars.trim() === '') errors.limitChars = 'field_required';
		else if (!inRange(form.limitChars, LIMIT_CHARS_MIN, LIMIT_CHARS_MAX)) {
			errors.limitChars = 'limit_chars_range';
		}
	}
	if (form.visibility === 'blind') {
		if (form.blindWindow.trim() === '') errors.blindWindow = 'field_required';
		else if (!inRange(form.blindWindow, BLIND_WINDOW_MIN, BLIND_WINDOW_MAX)) {
			errors.blindWindow = 'blind_window_range';
		}
	}
	return errors;
}

/**
 * The request body for POST /api/stories. limitChars is only allowed
 * with "chars", and blindWindow only with "blind". Call it after
 * checkNewStory found nothing.
 */
export function newStoryBody(form: NewStoryForm) {
	return {
		title: form.title,
		limitType: form.limitType,
		...(form.limitType === 'chars' && { limitChars: wholeNumber(form.limitChars) }),
		visibility: form.visibility,
		...(form.visibility === 'blind' && { blindWindow: wholeNumber(form.blindWindow) })
	};
}

/** Which field a server error code is about, so it shows under that field. */
export function newStoryErrorField(code: string, form: NewStoryForm): NewStoryField | null {
	if (code === 'invalid_title') return 'title';
	if (code === 'invalid_limit' && form.limitType === 'chars') return 'limitChars';
	if (code === 'invalid_visibility' && form.visibility === 'blind') return 'blindWindow';
	return null;
}
