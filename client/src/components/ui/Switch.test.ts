import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import Switch from './Switch.svelte';

const props = {
	id: 'push',
	label: 'Notifications on this device',
	description: 'Hear when it is your turn.',
	checked: false
};

describe('Switch', () => {
	it('is a switch named by its label and described by its description', () => {
		render(Switch, { ...props, onchange: vi.fn() });
		const sw = screen.getByRole('switch', { name: 'Notifications on this device' });
		expect(sw).toHaveAttribute('aria-checked', 'false');
		expect(sw).toHaveAccessibleDescription('Hear when it is your turn.');
	});

	it('asks for the other state, and shows the one the parent gives it', async () => {
		const user = userEvent.setup();
		const onchange = vi.fn();
		const { rerender } = render(Switch, { ...props, onchange });
		const sw = screen.getByRole('switch');

		await user.click(sw);
		expect(onchange).toHaveBeenCalledWith(true);
		// The parent hasn't switched it yet (it may fail).
		expect(sw).toHaveAttribute('aria-checked', 'false');

		await rerender({ ...props, onchange, checked: true });
		expect(sw).toHaveAttribute('aria-checked', 'true');
		await user.keyboard(' ');
		expect(onchange).toHaveBeenLastCalledWith(false);
	});

	it('does nothing while busy or disabled', async () => {
		const user = userEvent.setup();
		const onchange = vi.fn();
		const { rerender } = render(Switch, { ...props, onchange, busy: true });
		const sw = screen.getByRole('switch');
		expect(sw).toBeDisabled();
		expect(sw).toHaveAttribute('aria-busy', 'true');
		await user.click(sw);

		await rerender({ ...props, onchange, busy: false, disabled: true });
		await user.click(sw);
		expect(onchange).not.toHaveBeenCalled();
	});
});
