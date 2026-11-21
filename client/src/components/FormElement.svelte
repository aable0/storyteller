<script lang="ts">
	var { label, id, minLength, type, required, autoComplete, value = $bindable('') } = $props();
</script>

<div>
	<label for={id} class="block text-sm font-medium leading-6 text-white">
		{label}
	</label>
	<div class="mt-2">
		<input
			bind:value
			{id}
			minlength={minLength}
			{type}
			{required}
			autocomplete={autoComplete}
			class="focus:ring-accent block w-full rounded-md border-0 px-1.5 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset"
		/>
	</div>
</div>
