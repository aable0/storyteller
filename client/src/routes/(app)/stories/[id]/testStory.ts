// A small story for the story page's component tests.
import type { Story } from '$lib/stories';

export const alice = { id: 1, username: 'alice' };
export const bob = { id: 2, username: 'bob' };

export function testStory(overrides: Partial<Story> = {}): Story {
	return {
		id: 7,
		title: 'Tea',
		status: 'active',
		limitType: 'chars',
		limitChars: 200,
		visibility: 'full',
		blindWindow: null,
		hiddenCount: 0,
		host: alice,
		createdAt: '2026-11-22T10:00:00Z',
		finishedAt: null,
		members: [
			{ ...alice, position: 1 },
			{ ...bob, position: 2 }
		],
		contributions: [
			{ turn: 1, author: alice, text: 'Once upon a time.', createdAt: '', editedAt: null },
			{ turn: 2, author: bob, text: 'A dragon made tea.', createdAt: '', editedAt: null }
		],
		authors: [alice, bob],
		currentTurn: { number: 3, userId: alice.id },
		editRequests: [],
		...overrides
	};
}
