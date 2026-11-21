import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import Button from './Button.svelte';
import { text } from './test-helpers';

describe('Button', () => {
	it('is a plain button by default, not a form submit', async () => {
		const user = userEvent.setup();
		const onclick = vi.fn();
		render(Button, { children: text('Save'), onclick });

		const button = screen.getByRole('button', { name: 'Save' });
		expect(button).toHaveAttribute('type', 'button');
		await user.click(button);
		expect(onclick).toHaveBeenCalledOnce();
	});

	it('can submit a form', () => {
		render(Button, { children: text('Log in'), type: 'submit' });
		expect(screen.getByRole('button', { name: 'Log in' })).toHaveAttribute('type', 'submit');
	});

	it('is a link when given href', () => {
		render(Button, { children: text('Start a story'), href: '/stories/new' });

		expect(screen.queryByRole('button')).not.toBeInTheDocument();
		expect(screen.getByRole('link', { name: 'Start a story' })).toHaveAttribute(
			'href',
			'/stories/new'
		);
	});

	it('is disabled and announced as busy while its action runs', async () => {
		const user = userEvent.setup();
		const onclick = vi.fn();
		render(Button, { children: text('Send'), busy: true, onclick });

		const button = screen.getByRole('button', { name: 'Send' });
		expect(button).toBeDisabled();
		expect(button).toHaveAttribute('aria-busy', 'true');
		await user.click(button);
		expect(onclick).not.toHaveBeenCalled();
	});
});
