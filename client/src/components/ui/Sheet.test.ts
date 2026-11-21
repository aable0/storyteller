import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { createRawSnippet } from 'svelte';
import { afterEach, describe, expect, it } from 'vitest';
import Sheet from './Sheet.svelte';

// Two buttons inside, and one that "opened" the sheet outside it.
const content = createRawSnippet(() => ({
	render: () => '<div><button>First</button><button>Last</button></div>'
}));
const props = { id: 'info', title: 'Story info', closeLabel: 'Close', children: content };

function opener() {
	const button = document.createElement('button');
	button.textContent = 'Story info';
	document.body.append(button);
	button.focus();
	return button;
}

afterEach(() => {
	document.body.innerHTML = '';
	document.body.style.overflow = '';
});

describe('Sheet (phone)', () => {
	it('is a modal dialog while open, with focus inside, and the page held still', async () => {
		opener();
		render(Sheet, { ...props, open: true });
		const dialog = screen.getByRole('dialog', { name: 'Story info' });
		expect(dialog).toHaveAttribute('aria-modal', 'true');
		await waitFor(() => expect(dialog).toHaveFocus());
		expect(document.body.style.overflow).toBe('hidden');
	});

	it('stays in the page while closed, only hidden', () => {
		render(Sheet, { ...props, open: false });
		expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
		// Not unmounted: the controls inside keep their state.
		expect(screen.getByRole('button', { name: 'First', hidden: true })).toBeInTheDocument();
	});

	it('closes with Escape and gives focus back to what opened it', async () => {
		const user = userEvent.setup();
		const button = opener();
		const { rerender } = render(Sheet, { ...props, open: false });
		await rerender({ open: true });
		await waitFor(() => expect(screen.getByRole('dialog')).toHaveFocus());

		await user.keyboard('{Escape}');
		expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
		await waitFor(() => expect(button).toHaveFocus());
		expect(document.body.style.overflow).toBe('');
	});

	it('closes with its Close button', async () => {
		const user = userEvent.setup();
		render(Sheet, { ...props, open: true });
		await user.click(screen.getByRole('button', { name: 'Close' }));
		expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
	});

	it('leaves an Escape that a control inside already handled (e.g. an open confirmation)', async () => {
		const user = userEvent.setup();
		render(Sheet, { ...props, open: true });
		await waitFor(() => expect(screen.getByRole('dialog')).toHaveFocus());
		const first = screen.getByRole('button', { name: 'First' });
		first.addEventListener('keydown', (event) => {
			if (event.key === 'Escape') event.preventDefault();
		});
		first.focus();
		await user.keyboard('{Escape}');
		expect(screen.getByRole('dialog')).toBeInTheDocument();
	});

	it('keeps Tab inside', async () => {
		const user = userEvent.setup();
		render(Sheet, { ...props, open: true });
		const close = screen.getByRole('button', { name: 'Close' });
		const last = screen.getByRole('button', { name: 'Last' });

		last.focus();
		await user.tab();
		expect(close).toHaveFocus();
		await user.tab({ shift: true });
		expect(last).toHaveFocus();
	});

	it("doesn't take focus back if the page moved it elsewhere on purpose", async () => {
		const button = opener();
		const elsewhere = document.createElement('button');
		document.body.append(elsewhere);
		const { rerender } = render(Sheet, { ...props, open: true });
		await waitFor(() => expect(screen.getByRole('dialog')).toHaveFocus());

		elsewhere.focus();
		await rerender({ open: false });
		await new Promise((resolve) => setTimeout(resolve, 0));
		expect(elsewhere).toHaveFocus();
		expect(button).not.toHaveFocus();
	});
});
