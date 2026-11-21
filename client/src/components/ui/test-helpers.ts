// Helpers for the component tests.
import { createRawSnippet } from 'svelte';

/** A snippet that renders plain text (for `children` and similar props). */
export function text(value: string) {
	return createRawSnippet(() => ({ render: () => `<span>${value}</span>` }));
}
