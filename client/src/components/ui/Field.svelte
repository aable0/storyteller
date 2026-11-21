<script lang="ts">
	// The frame around one form control: its label above it, and below it
	// a line with the error (or else the hint) and an optional counter.
	// TextField, TextArea and Select use it, so every field looks and
	// behaves the same. The control itself is the `children` snippet,
	// which gets the attributes that link it to the message.
	import type { Snippet } from 'svelte';

	interface Props {
		/** The control's id (the label points at it). */
		id: string;
		label: string;
		/** Keep the label for screen readers only (e.g. the language menu). */
		labelHidden?: boolean;
		/** Help shown under the control while there's no error. */
		hint?: string;
		/** `warning` for a soft rule that's being broken (not an error). */
		hintTone?: 'muted' | 'warning';
		/** An error, already translated. Replaces the hint and marks the control invalid. */
		error?: string;
		/** E.g. "38 / 200", at the end of the message line. */
		counter?: string;
		/** Show the counter as a problem (over the limit). */
		counterOver?: boolean;
		children: Snippet<[{ describedBy: string | undefined; invalid: boolean }]>;
	}

	let {
		id,
		label,
		labelHidden = false,
		hint = '',
		hintTone = 'muted',
		error = '',
		counter = '',
		counterOver = false,
		children
	}: Props = $props();

	const messageId = $derived(`${id}-message`);
	const hasMessage = $derived(error !== '' || hint !== '');
</script>

<!-- A flex column with gap, not space-y: a label kept for screen readers
     only (sr-only, absolutely positioned) then takes no space above the control. -->
<div class="flex flex-col gap-1.5">
	<label for={id} class={labelHidden ? 'sr-only' : 'block text-control font-medium text-ink'}>
		{label}
	</label>
	{@render children({ describedBy: hasMessage ? messageId : undefined, invalid: error !== '' })}
	{#if hasMessage || counter}
		<div class="flex items-start justify-between gap-x-4 text-sm">
			<div class="min-w-0 flex-1">
				{#if error}
					<p id={messageId} role="alert" class="text-danger">{error}</p>
				{:else if hint}
					<p id={messageId} class={hintTone === 'warning' ? 'text-warning' : 'text-muted'}>
						{hint}
					</p>
				{/if}
			</div>
			{#if counter}
				<span class="shrink-0 tabular-nums {counterOver ? 'text-danger' : 'text-muted'}">
					{counter}
				</span>
			{/if}
		</div>
	{/if}
</div>
