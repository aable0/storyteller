<script lang="ts">
	// For WriteTurn.test.ts: holds the draft the way the story page does
	// (bound), so a test can replace the story and check the text stays.
	import type { Story } from '$lib/stories';
	import WriteTurn, { type TurnDraft } from './WriteTurn.svelte';

	let { story, turn }: { story: Story; turn: number } = $props();
	let draft = $state<TurnDraft>({ storyId: 0, turn: 0, text: '' });
</script>

<WriteTurn {story} {turn} bind:draft onchange={async () => {}} />
