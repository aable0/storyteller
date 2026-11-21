import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import RadioGroup from './RadioGroup.svelte';

const options = [
	{ value: 'word', label: 'One word' },
	{ value: 'sentence', label: 'One sentence', description: 'A soft rule.' }
];

describe('RadioGroup', () => {
	it('is a labelled group with one radio per option, each with its own description', () => {
		render(RadioGroup, {
			name: 'limit',
			legend: 'Each turn',
			hint: 'Fixed once the story starts.',
			options,
			value: 'sentence'
		});

		const group = screen.getByRole('group', { name: 'Each turn' });
		expect(group).toHaveAccessibleDescription('Fixed once the story starts.');
		expect(screen.getByRole('radio', { name: 'One sentence' })).toBeChecked();
		expect(screen.getByRole('radio', { name: 'One sentence' })).toHaveAccessibleDescription(
			'A soft rule.'
		);
		expect(screen.getByRole('radio', { name: 'One word' })).not.toHaveAccessibleDescription();
	});

	it('picks an option by clicking its label', async () => {
		const user = userEvent.setup();
		render(RadioGroup, { name: 'limit', legend: 'Each turn', options, value: 'sentence' });
		await user.click(screen.getByText('One word'));
		expect(screen.getByRole('radio', { name: 'One word' })).toBeChecked();
	});
});
