// Types and helpers for stories, matching the API (docs/api.md).

import { m } from '$lib/paraglide/messages';

export type LimitType = 'word' | 'sentence' | 'chars';
export type StoryStatus = 'active' | 'finished';
export type Visibility = 'full' | 'blind';

export interface UserRef {
	id: number;
	username: string;
}

export interface StorySummary {
	id: number;
	title: string;
	status: StoryStatus;
	createdAt: string;
	finishedAt: string | null;
	/** Who writes next; null once the story is finished. */
	turnHolder: UserRef | null;
	/** The current members, in turn order. */
	members: UserRef[];
	/** How many turns were written (skips don't count). */
	partCount: number;
	/** When anything last happened in the story. */
	lastActivityAt: string;
	/** Finished stories only: the byline. */
	authors?: UserRef[];
	/** Finished stories only: the start of the first part, on one line. */
	opening?: string;
}

/** The active stories where it's this user's turn. */
export function waitingFor(stories: StorySummary[] | null, userId: number | undefined) {
	return (stories ?? []).filter(
		(story) => story.status === 'active' && story.turnHolder?.id === userId
	);
}

export interface Member extends UserRef {
	position: number;
}

export interface Contribution {
	turn: number;
	author: UserRef;
	text: string;
	createdAt: string;
	/** When an edit last changed the text; null if it never was. */
	editedAt: string | null;
}

export type EditStatus = 'pending' | 'approved' | 'rejected' | 'dropped';

/** A member's request to change one of their parts (docs/api.md, "Edits"). */
export interface EditRequest {
	id: number;
	turn: number;
	requester: UserRef;
	/** Null when blind mode hides the part (the text is hidden too). */
	proposedText: string | null;
	status: EditStatus;
	createdAt: string;
	decidedAt: string | null;
}

export interface Story {
	id: number;
	title: string;
	status: StoryStatus;
	limitType: LimitType;
	/** Only set when `limitType` is `chars`. */
	limitChars: number | null;
	visibility: Visibility;
	/** Only set when `visibility` is `blind`: how many written parts members see. */
	blindWindow: number | null;
	/**
	 * How many written parts blind mode hides (the server never sends
	 * their text). 0 for full stories and finished ones.
	 */
	hiddenCount: number;
	host: UserRef;
	createdAt: string;
	finishedAt: string | null;
	members: Member[];
	contributions: Contribution[];
	/** The byline: the members in turn order, then removed members who wrote a turn. */
	authors: UserRef[];
	/** Only sent to the host, while the story is active. */
	inviteToken?: string;
	/** The public read link's token, once a member has shared the finished story. */
	shareToken?: string;
	/** Null once the story is finished. */
	currentTurn: { number: number; userId: number } | null;
	/**
	 * The edit requests this user may see: the pending ones for the host,
	 * their own (latest per part) for anyone else. Empty once finished.
	 */
	editRequests: EditRequest[];
}

/** A shared story as anyone with its public link sees it (GET /api/shared/:token). */
export interface PublicStory {
	title: string;
	createdAt: string;
	finishedAt: string | null;
	host: { username: string };
	members: { username: string }[];
	/** The byline: the members in turn order, then removed members who wrote a turn. */
	authors: { username: string }[];
	contributions: { turn: number; author: { username: string }; text: string }[];
}

/** The same range the server accepts (backend/internal/handlers/story_validate.go). */
export const LIMIT_CHARS_MIN = 10;
export const LIMIT_CHARS_MAX = 2000;
export const TITLE_MAX = 100;
export const BLIND_WINDOW_MIN = 1;
export const BLIND_WINDOW_MAX = 10;
const WORD_MAX = 50;
const SENTENCE_MAX = 300;

/** The most characters a turn may have under this story's limit. */
export function maxTurnLength(story: Pick<Story, 'limitType' | 'limitChars'>): number {
	switch (story.limitType) {
		case 'word':
			return WORD_MAX;
		case 'sentence':
			return SENTENCE_MAX;
		case 'chars':
			return story.limitChars ?? 0;
	}
}

/**
 * The characters Go's unicode.IsSpace treats as whitespace, which the
 * server uses to trim text and to spot a second word. JavaScript's `\s`
 * and `trim()` differ slightly (they include U+FEFF and miss U+0085), so
 * the client uses this list instead, to agree with the server exactly.
 */
const SPACE =
	'[\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000]';
const HAS_SPACE = new RegExp(SPACE);
const EDGE_SPACE = new RegExp(`^${SPACE}+|${SPACE}+$`, 'g');

/** Trims the text the way the server does (Go's strings.TrimSpace). */
export function trimLikeServer(text: string): string {
	return text.replace(EDGE_SPACE, '');
}

/**
 * Checks a turn's text with the same rules as the server
 * (validateContribution in backend/internal/handlers/story_validate.go)
 * and returns the error code, or '' if it's fine. The server checks
 * again; this is only for instant feedback while typing.
 */
export function checkTurn(story: Pick<Story, 'limitType' | 'limitChars'>, text: string): string {
	const trimmed = trimLikeServer(text);
	if (trimmed === '') return 'contribution_empty';
	if (story.limitType === 'word' && HAS_SPACE.test(trimmed)) return 'contribution_not_one_word';
	if (story.limitType === 'sentence' && /[\r\n]/.test(trimmed)) {
		return 'contribution_not_one_sentence';
	}
	if (charCount(trimmed) > maxTurnLength(story)) return 'contribution_too_long';
	return '';
}

/**
 * The error to show while typing: like checkTurn, but an empty box isn't
 * an error until the text is sent.
 */
export function liveTurnError(
	story: Pick<Story, 'limitType' | 'limitChars'>,
	text: string
): string {
	return trimLikeServer(text) === '' ? '' : checkTurn(story, text);
}

/**
 * A rough guess that the text has more than one sentence: sentence-ending
 * punctuation followed by more text. "Dr. Who" also matches, which is
 * why this only shows a hint and never blocks (the rule is soft).
 */
export function looksLikeManySentences(text: string): boolean {
	return /[.!?…]+["'”’)]*\s+\S/.test(text.trim());
}

/** What happened to an edit request, translated, as its requester reads it. */
export function editStatusText(status: EditStatus): string {
	switch (status) {
		case 'pending':
			return m.story_edit_status_pending();
		case 'approved':
			return m.story_edit_status_approved();
		case 'rejected':
			return m.story_edit_status_rejected();
		case 'dropped':
			return m.story_edit_status_dropped();
	}
}

/** "One word", "One sentence" or "Up to 280 characters", translated. */
export function limitLabel(story: Pick<Story, 'limitType' | 'limitChars'>): string {
	switch (story.limitType) {
		case 'word':
			return m.story_limit_word();
		case 'sentence':
			return m.story_limit_sentence();
		case 'chars':
			return m.story_limit_chars({ count: story.limitChars ?? 0 });
	}
}

/**
 * Counts characters the way the server does (Unicode code points).
 * `text.length` counts UTF-16 units, so an emoji would count as two.
 */
export function charCount(text: string): number {
	return [...text].length;
}

/**
 * Whether a finished story's text gets a drop cap: only when it starts
 * with a letter or digit, after any opening punctuation ("“Hello" →
 * “H). Text that starts with only punctuation or an emoji gets none.
 * The book PDF uses the same rule (splitDropCap in
 * backend/internal/pdf/layout.go).
 */
export function hasDropCap(text: string): boolean {
	return /^\p{P}*[\p{L}\p{N}]/u.test(text);
}
