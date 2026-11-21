<script lang="ts" generics="T extends string | boolean">
	// A set of choices where exactly one is picked: a fieldset with its
	// legend, and one 44 px row per option, each with its own description
	// under it (so a hint can't read as if it belonged to the next
	// option). Each radio is named by its option's label alone
	// (aria-labelledby) and described by its description.
	//
	// `extra` adds content under an option's row, e.g. the number field
	// that goes with "A number of characters". It's shown for every
	// option it renders something for, picked or not, so picking one
	// never moves the rows below.
	import type { Snippet } from 'svelte';

	interface Option {
		value: T;
		label: string;
		description?: string;
	}

	interface Props {
		/** Used for the radios' `name` and the ids. */
		name: string;
		legend: string;
		/** A line under the legend about the whole choice. */
		hint?: string;
		options: Option[];
		/** The picked value (bindable). */
		value: T;
		extra?: Snippet<[T]>;
	}

	let { name, legend, hint = '', options, value = $bindable(), extra }: Props = $props();
</script>

<fieldset aria-describedby={hint ? `${name}-hint` : undefined}>
	<legend class="text-control font-medium text-ink">{legend}</legend>
	{#if hint}
		<p id="{name}-hint" class="mt-1 text-sm text-muted">{hint}</p>
	{/if}
	<div class="mt-2 space-y-1">
		{#each options as option, i (option.value)}
			{@const labelId = `${name}-${i}-label`}
			{@const descriptionId = option.description ? `${name}-${i}-description` : undefined}
			<div>
				<label class="flex min-h-11 cursor-pointer items-start gap-3 py-2.5">
					<input
						type="radio"
						{name}
						value={option.value}
						bind:group={value}
						aria-labelledby={labelId}
						aria-describedby={descriptionId}
						class="mt-0.5 h-5 w-5 shrink-0 border-field bg-canvas text-accent focus:ring-2 focus:ring-accent focus:ring-offset-2 focus:ring-offset-canvas"
					/>
					<span class="min-w-0">
						<span id={labelId} class="block text-base text-ink">{option.label}</span>
						{#if option.description}
							<span id={descriptionId} class="mt-0.5 block text-sm text-muted">
								{option.description}
							</span>
						{/if}
					</span>
				</label>
				{#if extra}
					{@render extra(option.value)}
				{/if}
			</div>
		{/each}
	</div>
</fieldset>
