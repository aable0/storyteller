<script lang="ts">
	// An on/off setting that takes effect at once, like "Notifications on
	// this device": a full-width row with the label, an optional
	// description under it, and a track with a knob at the right. It's a
	// `role="switch"` button, so screen readers say "on" or "off".
	//
	// The parent owns the value: turning a setting on can take a while
	// (or fail), so `onchange` asks for the change and the parent sets
	// `checked` once it has happened. `busy` shows that it's happening.
	interface Props {
		id: string;
		label: string;
		description?: string;
		checked: boolean;
		/** Asks for the other state. */
		onchange: (next: boolean) => void;
		busy?: boolean;
		disabled?: boolean;
	}

	let {
		id,
		label,
		description,
		checked,
		onchange,
		busy = false,
		disabled = false
	}: Props = $props();
</script>

<div>
	<button
		{id}
		type="button"
		role="switch"
		aria-checked={checked}
		aria-describedby={description ? `${id}-description` : undefined}
		aria-busy={busy || undefined}
		disabled={disabled || busy}
		onclick={() => onchange(!checked)}
		class="flex min-h-11 w-full items-center justify-between gap-4 rounded-control text-left text-base font-medium text-ink disabled:cursor-not-allowed disabled:opacity-50"
	>
		<span>{label}</span>
		<!-- Off: an outlined track, knob on the left. On: a sage track,
		     knob on the right. The knob's place says it without colour. -->
		<span
			aria-hidden="true"
			class="relative inline-flex h-7 w-12 shrink-0 items-center rounded-full border-2 transition-colors motion-reduce:transition-none {checked
				? 'border-accent bg-accent'
				: 'border-field bg-transparent'}"
		>
			<span
				class="absolute h-5 w-5 rounded-full transition-transform motion-reduce:transition-none {checked
					? 'translate-x-[1.375rem] bg-canvas'
					: 'translate-x-0.5 bg-muted'}"
			></span>
		</span>
	</button>
	{#if description}
		<p id="{id}-description" class="mt-1 text-sm text-muted">{description}</p>
	{/if}
</div>
