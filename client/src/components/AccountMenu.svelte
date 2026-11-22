<script lang="ts">
	// The account button at the right of the header (your initial), and
	// the small menu it opens: who you're signed in as, the language,
	// Settings and Log out. Keeping these out of the header row is what lets the header
	// fit in one row on a phone, in Turkish too.
	//
	// A disclosure (a button that shows and hides a panel), not an ARIA
	// "menu": it holds a select and a button, which menu roles don't allow.
	// It closes on Escape (focus back to the button), on a click outside,
	// and when the page changes.
	import { afterNavigate } from '$app/navigation';
	import { tick } from 'svelte';
	import { m } from '$lib/paraglide/messages';
	import LanguageSwitcher from './LanguageSwitcher.svelte';
	import Button from './ui/Button.svelte';

	interface Props {
		username: string;
		onlogout: () => Promise<void>;
	}

	let { username, onlogout }: Props = $props();

	let open = $state(false);
	let loggingOut = $state(false);
	let root = $state<HTMLElement>();
	let button = $state<HTMLButtonElement>();

	// The first letter as people see it (Array.from keeps a letter like
	// "İ" or an emoji whole); toLocaleUpperCase so "i" becomes "İ" in Turkish.
	const initial = $derived((Array.from(username)[0] ?? '?').toLocaleUpperCase());

	afterNavigate(() => (open = false));

	async function close(returnFocus: boolean) {
		open = false;
		if (returnFocus) {
			await tick();
			button?.focus();
		}
	}

	function handleWindowClick(event: MouseEvent) {
		if (open && root && !root.contains(event.target as Node)) void close(false);
	}

	function handleKeydown(event: KeyboardEvent) {
		if (open && event.key === 'Escape') {
			event.preventDefault();
			void close(true);
		}
	}

	async function logout() {
		loggingOut = true;
		await onlogout();
		loggingOut = false;
	}
</script>

<svelte:window onclick={handleWindowClick} onkeydown={handleKeydown} />

<div bind:this={root} class="relative">
	<button
		bind:this={button}
		type="button"
		aria-expanded={open}
		aria-controls="account-menu"
		aria-label={m.shell_account_menu()}
		title={username}
		onclick={() => (open = !open)}
		class="grid h-11 w-11 place-items-center rounded-full text-control font-semibold text-ink hover:bg-hover"
	>
		<span
			aria-hidden="true"
			class="grid h-8 w-8 place-items-center rounded-full border border-field {open
				? 'border-ink'
				: ''}">{initial}</span
		>
	</button>

	{#if open}
		<div
			id="account-menu"
			class="absolute right-0 top-full z-40 mt-2 w-64 space-y-4 rounded-sheet border border-line bg-raised p-4 shadow-float"
		>
			<p class="break-words text-sm text-muted">
				{m.shell_signed_in_as({ username })}
			</p>
			<LanguageSwitcher showLabel />
			<Button variant="ghost" wide href="/settings">{m.shell_settings()}</Button>
			<Button variant="secondary" wide busy={loggingOut} onclick={logout}>
				{m.shell_log_out()}
			</Button>
		</div>
	{/if}
</div>
