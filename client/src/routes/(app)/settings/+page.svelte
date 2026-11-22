<script lang="ts">
	// Settings. For now one: push notifications on this device. What the
	// switch can do depends on the browser (see $lib/push.ts):
	// - not supported at all: say so;
	// - an iPhone outside the installed app: how to install it;
	// - blocked in the browser: how to unblock;
	// - the server has no push keys: say so, switch disabled (unless it's
	//   still on here: turning it off doesn't need the keys).
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import {
		disablePush,
		enablePush,
		pushState,
		pushSupport,
		testPush,
		type PushState
	} from '$lib/push';
	import { session } from '$lib/session.svelte';
	import { pageTitle } from '$lib/title';
	import Button from '../../../components/ui/Button.svelte';
	import Notice from '../../../components/ui/Notice.svelte';
	import Switch from '../../../components/ui/Switch.svelte';

	const support = pushSupport();

	/** Whether notifications are on here; `loading` until that's known. */
	let current = $state<PushState | 'loading'>('loading');
	/** The server has no push keys (push_unavailable). */
	let unavailable = $state(false);
	let busy = $state(false);
	let errorCode = $state<string | null>(null);
	let testing = $state(false);
	let testResult = $state<'sent' | 'failed' | null>(null);

	const userId = $derived(session.user?.id);

	$effect(() => {
		if (support !== 'ready' || userId === undefined) return;
		const id = userId;
		void (async () => {
			const [key, now] = await Promise.all([
				api('/api/push/key'),
				// If the browser can't say (a broken service worker, blocked
				// storage), show the switch as off rather than stuck.
				pushState(id).catch((): PushState => 'off')
			]);
			unavailable = !key.ok && key.code === 'push_unavailable';
			current = now;
		})();
	});

	async function toggle(on: boolean) {
		if (userId === undefined) return;
		busy = true;
		errorCode = null;
		testResult = null;
		try {
			if (on) {
				const result = await enablePush(userId);
				current = result.state;
				errorCode = result.code ?? null;
			} else {
				current = await disablePush();
			}
		} finally {
			busy = false;
		}
	}

	async function sendTest() {
		testing = true;
		testResult = null;
		errorCode = null;
		const result = await testPush();
		testing = false;
		if (!result.ok) {
			errorCode = result.code;
		} else {
			testResult = result.data.sent > 0 ? 'sent' : 'failed';
		}
	}
</script>

<svelte:head><title>{pageTitle(m.settings_title())}</title></svelte:head>

<div class="max-w-prose space-y-8">
	<h1 class="font-serif text-title font-semibold text-ink">{m.settings_title()}</h1>

	<section aria-labelledby="notifications-heading" class="space-y-4">
		<h2 id="notifications-heading" class="text-lg font-semibold text-ink">
			{m.settings_notifications_heading()}
		</h2>

		{#if support === 'unsupported'}
			<Notice>{m.settings_push_unsupported()}</Notice>
		{:else if support === 'needs-install'}
			<Notice>{m.settings_push_ios_install()}</Notice>
		{:else}
			<Switch
				id="push-switch"
				label={m.settings_push_label()}
				description={m.settings_push_description()}
				checked={current === 'on'}
				onchange={toggle}
				{busy}
				disabled={current === 'loading' ||
					current === 'denied' ||
					(unavailable && current !== 'on')}
			/>

			{#if unavailable}
				<Notice>{errorMessage('push_unavailable')}</Notice>
			{:else if current === 'denied'}
				<Notice tone="warning">{m.settings_push_denied()}</Notice>
			{/if}

			{#if errorCode}
				<Notice tone="error">{errorMessage(errorCode)}</Notice>
			{/if}

			{#if current === 'on'}
				<div class="space-y-3">
					<Button busy={testing} onclick={sendTest}>{m.settings_push_test()}</Button>
					{#if testResult === 'sent'}
						<Notice tone="success">{m.settings_push_test_sent()}</Notice>
					{:else if testResult === 'failed'}
						<Notice tone="error">{m.settings_push_test_failed()}</Notice>
					{/if}
				</div>
			{/if}
		{/if}
	</section>
</div>
