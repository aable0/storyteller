import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import ToggleButton from './ToggleButton.svelte';
import { text } from './test-helpers';

describe('ToggleButton', () => {
	it('is named by its label and says whether it is on', async () => {
		const user = userEvent.setup();
		render(ToggleButton, { label: 'Show who wrote what', children: text('¹²') });

		const button = screen.getByRole('button', { name: 'Show who wrote what' });
		expect(button).toHaveAttribute('aria-pressed', 'false');
		await user.click(button);
		expect(button).toHaveAttribute('aria-pressed', 'true');
		await user.keyboard(' ');
		expect(button).toHaveAttribute('aria-pressed', 'false');
	});
});
