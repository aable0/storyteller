<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import FormElement from '../../../components/FormElement.svelte';
	import { api, type User } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { safeRedirect } from '$lib/redirect';
	import { setUser } from '$lib/session.svelte';
	import { pageTitle } from '$lib/title';

	let username = $state('');
	let password = $state('');
	// The error *code*; the text is looked up when shown, in the current language.
	let errorCode = $state('');
	let submitting = $state(false);

	// Where to go after logging in, e.g. the protected page that sent us here.
	const redirectTo = $derived(page.url.searchParams.get('redirectTo'));
	const signupHref = $derived(
		redirectTo ? '/signup?redirectTo=' + encodeURIComponent(redirectTo) : '/signup'
	);

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault(); // handle it here instead of reloading the page
		errorCode = '';
		submitting = true;
		const result = await api<{ user: User }>('/api/login', {
			method: 'POST',
			body: { username, password }
		});
		submitting = false;

		if (!result.ok) {
			errorCode = result.code;
			return;
		}
		setUser(result.data.user);
		await goto(safeRedirect(redirectTo));
	}
</script>

<svelte:head><title>{pageTitle(m.login_title())}</title></svelte:head>

<div class="flex min-h-screen flex-col items-center justify-center space-y-4 px-4">
	<h1 class="text-3xl text-white">{m.login_title()}</h1>
	<form onsubmit={handleSubmit} class="flex w-full max-w-sm flex-col items-center space-y-4">
		<FormElement
			label={m.form_username()}
			id="username"
			required
			autoComplete="username"
			bind:value={username}
		/>
		<FormElement
			label={m.form_password()}
			id="password"
			type="password"
			required
			autoComplete="current-password"
			bind:value={password}
		/>
		{#if errorCode}
			<p role="alert" class="w-full text-sm text-red-400">{errorMessage(errorCode)}</p>
		{/if}
		<button class="btn btn-blue" disabled={submitting}>{m.login_submit()}</button>
	</form>
	<p class="text-sm text-gray-300">
		{m.login_no_account()}
		<a href={signupHref} class="text-white underline">{m.login_signup_link()}</a>
	</p>
</div>
