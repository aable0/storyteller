<script lang="ts">
	// The host's "End story". Ending is permanent, so it takes two clicks:
	// "End story", then "Yes, end it" (InlineConfirm, not confirm(), which
	// looks out of place and blocks the whole page).
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import InlineConfirm from '../../../../components/ui/InlineConfirm.svelte';

	interface Props {
		storyId: number;
		/** Called after the story ended, or when the page is out of date. */
		onchange: () => Promise<void>;
		/** True while the end is being sent (bindable), so the page can hold its auto-refresh. */
		busy?: boolean;
	}

	let { storyId, onchange, busy = $bindable(false) }: Props = $props();

	let open = $state(false);
	let errorCode = $state('');

	async function end() {
		if (busy) return;
		busy = true;
		errorCode = '';
		const result = await api(`/api/stories/${storyId}/end`, { method: 'POST' });
		busy = false;
		if (!result.ok) {
			errorCode = result.code;
			// The story changed since the page loaded (e.g. it was ended in
			// another tab): show its current state.
			if (['story_finished', 'not_host', 'story_not_found'].includes(result.code)) {
				open = false;
				await onchange();
			}
			return;
		}
		open = false;
		await onchange();
	}
</script>

<InlineConfirm
	trigger={m.story_end_button()}
	triggerVariant="danger-outline"
	question={m.story_end_confirm()}
	confirm={m.story_end_yes()}
	cancel={m.story_end_cancel()}
	bind:open
	{busy}
	error={errorCode ? errorMessage(errorCode) : ''}
	onopen={() => (errorCode = '')}
	onconfirm={end}
/>
