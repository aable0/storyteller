import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import SkipTurn from './SkipTurn.svelte';

const api = vi.hoisted(() => vi.fn());
// Only `api` is replaced; the rest (used by the session) stays real.
vi.mock('$lib/api', async (original) => ({ ...(await original<object>()), api }));

beforeEach(() => api.mockReset());

const props = { storyId: 7, turn: 5, username: 'bob', own: false, onchange: vi.fn() };

describe('SkipTurn', () => {
	it('names whose turn it skips, and sends the turn that was confirmed', async () => {
		const user = userEvent.setup();
		api.mockResolvedValue({ ok: true, data: {} });
		const onchange = vi.fn();
		render(SkipTurn, { ...props, onchange });

		await user.click(screen.getByRole('button', { name: "Skip bob's turn" }));
		await user.click(screen.getByRole('button', { name: 'Yes, skip it' }));

		expect(api).toHaveBeenCalledWith('/api/stories/7/skip', { method: 'POST', body: { turn: 5 } });
		await waitFor(() => expect(onchange).toHaveBeenCalled());
	});

	it('closes the question when the turn moves on before Yes', async () => {
		const user = userEvent.setup();
		const { rerender } = render(SkipTurn, props);
		await user.click(screen.getByRole('button', { name: "Skip bob's turn" }));
		expect(screen.getByRole('button', { name: 'Yes, skip it' })).toBeInTheDocument();

		// A refresh: bob wrote turn 5, and it's now someone else's turn 6.
		await rerender({ turn: 6, username: 'cem' });
		expect(screen.queryByRole('button', { name: 'Yes, skip it' })).not.toBeInTheDocument();
		expect(screen.getByRole('button', { name: "Skip cem's turn" })).toBeInTheDocument();
		expect(api).not.toHaveBeenCalled();
	});

	it('says "my turn" for your own', () => {
		render(SkipTurn, { ...props, own: true });
		expect(screen.getByRole('button', { name: 'Skip my turn' })).toBeInTheDocument();
	});
});
