import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import CopyLink from './CopyLink.svelte';

const props = { url: 'http://localhost:5173/join/abc', id: 'invite', label: 'Invite link' };

afterEach(() => vi.restoreAllMocks());

describe('CopyLink', () => {
	it('copies the link and says so', async () => {
		const user = userEvent.setup();
		const writeText = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
		render(CopyLink, props);

		expect(screen.getByLabelText('Invite link')).toHaveValue(props.url);
		await user.click(screen.getByRole('button', { name: 'Copy link' }));
		expect(writeText).toHaveBeenCalledWith(props.url);
		expect(screen.getByRole('status')).toHaveTextContent('Copied.');
	});

	it("says when it couldn't copy, and selects the link to copy by hand", async () => {
		const user = userEvent.setup();
		vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('denied'));
		render(CopyLink, props);

		await user.click(screen.getByRole('button', { name: 'Copy link' }));
		expect(screen.getByRole('status')).toHaveTextContent("Couldn't copy it");
		expect(screen.getByLabelText('Invite link')).toHaveFocus();
	});
});
