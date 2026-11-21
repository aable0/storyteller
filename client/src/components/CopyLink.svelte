<script lang="ts">
	// A link shown in a read-only box (it selects itself when focused, to
	// copy by hand) with a Copy button. Used for invite and share links.
	import { m } from '$lib/paraglide/messages';

	interface Props {
		url: string;
		/** The input's id, so the label can point at it. */
		id: string;
		/** A label for screen readers (the section heading is visible). */
		label: string;
	}

	let { url, id, label }: Props = $props();
	let copied = $state(false);

	async function copy() {
		try {
			await navigator.clipboard.writeText(url);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			// No clipboard access: the link is still there to select by hand.
		}
	}
</script>

<label for={id} class="sr-only">{label}</label>
<input
	{id}
	readonly
	value={url}
	onfocus={(event) => event.currentTarget.select()}
	class="mt-2 block w-full rounded-md border-0 bg-gray-900 px-2 py-1.5 text-sm text-gray-200 ring-1 ring-inset ring-gray-700"
/>
<button class="btn btn-secondary mt-2 text-sm" onclick={copy}>
	{copied ? m.copy_link_copied() : m.copy_link_copy()}
</button>
