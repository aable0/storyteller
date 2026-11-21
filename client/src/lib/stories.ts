// Types and helpers for stories, matching the API (docs/api.md).

import { m } from '$lib/paraglide/messages';

export type LimitType = 'word' | 'sentence' | 'chars';
export type StoryStatus = 'active' | 'finished';

export interface UserRef {
	id: number;
	username: string;
}

export interface StorySummary {
	id: number;
	title: string;
	status: StoryStatus;
	createdAt: string;
}

export interface Member extends UserRef {
	position: number;
}

export interface Contribution {
	turn: number;
	author: UserRef;
	text: string;
	createdAt: string;
}

export interface Story {
	id: number;
	title: string;
	status: StoryStatus;
	limitType: LimitType;
	/** Only set when `limitType` is `chars`. */
	limitChars: number | null;
	host: UserRef;
	createdAt: string;
	finishedAt: string | null;
	members: Member[];
	contributions: Contribution[];
	/** Only sent to the host. */
	inviteToken?: string;
	/** Null once the story is finished. */
	currentTurn: { number: number; userId: number } | null;
}

/** The same range the server accepts (backend/internal/handlers/story_validate.go). */
export const LIMIT_CHARS_MIN = 10;
export const LIMIT_CHARS_MAX = 2000;
export const TITLE_MAX = 100;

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

export function statusLabel(status: StoryStatus): string {
	return status === 'active' ? m.story_status_active() : m.story_status_finished();
}

/**
 * Counts characters the way the server does (Unicode code points).
 * `text.length` counts UTF-16 units, so an emoji would count as two.
 */
export function charCount(text: string): number {
	return [...text].length;
}
