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
	let email = $state('');
	let password = $state('');
	let repeatPassword = $state('');
	// The error *code*; the text is looked up when shown, in the current language.
	let errorCode = $state('');
	let submitting = $state(false);

	const redirectTo = $derived(page.url.searchParams.get('redirectTo'));
	const loginHref = $derived(
		redirectTo ? '/login?redirectTo=' + encodeURIComponent(redirectTo) : '/login'
	);

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		errorCode = '';
		// The browser already checked the field rules (pattern, minlength…).
		// The server checks them again; this is only for quick feedback.
		if (password !== repeatPassword) {
			errorCode = 'passwords_dont_match';
			return;
		}

		submitting = true;
		const result = await api<{ user: User }>('/api/register', {
			method: 'POST',
			body: { username, email, password }
		});
		submitting = false;

		if (!result.ok) {
			errorCode = result.code;
			return;
		}
		// Signing up also logs you in (the backend set the cookie).
		setUser(result.data.user);
		await goto(safeRedirect(redirectTo));
	}
</script>

<svelte:head><title>{pageTitle(m.signup_title())}</title></svelte:head>

<div class="flex min-h-screen flex-col items-center justify-center space-y-4 px-4">
	<h1 class="text-3xl text-white">{m.signup_title()}</h1>
	<form onsubmit={handleSubmit} class="flex w-full max-w-sm flex-col items-center space-y-4">
		<!-- Same rules as the server (backend/internal/handlers/validate.go). -->
		<FormElement
			label={m.form_username()}
			id="username"
			required
			minLength={3}
			maxLength={20}
			pattern="[A-Za-z0-9_]+"
			title={m.signup_username_hint()}
			autoComplete="username"
			bind:value={username}
		/>
		<FormElement
			label={m.form_email()}
			id="email"
			type="email"
			required
			autoComplete="email"
			bind:value={email}
		/>
		<FormElement
			label={m.form_password()}
			id="password"
			type="password"
			required
			minLength={8}
			autoComplete="new-password"
			bind:value={password}
		/>
		<FormElement
			label={m.form_repeat_password()}
			id="repeat-password"
			type="password"
			required
			minLength={8}
			autoComplete="new-password"
			bind:value={repeatPassword}
		/>
		{#if errorCode}
			<p role="alert" class="w-full text-sm text-red-400">{errorMessage(errorCode)}</p>
		{/if}
		<button class="btn btn-blue" disabled={submitting}>{m.signup_submit()}</button>
	</form>
	<p class="text-sm text-gray-300">
		{m.signup_have_account()}
		<a href={loginHref} class="text-white underline">{m.signup_login_link()}</a>
	</p>
</div>
