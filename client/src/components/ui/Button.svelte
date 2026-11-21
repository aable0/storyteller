<script lang="ts" module>
	/**
	 * - `primary`: the one main action of a screen or form (off-white fill).
	 * - `secondary`: other actions (outlined).
	 * - `danger`: the final "Yes" of something that can't be undone.
	 * - `danger-outline`: the button that opens such a question (e.g. "End
	 *   story"), so it never looks as harmless as "Copy link".
	 * - `ghost`: quiet actions in lists and menus (text only).
	 */
	export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'danger-outline' | 'ghost';
</script>

<script lang="ts">
	// A button, or a link that looks like one when given `href`. At least
	// 44 px tall, so it's easy to hit with a thumb. Other attributes
	// (onclick, aria-label, form…) are passed on.
	import type { Snippet } from 'svelte';
	import type { HTMLButtonAttributes } from 'svelte/elements';

	interface Props extends Omit<HTMLButtonAttributes, 'class' | 'children'> {
		variant?: ButtonVariant;
		/** Makes it a link (<a>) to this address. */
		href?: string;
		/** Full width, e.g. a form's main action on a phone. */
		wide?: boolean;
		/** True while its action runs: disabled, and announced as busy. */
		busy?: boolean;
		/** The rendered element (bindable), e.g. to move focus back to it. */
		element?: HTMLElement;
		children: Snippet;
	}

	let {
		variant = 'secondary',
		href,
		wide = false,
		busy = false,
		element = $bindable(),
		type = 'button',
		disabled = false,
		children,
		...rest
	}: Props = $props();

	const variants: Record<ButtonVariant, string> = {
		primary: 'bg-ink text-canvas hover:bg-ink/90',
		secondary: 'border border-field text-ink hover:bg-hover',
		danger: 'bg-danger text-canvas hover:bg-danger/90',
		'danger-outline': 'border border-danger text-danger hover:bg-hover',
		ghost: 'text-muted hover:bg-hover hover:text-ink'
	};

	const classes = $derived(
		`inline-flex min-h-11 items-center justify-center gap-2 rounded-control px-4 text-control font-semibold transition-colors motion-reduce:transition-none disabled:cursor-not-allowed disabled:opacity-50 ${variants[variant]} ${wide ? 'w-full' : ''}`
	);
</script>

{#if href}
	<a bind:this={element} {href} class={classes} {...rest as Record<string, unknown>}>
		{@render children()}
	</a>
{:else}
	<button
		bind:this={element}
		{type}
		disabled={disabled || busy}
		aria-busy={busy || undefined}
		class={classes}
		{...rest}
	>
		{@render children()}
	</button>
{/if}
