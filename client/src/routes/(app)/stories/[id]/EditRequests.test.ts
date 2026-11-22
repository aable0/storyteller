import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { session } from '$lib/session.svelte';
import EditRequests from './EditRequests.svelte';
import { alice, bob, testStory } from './testStory';

const api = vi.hoisted(() => vi.fn());
// Only `api` is replaced; the rest (used by the session) stays real.
vi.mock('$lib/api', async (original) => ({ ...(await original<object>()), api }));

const request = {
	id: 40,
	turn: 2,
	requester: bob,
	proposedText: 'A dragon made tea, please.',
	status: 'pending' as const,
	createdAt: '',
	decidedAt: null
};

beforeEach(() => {
	api.mockReset();
	session.user = { ...alice, email: '' };
});

describe('EditRequests', () => {
	it('shows the host what an edit changes', () => {
		render(EditRequests, { story: testStory({ editRequests: [request] }), onchange: vi.fn() });
		expect(screen.getByRole('heading', { name: 'Edit requests (1)' })).toBeInTheDocument();
		expect(document.querySelector('ins')).toHaveTextContent('added: , please');
		expect(document.querySelector('del')).toBeNull();
	});

	it('shows only the error, not "Edit requests (0)", when the answered request is gone', async () => {
		const user = userEvent.setup();
		// The request was answered in another tab, and the refresh removes it.
		api.mockResolvedValue({ ok: false, code: 'edit_request_not_found', status: 404 });
		const story = testStory({ editRequests: [request] });
		const { rerender } = render(EditRequests, {
			story,
			onchange: async () => {
				await rerender({ story: testStory({ editRequests: [] }) });
			}
		});

		await user.click(screen.getByRole('button', { name: 'Approve' }));
		expect(await screen.findByRole('alert')).toBeInTheDocument();
		expect(screen.queryByRole('heading')).not.toBeInTheDocument();
	});
});
