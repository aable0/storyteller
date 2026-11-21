<script lang="ts">
	// A one-line text input with its label, hint and error (see Field).
	// Any other input attribute (required, minlength, pattern,
	// autocomplete, inputmode, oninput…) is passed on to the <input>.
	import type { HTMLInputAttributes } from 'svelte/elements';
	import Field from './Field.svelte';
	import { fieldClass } from './styles';

	interface Props extends Omit<HTMLInputAttributes, 'id' | 'value' | 'type' | 'class'> {
		id: string;
		label: string;
		labelHidden?: boolean;
		/** The text (bindable). */
		value?: string;
		type?: 'text' | 'email' | 'password' | 'search' | 'url';
		hint?: string;
		/** An error, already translated (e.g. errorMessage(code)). */
		error?: string;
	}

	let {
		id,
		label,
		labelHidden = false,
		value = $bindable(''),
		type = 'text',
		hint = '',
		error = '',
		...rest
	}: Props = $props();
</script>

<Field {id} {label} {labelHidden} {hint} {error}>
	{#snippet children({ describedBy, invalid })}
		<input
			{...rest}
			{id}
			name={rest.name ?? id}
			{type}
			bind:value
			aria-describedby={describedBy}
			aria-invalid={invalid || undefined}
			class={fieldClass}
		/>
	{/snippet}
</Field>
