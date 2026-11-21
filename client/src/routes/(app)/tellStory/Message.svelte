<script lang="ts">
	let { messageData } = $props();
</script>

<div class="m-2 flex space-x-2 rounded bg-gray-900 p-2">
	<div class="text-blue-600">{messageData.author}:</div>
	<div>{messageData.message}</div>
</div>
