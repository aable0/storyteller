<script lang="ts">
	// A one-line text input with its label, hint and error (see Field).
	// Any other input attribute (required, minlength, pattern,
	// autocomplete, inputmode, readonly, oninput…) is passed on to the
	// <input>. `serif` sets it in the story font, for a one-word turn.
	// There's no number type: number fields are `inputmode="numeric"`
	// text, checked by the form itself like every other field.
	import type { HTMLInputAttributes } from 'svelte/elements';
	import Field from './Field.svelte';
	import { fieldClass, storyFieldClass } from './styles';

	interface Props extends Omit<HTMLInputAttributes, 'id' | 'value' | 'type' | 'class'> {
		id: string;
		label: string;
		labelHidden?: boolean;
		/** The text (bindable). */
		value?: string;
		type?: 'text' | 'email' | 'password' | 'search' | 'url';
		/** Story text: the serif story font at the story size. */
		serif?: boolean;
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
		serif = false,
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
			class={serif ? storyFieldClass : fieldClass}
		/>
	{/snippet}
</Field>
