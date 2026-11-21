<script lang="ts">
	import Message from './Message.svelte';
</script>

<div class="flex h-1/2 w-1/3 flex-col overflow-auto rounded-lg bg-gray-950 px-8 py-4 text-white">
	<Message messageData={{ author: 'Ahmet', message: 'deneme' }} />
	<Message
		messageData={{
			author: 'Ahmet',
			message:
				'deneme uzun baya uzun bi mesaj denemesi bu haberiniz olsun daha nasıl uzar bilmiyorum'
		}}
	/>
	<Message messageData={{ author: 'Mehmet', message: 'ne anlatıyon' }} />
	<Message messageData={{ author: 'Ahmet', message: 'sanane' }} />
</div>
