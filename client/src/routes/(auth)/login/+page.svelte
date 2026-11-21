<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import FormElement from '../../../components/FormElement.svelte';
	import { api, type User } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { safeRedirect } from '$lib/redirect';
	import { setUser } from '$lib/session.svelte';

	let username = $state('');
	let password = $state('');
	let error = $state('');
	let submitting = $state(false);

	// Where to go after logging in, e.g. the protected page that sent us here.
	const redirectTo = $derived(page.url.searchParams.get('redirectTo'));
	const signupHref = $derived(
		redirectTo ? '/signup?redirectTo=' + encodeURIComponent(redirectTo) : '/signup'
	);

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault(); // handle it here instead of reloading the page
		error = '';
		submitting = true;
		const result = await api<{ user: User }>('/api/login', {
			method: 'POST',
			body: { username, password }
		});
		submitting = false;

		if (!result.ok) {
			error = errorMessage(result.code);
			return;
		}
		setUser(result.data.user);
		await goto(safeRedirect(redirectTo));
	}
</script>

<div class="flex min-h-screen flex-col items-center justify-center space-y-4 px-4">
	<h1 class="text-3xl text-white">Log in</h1>
	<form onsubmit={handleSubmit} class="flex w-full max-w-sm flex-col items-center space-y-4">
		<FormElement
			label="Username"
			id="username"
			required
			autoComplete="username"
			bind:value={username}
		/>
		<FormElement
			label="Password"
			id="password"
			type="password"
			required
			autoComplete="current-password"
			bind:value={password}
		/>
		{#if error}
			<p role="alert" class="w-full text-sm text-red-400">{error}</p>
		{/if}
		<button class="btn btn-blue" disabled={submitting}>Log in</button>
	</form>
	<p class="text-sm text-gray-300">
		No account yet? <a href={signupHref} class="text-white underline">Sign up</a>
	</p>
</div>
