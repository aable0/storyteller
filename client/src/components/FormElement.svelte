<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';

	interface Props {
		label: string;
		id: string;
		value?: string;
		type?: 'text' | 'email' | 'password';
		required?: boolean;
		minLength?: number;
		maxLength?: number;
		/** A regular expression the whole value must match. */
		pattern?: string;
		/** Shown by the browser when `pattern` doesn't match. */
		title?: string;
		autoComplete?: HTMLInputAttributes['autocomplete'];
	}

	let {
		label,
		id,
		value = $bindable(''),
		type = 'text',
		required = false,
		minLength,
		maxLength,
		pattern,
		title,
		autoComplete
	}: Props = $props();
</script>

<div class="w-full">
	<label for={id} class="block text-sm font-medium leading-6 text-white">
		{label}
	</label>
	<div class="mt-2">
		<input
			bind:value
			{id}
			name={id}
			{type}
			{required}
			minlength={minLength}
			maxlength={maxLength}
			{pattern}
			{title}
			autocomplete={autoComplete}
			class="block w-full rounded-md border-0 px-1.5 py-1.5 text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-accent"
		/>
	</div>
</div>
