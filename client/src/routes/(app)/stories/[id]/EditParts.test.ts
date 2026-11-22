import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { session } from '$lib/session.svelte';
import EditParts from './EditParts.svelte';
import { alice, bob, testStory } from './testStory';

const api = vi.hoisted(() => vi.fn());
// Only `api` is replaced; the rest (used by the session) stays real.
vi.mock('$lib/api', async (original) => ({ ...(await original<object>()), api }));

beforeEach(() => {
	api.mockReset();
	session.user = { ...bob, email: '' };
});

function bobsStory() {
	return testStory({
		contributions: [
			{ turn: 1, author: alice, text: 'Once upon a time.', createdAt: '', editedAt: null },
			{ turn: 2, author: bob, text: 'A dragon made tea.', createdAt: '', editedAt: null },
			{ turn: 3, author: alice, text: 'It was green.', createdAt: '', editedAt: null },
			{ turn: 4, author: bob, text: 'Nobody came.', createdAt: '', editedAt: null }
		]
	});
}

describe('EditParts', () => {
	it("keeps each part's half-typed text when switching to another part", async () => {
		const user = userEvent.setup();
		render(EditParts, { story: bobsStory(), onchange: vi.fn(), ondone: vi.fn() });

		// Only bob's own parts can be edited.
		expect(screen.getAllByRole('button', { name: /^Edit/ })).toHaveLength(2);
		await user.click(screen.getByRole('button', { name: 'Edit (Turn 2)' }));
		const first = screen.getByLabelText('New text for turn 2');
		await user.clear(first);
		await user.type(first, 'A dragon brewed tea.');

		await user.click(screen.getByRole('button', { name: 'Edit (Turn 4)' }));
		expect(screen.getByLabelText('New text for turn 4')).toHaveValue('Nobody came.');
		expect(screen.queryByLabelText('New text for turn 2')).not.toBeInTheDocument();

		await user.click(screen.getByRole('button', { name: 'Continue editing (Turn 2)' }));
		expect(screen.getByLabelText('New text for turn 2')).toHaveValue('A dragon brewed tea.');
	});

	it('lets you withdraw a request that is still waiting', async () => {
		const user = userEvent.setup();
		api.mockResolvedValue({ ok: true, data: {} });
		const onchange = vi.fn();
		const story = bobsStory();
		story.editRequests = [
			{
				id: 40,
				turn: 2,
				requester: bob,
				proposedText: 'A dragon brewed tea.',
				status: 'pending',
				createdAt: '',
				decidedAt: null
			}
		];
		render(EditParts, { story, onchange, ondone: vi.fn() });

		await user.click(screen.getByRole('button', { name: 'Withdraw your edit request for turn 2' }));
		expect(api).toHaveBeenCalledWith('/api/stories/7/edit-requests/40/withdraw', {
			method: 'POST'
		});
		expect(onchange).toHaveBeenCalled();
	});

	it('moves focus to "Done editing" when it opens', () => {
		render(EditParts, { story: bobsStory(), onchange: vi.fn(), ondone: vi.fn() });
		expect(screen.getByRole('button', { name: 'Done editing' })).toHaveFocus();
	});
});
