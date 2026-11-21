import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import Notice from './Notice.svelte';
import { text } from './test-helpers';

describe('Notice', () => {
	it('announces errors at once', () => {
		render(Notice, { tone: 'error', children: text('Something went wrong.') });
		expect(screen.getByRole('alert')).toHaveTextContent('Something went wrong.');
	});

	it('announces warnings and successes politely', () => {
		render(Notice, { tone: 'warning', children: text('This may be out of date.') });
		render(Notice, { tone: 'success', children: text('Copied.') });
		expect(screen.getAllByRole('status').map((el) => el.textContent?.trim())).toEqual([
			'This may be out of date.',
			'Copied.'
		]);
		expect(screen.queryByRole('alert')).not.toBeInTheDocument();
	});

	it("doesn't announce info", () => {
		render(Notice, { children: text('Earlier parts are hidden.') });
		expect(screen.getByText('Earlier parts are hidden.')).toBeInTheDocument();
		expect(screen.queryByRole('status')).not.toBeInTheDocument();
		expect(screen.queryByRole('alert')).not.toBeInTheDocument();
	});
});
