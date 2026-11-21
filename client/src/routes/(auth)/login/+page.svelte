<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import Button from '../../../components/ui/Button.svelte';
	import Notice from '../../../components/ui/Notice.svelte';
	import TextField from '../../../components/ui/TextField.svelte';
	import { api, type User } from '$lib/api';
	import { checkLogin, type FieldErrors, type LoginField } from '$lib/authForms';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { safeRedirect } from '$lib/redirect';
	import { setUser } from '$lib/session.svelte';
	import { pageTitle } from '$lib/title';

	let username = $state('');
	let password = $state('');
	// Error *codes*; the texts are looked up when shown, in the current language.
	let fieldErrors = $state<FieldErrors<LoginField>>({});
	let errorCode = $state('');
	let submitting = $state(false);

	// Where to go after logging in, e.g. the protected page that sent us here.
	const redirectTo = $derived(page.url.searchParams.get('redirectTo'));
	const signupHref = $derived(
		redirectTo ? '/signup?redirectTo=' + encodeURIComponent(redirectTo) : '/signup'
	);

	// Field ids, in the order the fields appear (focus goes to the first problem).
	const ids: Record<LoginField, string> = { username: 'username', password: 'password' };

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault(); // handle it here instead of reloading the page
		errorCode = '';
		fieldErrors = checkLogin({ username, password });
		const first = (Object.keys(ids) as LoginField[]).find((field) => fieldErrors[field]);
		if (first) {
			document.getElementById(ids[first])?.focus();
			return;
		}

		submitting = true;
		const result = await api<{ user: User }>('/api/login', {
			method: 'POST',
			body: { username, password }
		});
		submitting = false;

		if (!result.ok) {
			errorCode = result.code;
			// Wrong username or password: start the password again.
			if (result.code === 'invalid_credentials') password = '';
			return;
		}
		setUser(result.data.user);
		await goto(safeRedirect(redirectTo));
	}
</script>

<svelte:head><title>{pageTitle(m.login_title())}</title></svelte:head>

<h1 class="font-serif text-title font-semibold text-ink">{m.login_title()}</h1>

<!-- novalidate: the page checks the fields itself (lib/authForms.ts), so
     problems show under each field in the app's language. -->
<form onsubmit={handleSubmit} novalidate class="mt-6 space-y-5">
	<TextField
		id={ids.username}
		label={m.form_username()}
		required
		autocomplete="username"
		autocapitalize="none"
		spellcheck={false}
		bind:value={username}
		error={fieldErrors.username ? errorMessage(fieldErrors.username) : ''}
		oninput={() => (fieldErrors.username = undefined)}
	/>
	<TextField
		id={ids.password}
		label={m.form_password()}
		type="password"
		required
		autocomplete="current-password"
		bind:value={password}
		error={fieldErrors.password ? errorMessage(fieldErrors.password) : ''}
		oninput={() => (fieldErrors.password = undefined)}
	/>
	{#if errorCode}
		<Notice tone="error">{errorMessage(errorCode)}</Notice>
	{/if}
	<Button type="submit" variant="primary" wide busy={submitting}>{m.login_submit()}</Button>
</form>

<p class="mt-8 text-control text-muted">
	{m.login_no_account()}
	<a
		href={signupHref}
		class="ml-1 inline-flex min-h-11 items-center font-semibold text-ink underline decoration-accent decoration-2 underline-offset-4"
	>
		{m.login_signup_link()}
	</a>
</p>
