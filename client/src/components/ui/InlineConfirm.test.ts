import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import InlineConfirm from './InlineConfirm.svelte';

const props = {
	trigger: 'End story',
	question: 'End the story for everyone?',
	confirm: 'Yes, end it',
	cancel: 'Cancel'
};

describe('InlineConfirm', () => {
	it('opens the question in place and moves focus to it', async () => {
		const user = userEvent.setup();
		const onopen = vi.fn();
		render(InlineConfirm, { ...props, onconfirm: vi.fn(), onopen });

		expect(screen.queryByText(props.question)).not.toBeInTheDocument();
		await user.click(screen.getByRole('button', { name: 'End story' }));

		const group = screen.getByRole('group', { name: props.question });
		await waitFor(() => expect(group).toHaveFocus());
		expect(onopen).toHaveBeenCalledOnce();
		expect(screen.queryByRole('button', { name: 'End story' })).not.toBeInTheDocument();
	});

	it('puts Cancel before Yes, so a double click on the button never confirms', async () => {
		const user = userEvent.setup();
		render(InlineConfirm, { ...props, onconfirm: vi.fn() });
		await user.click(screen.getByRole('button', { name: 'End story' }));

		const names = screen.getAllByRole('button').map((button) => button.textContent?.trim());
		expect(names).toEqual(['Cancel', 'Yes, end it']);
	});

	it('cancels without confirming, and gives focus back to the button', async () => {
		const user = userEvent.setup();
		const onconfirm = vi.fn();
		render(InlineConfirm, { ...props, onconfirm });

		await user.click(screen.getByRole('button', { name: 'End story' }));
		await user.click(screen.getByRole('button', { name: 'Cancel' }));

		expect(onconfirm).not.toHaveBeenCalled();
		expect(screen.queryByText(props.question)).not.toBeInTheDocument();
		await waitFor(() => expect(screen.getByRole('button', { name: 'End story' })).toHaveFocus());
	});

	it('cancels with Escape', async () => {
		const user = userEvent.setup();
		render(InlineConfirm, { ...props, onconfirm: vi.fn() });

		await user.click(screen.getByRole('button', { name: 'End story' }));
		await waitFor(() => expect(screen.getByRole('group')).toHaveFocus());
		await user.keyboard('{Escape}');

		expect(screen.queryByText(props.question)).not.toBeInTheDocument();
	});

	it('calls onconfirm and stays open until the page closes it', async () => {
		const user = userEvent.setup();
		const onconfirm = vi.fn();
		const { rerender } = render(InlineConfirm, { ...props, onconfirm });

		await user.click(screen.getByRole('button', { name: 'End story' }));
		await user.click(screen.getByRole('button', { name: 'Yes, end it' }));
		expect(onconfirm).toHaveBeenCalledOnce();
		expect(screen.getByText(props.question)).toBeInTheDocument();

		// The page closes it (e.g. after a failed action): focus, which was
		// on "Yes", goes back to the button instead of the page's top.
		await rerender({ open: false });
		await waitFor(() => expect(screen.getByRole('button', { name: 'End story' })).toHaveFocus());
	});

	it('disables Yes while busy', async () => {
		render(InlineConfirm, { ...props, onconfirm: vi.fn(), open: true, busy: true });
		const yes = screen.getByRole('button', { name: 'Yes, end it' });
		expect(yes).toBeDisabled();
		expect(yes).toHaveAttribute('aria-busy', 'true');
	});

	it('shows an error as an alert, open or closed', () => {
		render(InlineConfirm, { ...props, onconfirm: vi.fn(), error: 'The story was already ended.' });
		expect(screen.getByRole('alert')).toHaveTextContent('The story was already ended.');
	});

	it('names the button for screen readers when asked', () => {
		render(InlineConfirm, {
			...props,
			trigger: 'Remove',
			triggerLabel: 'Remove Bob from the story',
			onconfirm: vi.fn()
		});
		expect(screen.getByRole('button', { name: 'Remove Bob from the story' })).toBeInTheDocument();
	});
});
