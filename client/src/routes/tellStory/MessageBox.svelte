<script lang="ts">
  import Message from "./Message.svelte"
</script>

<div class="overflow-auto w-1/3 h-1/2 flex flex-col text-white bg-gray-950 px-8 py-4 rounded-lg">
  <Message messageData={{ author: "Ahmet", message: "deneme"}}/>
  <Message messageData={{ author: "Ahmet", message: "deneme uzun baya uzun bi mesaj denemesi bu haberiniz olsun daha nasıl uzar bilmiyorum"}}/>
  <Message messageData={{ author: "Mehmet", message: "ne anlatıyon"}}/>
  <Message messageData={{ author: "Ahmet", message: "sanane"}}/>
</div>
