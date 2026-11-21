<script lang="ts">
	// The two-step confirmation for actions that change a story for
	// everyone (end, skip, remove…): a button, which opens a question in
	// place with Cancel and "Yes, …". Never the browser's confirm(), which
	// blocks the page and looks out of place.
	//
	// - Opening moves keyboard focus to the question, so screen readers
	//   read it; closing (Cancel, Escape, or the page setting `open` to
	//   false) puts focus back on the button, if it was inside.
	// - Cancel comes first and "Yes" second: a double click on the button
	//   lands on the question or on Cancel, never on "Yes".
	// - It doesn't close itself after `onconfirm`: the page decides (bind
	//   `open`), e.g. it stays open to show an error, or the whole thing
	//   disappears once the story has changed.
	// - `children` adds content between the question and the buttons
	//   (e.g. the rejoin/block choice when removing a member).
	import { tick, untrack, type Snippet } from 'svelte';
	import Button, { type ButtonVariant } from './Button.svelte';

	interface Props {
		/** The opening button's text, e.g. "End story". */
		trigger: string;
		/** A longer name for the opening button, for screen readers (e.g. "Remove Bob from the story"). */
		triggerLabel?: string;
		triggerVariant?: ButtonVariant;
		/** E.g. "End the story for everyone? …" */
		question: string;
		/** E.g. "Yes, end it". */
		confirm: string;
		cancel: string;
		/** `danger` for what can't be undone, `primary` for the rest. */
		tone?: 'danger' | 'primary';
		/** Whether the question is showing (bindable). */
		open?: boolean;
		/** True while the action runs: "Yes" is disabled. */
		busy?: boolean;
		/** An error from the action, already translated. Shown open or closed. */
		error?: string;
		onconfirm: () => void | Promise<void>;
		/** Called when the question opens, e.g. to reset a choice inside it. */
		onopen?: () => void;
		children?: Snippet;
	}

	let {
		trigger,
		triggerLabel,
		triggerVariant = 'secondary',
		question,
		confirm,
		cancel,
		tone = 'danger',
		open = $bindable(false),
		busy = false,
		error = '',
		onconfirm,
		onopen,
		children
	}: Props = $props();

	// One id per instance, for aria-labelledby.
	const questionId = `confirm-${Math.random().toString(36).slice(2, 10)}`;

	let root = $state<HTMLElement>();
	let group = $state<HTMLElement>();
	let triggerElement = $state<HTMLElement>();

	function show() {
		open = true;
		onopen?.();
	}

	function hide() {
		open = false;
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			hide();
		}
	}

	// Focus follows `open`, however it changed. Before the DOM updates,
	// remember whether focus was inside (it may be on a button that's
	// about to disappear); after, move it.
	let focusWasInside = false;
	let first = true;
	$effect.pre(() => {
		void open;
		untrack(() => {
			focusWasInside = !!root && root.contains(document.activeElement);
		});
	});
	$effect(() => {
		const isOpen = open;
		untrack(() => {
			if (first) {
				first = false;
				return;
			}
			void tick().then(() => {
				if (isOpen) group?.focus();
				else if (focusWasInside) triggerElement?.focus();
			});
		});
	});
</script>

<div bind:this={root}>
	{#if open}
		<!-- The keydown handler catches Escape from any control inside the
		     question (Cancel, Yes, the radios); the group itself isn't a control. -->
		<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
		<div
			bind:this={group}
			role="group"
			aria-labelledby={questionId}
			tabindex="-1"
			onkeydown={handleKeydown}
			class="space-y-3 rounded-control border border-line p-4"
		>
			<p id={questionId} class="text-control text-ink">{question}</p>
			{#if children}
				{@render children()}
			{/if}
			<div class="flex flex-wrap gap-2">
				<Button variant="secondary" onclick={hide}>{cancel}</Button>
				<Button variant={tone} {busy} onclick={() => void onconfirm()}>{confirm}</Button>
			</div>
		</div>
	{:else}
		<Button
			variant={triggerVariant}
			aria-label={triggerLabel}
			bind:element={triggerElement}
			onclick={show}>{trigger}</Button
		>
	{/if}
	{#if error}
		<p role="alert" class="mt-2 text-sm text-danger">{error}</p>
	{/if}
</div>
