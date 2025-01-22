<script lang="ts">
  let { messageData } = $props()
</script>

<div class="flex space-x-2 bg-gray-900 m-2 p-2 rounded">
  <div class="text-blue-600">{messageData.author}: </div>
  <div>{messageData.message}</div>
</div>
