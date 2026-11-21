<script lang="ts">
	// "Story info" and anything like it: one block of content that is a
	// bottom sheet on phones and a side panel on wide screens. It's one
	// copy in the page either way, so ids stay unique and the controls
	// inside (with requests in flight and their `busy` flags) are never
	// recreated. Closing only hides it.
	//
	// On phones, while open, it's a modal dialog:
	// - focus moves into it, and Tab stays inside;
	// - Escape, the Close button or a tap on the dimmed page close it, and
	//   focus goes back to whatever opened it (unless something else has
	//   taken focus meanwhile, e.g. the page moved it on purpose);
	// - the page behind doesn't scroll.
	// An Escape that a control inside already handled (an open
	// InlineConfirm calls preventDefault) only closes that control.
	//
	// From `lg` up it's a sticky panel beside the content, always shown;
	// `open` doesn't matter there.
	import { tick, untrack, type Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import Button from './Button.svelte';

	interface Props {
		id: string;
		title: string;
		/** The Close button's text (phones only). */
		closeLabel: string;
		/** Whether the sheet shows on a phone (bindable). */
		open?: boolean;
		children: Snippet;
	}

	let { id, title, closeLabel, open = $bindable(false), children }: Props = $props();

	// Tailwind's `lg` breakpoint, where the sheet becomes a panel.
	const wide = new MediaQuery('min-width: 1024px');
	const modal = $derived(open && !wide.current);

	let panel = $state<HTMLElement>();

	$effect(() => {
		if (!modal) return;
		const opener = untrack(() => document.activeElement) as HTMLElement | null;
		void tick().then(() => panel?.focus());
		const overflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
		return () => {
			document.body.style.overflow = overflow;
			void tick().then(() => {
				const active = document.activeElement;
				if (active === document.body || active === null || panel?.contains(active)) {
					opener?.focus();
				}
			});
		};
	});

	const focusable =
		'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

	function handleKeydown(event: KeyboardEvent) {
		if (!modal || !panel) return;
		if (event.key === 'Escape') {
			if (event.defaultPrevented) return;
			event.preventDefault();
			open = false;
			return;
		}
		if (event.key !== 'Tab') return;
		const items = [...panel.querySelectorAll<HTMLElement>(focusable)];
		if (items.length === 0) return;
		const first = items[0];
		const last = items[items.length - 1];
		const active = document.activeElement;
		if (event.shiftKey && (active === first || active === panel)) {
			event.preventDefault();
			last.focus();
		} else if (!event.shiftKey && active === last) {
			event.preventDefault();
			first.focus();
		}
	}
</script>

{#if modal}
	<!-- The dimmed page behind the sheet: a tap closes it. Keyboard users
	     have Escape and the Close button. -->
	<div
		role="presentation"
		class="fixed inset-0 z-40 bg-canvas/80"
		onclick={() => (open = false)}
	></div>
{/if}

<section
	bind:this={panel}
	{id}
	role={modal ? 'dialog' : 'region'}
	aria-modal={modal || undefined}
	aria-labelledby="{id}-title"
	tabindex="-1"
	onkeydown={handleKeydown}
	class="focus:outline-none max-lg:fixed max-lg:inset-x-0 max-lg:bottom-0 max-lg:z-50 max-lg:max-h-[85dvh] max-lg:overflow-y-auto max-lg:overscroll-contain max-lg:rounded-t-sheet max-lg:border-t max-lg:border-line max-lg:bg-raised max-lg:px-5 max-lg:pb-8 max-lg:pt-3 max-lg:shadow-float lg:sticky lg:top-6 lg:max-h-[calc(100dvh-3rem)] lg:overflow-y-auto {open
		? ''
		: 'max-lg:hidden'}"
>
	<div class="mb-4 flex items-center justify-between gap-4">
		<h2 id="{id}-title" class="font-serif text-xl font-semibold text-ink">{title}</h2>
		<div class="lg:hidden">
			<Button variant="ghost" onclick={() => (open = false)}>{closeLabel}</Button>
		</div>
	</div>
	{@render children()}
</section>
