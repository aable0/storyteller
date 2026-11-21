<script lang="ts">
	import { m } from '$lib/paraglide/messages';
</script>

<div class="flex space-x-2">
	<input class="rounded" placeholder={m.story_mock_placeholder()} />
	<button class="btn btn-blue">{m.story_mock_send()}</button>
</div>
