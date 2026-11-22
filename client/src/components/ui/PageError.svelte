<script lang="ts">
	// A page whose content couldn't be loaded (the story doesn't exist,
	// the invite link is wrong, the server can't be reached): a heading,
	// the error, and a way on. It looks like the app's error page
	// (src/routes/+error.svelte), but stays inside the page's layout.
	import { invalidateAll } from '$app/navigation';
	import { isTransientError } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import Button from './Button.svelte';

	interface Props {
		/** The API error code. */
		code: string;
		/** Where the way-on button goes, and its text. */
		backHref: string;
		backLabel: string;
		/** A heading of its own (the default is "Page not found", or "Something went wrong"). */
		title?: string;
		/** What "Try again" does; the default reruns the page's load functions. */
		onretry?: () => Promise<void> | void;
	}

	let { code, backHref, backLabel, title, onretry }: Props = $props();

	// A server that couldn't be reached is worth trying again; a story
	// that doesn't exist isn't.
	const transient = $derived(isTransientError(code));
	let retrying = $state(false);

	async function retry() {
		retrying = true;
		try {
			await (onretry ? onretry() : invalidateAll());
		} finally {
			retrying = false;
		}
	}
</script>

<div class="py-8">
	<h1 class="font-serif text-title font-semibold text-ink">
		{title ?? (transient ? m.error_page_title() : m.error_page_not_found_title())}
	</h1>
	<p role="alert" class="mt-3 max-w-prose text-muted">{errorMessage(code)}</p>
	<div class="mt-8 flex flex-wrap gap-3">
		{#if transient}
			<Button variant="primary" busy={retrying} onclick={retry}>{m.error_page_retry()}</Button>
		{/if}
		<Button href={backHref} variant={transient ? 'secondary' : 'primary'}>{backLabel}</Button>
	</div>
</div>
