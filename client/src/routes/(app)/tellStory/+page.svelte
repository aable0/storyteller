<script lang="ts">
	import MessageBox from './MessageBox.svelte';
	import SendMessage from './SendMessage.svelte';
</script>

<div class="flex w-full flex-col items-center space-y-4 py-8">
	<div class="text-3xl text-white">Let's tell a story</div>
	<MessageBox />
	<SendMessage />
</div>
