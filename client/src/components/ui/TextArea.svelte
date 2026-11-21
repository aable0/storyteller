<script lang="ts">
	// A multi-line text box with its label, hint or error, and an
	// optional counter (see Field). `serif` sets it in the story font, for
	// boxes where you write story text, so drafting looks like the text
	// you're continuing. Other attributes (placeholder, onkeydown,
	// oninput…) are passed on to the <textarea>.
	import type { HTMLTextareaAttributes } from 'svelte/elements';
	import Field from './Field.svelte';
	import { fieldClass, storyFieldClass } from './styles';

	interface Props extends Omit<HTMLTextareaAttributes, 'id' | 'value' | 'class'> {
		id: string;
		label: string;
		labelHidden?: boolean;
		/** The text (bindable). */
		value?: string;
		rows?: number;
		/** Story text: the serif story font at the story size. */
		serif?: boolean;
		hint?: string;
		hintTone?: 'muted' | 'warning';
		/** An error, already translated. */
		error?: string;
		/** E.g. "38 / 200". */
		counter?: string;
		counterOver?: boolean;
	}

	let {
		id,
		label,
		labelHidden = false,
		value = $bindable(''),
		rows = 4,
		serif = false,
		hint = '',
		hintTone = 'muted',
		error = '',
		counter = '',
		counterOver = false,
		...rest
	}: Props = $props();
</script>

<Field {id} {label} {labelHidden} {hint} {hintTone} {error} {counter} {counterOver}>
	{#snippet children({ describedBy, invalid })}
		<textarea
			{...rest}
			{id}
			name={rest.name ?? id}
			{rows}
			bind:value
			aria-describedby={describedBy}
			aria-invalid={invalid || undefined}
			class={serif ? storyFieldClass : fieldClass}
		></textarea>
	{/snippet}
</Field>
