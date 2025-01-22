<script lang="ts">
  import MessageBox from "./MessageBox.svelte"
  import SendMessage from "./SendMessage.svelte";
</script>
<div class="h-screen w-screen flex flex-col items-center justify-center space-y-4">
  <div class="text-3xl text-white">Let's tell a story</div>
  <MessageBox />
  <SendMessage />
</div>
