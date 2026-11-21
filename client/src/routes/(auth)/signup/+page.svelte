<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import FormElement from '../../../components/FormElement.svelte';
	import { api, type User } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { safeRedirect } from '$lib/redirect';
	import { setUser } from '$lib/session.svelte';

	let username = $state('');
	let email = $state('');
	let password = $state('');
	let repeatPassword = $state('');
	let error = $state('');
	let submitting = $state(false);

	const redirectTo = $derived(page.url.searchParams.get('redirectTo'));
	const loginHref = $derived(
		redirectTo ? '/login?redirectTo=' + encodeURIComponent(redirectTo) : '/login'
	);

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		// The browser already checked the field rules (pattern, minlength…).
		// The server checks them again; this is only for quick feedback.
		if (password !== repeatPassword) {
			error = errorMessage('passwords_dont_match');
			return;
		}

		submitting = true;
		const result = await api<{ user: User }>('/api/register', {
			method: 'POST',
			body: { username, email, password }
		});
		submitting = false;

		if (!result.ok) {
			error = errorMessage(result.code);
			return;
		}
		// Signing up also logs you in (the backend set the cookie).
		setUser(result.data.user);
		await goto(safeRedirect(redirectTo));
	}
</script>

<div class="flex min-h-screen flex-col items-center justify-center space-y-4 px-4">
	<h1 class="text-3xl text-white">Sign up</h1>
	<form onsubmit={handleSubmit} class="flex w-full max-w-sm flex-col items-center space-y-4">
		<!-- Same rules as the server (backend/internal/handlers/validate.go). -->
		<FormElement
			label="Username"
			id="username"
			required
			minLength={3}
			maxLength={20}
			pattern="[A-Za-z0-9_]+"
			title="3–20 characters: letters, digits and _"
			autoComplete="username"
			bind:value={username}
		/>
		<FormElement
			label="Email address"
			id="email"
			type="email"
			required
			autoComplete="email"
			bind:value={email}
		/>
		<FormElement
			label="Password"
			id="password"
			type="password"
			required
			minLength={8}
			autoComplete="new-password"
			bind:value={password}
		/>
		<FormElement
			label="Repeat password"
			id="repeat-password"
			type="password"
			required
			minLength={8}
			autoComplete="new-password"
			bind:value={repeatPassword}
		/>
		{#if error}
			<p role="alert" class="w-full text-sm text-red-400">{error}</p>
		{/if}
		<button class="btn btn-blue" disabled={submitting}>Sign up</button>
	</form>
	<p class="text-sm text-gray-300">
		Already have an account? <a href={loginHref} class="text-white underline">Log in</a>
	</p>
</div>
