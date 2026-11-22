import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import WriteTurn from './WriteTurn.svelte';
import WriteTurnHarness from './WriteTurnHarness.test.svelte';
import { testStory } from './testStory';

const api = vi.hoisted(() => vi.fn());
// Only `api` is replaced; the rest (used by the session) stays real.
vi.mock('$lib/api', async (original) => ({ ...(await original<object>()), api }));

beforeEach(() => api.mockReset());

const empty = { storyId: 0, turn: 0, text: '' };

describe('WriteTurn', () => {
	it('puts the limit in the label, and only sends text that fits', async () => {
		const user = userEvent.setup();
		render(WriteTurn, { story: testStory(), turn: 3, draft: empty, onchange: vi.fn() });

		const box = screen.getByLabelText('Write turn 3 · up to 200 characters');
		const send = screen.getByRole('button', { name: 'Add to the story' });
		expect(send).toBeDisabled();
		await user.type(box, 'The knight knocked.');
		expect(send).toBeEnabled();
		expect(screen.getByText('19 / 200')).toBeInTheDocument();
	});

	it('keeps the half-typed text when a refresh brings a new copy of the story', async () => {
		const user = userEvent.setup();
		const { rerender } = render(WriteTurnHarness, { story: testStory(), turn: 3 });
		await user.type(screen.getByRole('textbox'), 'Half a sent');
		await rerender({ story: testStory({ title: 'Tea (refreshed)' }) });
		expect(screen.getByRole('textbox')).toHaveValue('Half a sent');
	});

	it("doesn't send text started before the turn was skipped and came back", async () => {
		const user = userEvent.setup();
		render(WriteTurn, {
			story: testStory(),
			turn: 5,
			// Written for turn 3; the host skipped it, and it's this user's turn again.
			draft: { storyId: 7, turn: 3, text: 'Old idea.' },
			onchange: vi.fn()
		});
		await user.click(screen.getByRole('button', { name: 'Add to the story' }));
		expect(api).not.toHaveBeenCalled();
		expect(screen.getByRole('alert')).toHaveTextContent(/skipped/i);

		// The second send goes to the current turn.
		api.mockResolvedValue({ ok: true, data: {} });
		await user.click(screen.getByRole('button', { name: 'Add to the story' }));
		await waitFor(() =>
			expect(api).toHaveBeenCalledWith('/api/stories/7/contributions', {
				method: 'POST',
				body: { turn: 5, text: 'Old idea.' }
			})
		);
	});
});
