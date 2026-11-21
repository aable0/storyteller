import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import TextField from './TextField.svelte';

describe('TextField', () => {
	it('is labelled, and passes input attributes on', () => {
		render(TextField, {
			id: 'username',
			label: 'Username',
			required: true,
			autocomplete: 'username',
			minlength: 3
		});

		const input = screen.getByLabelText('Username');
		expect(input).toBeRequired();
		expect(input).toHaveAttribute('autocomplete', 'username');
		expect(input).toHaveAttribute('minlength', '3');
		expect(input).toHaveAttribute('name', 'username');
		expect(input).not.toHaveAttribute('aria-invalid');
	});

	it('links a hint to the input', () => {
		render(TextField, { id: 'username', label: 'Username', hint: '3–20 letters or digits' });
		expect(screen.getByLabelText('Username')).toHaveAccessibleDescription('3–20 letters or digits');
	});

	it('shows an error instead of the hint, as an alert, and marks the input invalid', () => {
		render(TextField, {
			id: 'username',
			label: 'Username',
			hint: '3–20 letters or digits',
			error: 'That username is taken.'
		});

		const input = screen.getByLabelText('Username');
		expect(input).toHaveAttribute('aria-invalid', 'true');
		expect(input).toHaveAccessibleDescription('That username is taken.');
		expect(screen.getByRole('alert')).toHaveTextContent('That username is taken.');
		expect(screen.queryByText('3–20 letters or digits')).not.toBeInTheDocument();
	});

	it('keeps what is typed', async () => {
		const user = userEvent.setup();
		render(TextField, { id: 'title', label: 'Title' });
		const input = screen.getByLabelText('Title');
		await user.type(input, 'Çay Ocağındaki Ejderha');
		expect(input).toHaveValue('Çay Ocağındaki Ejderha');
	});
});
