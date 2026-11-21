<script lang="ts">
	// A drop-down list with its label (see Field). Used by the language menu.
	import type { HTMLSelectAttributes } from 'svelte/elements';
	import Field from './Field.svelte';
	import { selectClass } from './styles';

	interface Option {
		value: string;
		label: string;
		/** The option's own language, when it differs from the page's. */
		lang?: string;
	}

	interface Props extends Omit<HTMLSelectAttributes, 'id' | 'value' | 'class'> {
		id: string;
		label: string;
		labelHidden?: boolean;
		/** The chosen value (bindable). */
		value?: string;
		options: Option[];
	}

	let { id, label, labelHidden = false, value = $bindable(''), options, ...rest }: Props = $props();
</script>

<Field {id} {label} {labelHidden}>
	{#snippet children({ describedBy })}
		<select {...rest} {id} bind:value aria-describedby={describedBy} class={selectClass}>
			{#each options as option (option.value)}
				<option value={option.value} lang={option.lang}>{option.label}</option>
			{/each}
		</select>
	{/snippet}
</Field>
