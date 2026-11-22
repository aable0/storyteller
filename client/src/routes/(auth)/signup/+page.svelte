<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import Button from '../../../components/ui/Button.svelte';
	import Notice from '../../../components/ui/Notice.svelte';
	import TextField from '../../../components/ui/TextField.svelte';
	import { api, type User } from '$lib/api';
	import {
		checkSignup,
		signupErrorField,
		type FieldErrors,
		type SignupField
	} from '$lib/authForms';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { safeRedirect } from '$lib/redirect';
	import { setUser } from '$lib/session.svelte';
	import { pageTitle } from '$lib/title';

	const form = $state<Record<SignupField, string>>({
		username: '',
		email: '',
		password: '',
		repeatPassword: '',
		code: ''
	});
	// Error *codes* per field, and one for the form (e.g. the server
	// couldn't be reached); the texts are looked up when shown.
	let fieldErrors = $state<FieldErrors<SignupField>>({});
	let errorCode = $state('');
	let submitting = $state(false);

	const redirectTo = $derived(page.url.searchParams.get('redirectTo'));
	const loginHref = $derived(
		redirectTo ? '/login?redirectTo=' + encodeURIComponent(redirectTo) : '/login'
	);

	// Field ids, in the order the fields appear (focus goes to the first problem).
	const ids: Record<SignupField, string> = {
		username: 'username',
		email: 'email',
		password: 'password',
		repeatPassword: 'repeat-password',
		code: 'signup-code'
	};

	function focusFirstProblem() {
		const first = (Object.keys(ids) as SignupField[]).find((field) => fieldErrors[field]);
		if (first) document.getElementById(ids[first])?.focus();
		return first !== undefined;
	}

	function errorFor(field: SignupField): string {
		const code = fieldErrors[field];
		return code ? errorMessage(code) : '';
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		errorCode = '';
		// Quick feedback with the server's rules; the server checks again.
		fieldErrors = checkSignup(form);
		if (focusFirstProblem()) return;

		submitting = true;
		const result = await api<{ user: User }>('/api/register', {
			method: 'POST',
			body: {
				username: form.username,
				email: form.email,
				password: form.password,
				code: form.code
			}
		});
		submitting = false;

		if (!result.ok) {
			// "Username taken" and the like go under their field.
			const field = signupErrorField(result.code);
			if (field) {
				fieldErrors = { [field]: result.code };
				focusFirstProblem();
			} else {
				errorCode = result.code;
			}
			return;
		}
		// Signing up also logs you in (the backend set the cookie).
		setUser(result.data.user);
		await goto(safeRedirect(redirectTo));
	}
</script>

<svelte:head><title>{pageTitle(m.signup_title())}</title></svelte:head>

<h1 class="font-serif text-title font-semibold text-ink">{m.signup_title()}</h1>

<!-- novalidate: the page checks the fields itself (lib/authForms.ts),
     with the same rules as the server (backend/internal/handlers/validate.go). -->
<form onsubmit={handleSubmit} novalidate class="mt-6 space-y-5">
	<TextField
		id={ids.username}
		label={m.form_username()}
		hint={m.signup_username_hint()}
		required
		maxlength={20}
		autocomplete="username"
		autocapitalize="none"
		spellcheck={false}
		bind:value={form.username}
		error={errorFor('username')}
		oninput={() => (fieldErrors.username = undefined)}
	/>
	<TextField
		id={ids.email}
		label={m.form_email()}
		type="email"
		required
		autocomplete="email"
		bind:value={form.email}
		error={errorFor('email')}
		oninput={() => (fieldErrors.email = undefined)}
	/>
	<TextField
		id={ids.password}
		label={m.form_password()}
		hint={m.signup_password_hint()}
		type="password"
		required
		autocomplete="new-password"
		bind:value={form.password}
		error={errorFor('password')}
		oninput={() => (fieldErrors.password = undefined)}
	/>
	<TextField
		id={ids.repeatPassword}
		label={m.form_repeat_password()}
		type="password"
		required
		autocomplete="new-password"
		bind:value={form.repeatPassword}
		error={errorFor('repeatPassword')}
		oninput={() => (fieldErrors.repeatPassword = undefined)}
	/>
	<!-- The friends share one code (REGISTRATION_CODE on the server), so
	     strangers who find the site can't sign up. Not `required`: when the
	     server has no code, it ignores this field. -->
	<TextField
		id={ids.code}
		label={m.signup_code_label()}
		hint={m.signup_code_hint()}
		autocomplete="off"
		autocapitalize="none"
		spellcheck={false}
		bind:value={form.code}
		error={errorFor('code')}
		oninput={() => (fieldErrors.code = undefined)}
	/>
	{#if errorCode}
		<Notice tone="error">{errorMessage(errorCode)}</Notice>
	{/if}
	<Button type="submit" variant="primary" wide busy={submitting}>{m.signup_submit()}</Button>
</form>

<p class="mt-8 text-control text-muted">
	{m.signup_have_account()}
	<a
		href={loginHref}
		class="ml-1 inline-flex min-h-11 items-center font-semibold text-ink underline decoration-accent decoration-2 underline-offset-4"
	>
		{m.signup_login_link()}
	</a>
</p>
