<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import type { FieldErrors } from '$lib/authForms';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import {
		BLIND_WINDOW_MAX,
		BLIND_WINDOW_MIN,
		LIMIT_CHARS_MAX,
		LIMIT_CHARS_MIN,
		TITLE_MAX,
		type LimitType,
		type Story,
		type Visibility
	} from '$lib/stories';
	import {
		checkNewStory,
		newStoryBody,
		newStoryErrorField,
		type NewStoryField,
		type NewStoryForm
	} from '$lib/storyForm';
	import { pageTitle } from '$lib/title';
	import Button from '../../../../components/ui/Button.svelte';
	import Notice from '../../../../components/ui/Notice.svelte';
	import RadioGroup from '../../../../components/ui/RadioGroup.svelte';
	import TextField from '../../../../components/ui/TextField.svelte';

	const form = $state<NewStoryForm>({
		title: '',
		limitType: 'sentence',
		limitChars: '280',
		visibility: 'full',
		blindWindow: '3'
	});
	// Error *codes* per field, and one for the form (e.g. the server
	// couldn't be reached); the texts are looked up when shown.
	let fieldErrors = $state<FieldErrors<NewStoryField>>({});
	let errorCode = $state('');
	let submitting = $state(false);

	// The field ids, in the order they appear (focus goes to the first problem).
	const ids: Record<NewStoryField, string> = {
		title: 'title',
		limitChars: 'limit-chars',
		blindWindow: 'blind-window'
	};

	// Read when rendering, so they follow the interface language.
	const limitOptions = $derived<{ value: LimitType; label: string; description?: string }[]>([
		{ value: 'word', label: m.story_limit_word(), description: m.story_new_word_hint() },
		{
			value: 'sentence',
			label: m.story_limit_sentence(),
			description: m.story_new_sentence_hint()
		},
		{
			value: 'chars',
			label: m.story_new_limit_chars_option(),
			description: m.story_new_chars_hint()
		}
	]);
	const visibilityOptions = $derived<{ value: Visibility; label: string; description?: string }[]>([
		{
			value: 'full',
			label: m.story_new_visibility_full(),
			description: m.story_new_full_hint()
		},
		{
			value: 'blind',
			label: m.story_new_visibility_blind(),
			description: m.story_new_blind_hint()
		}
	]);

	function errorFor(field: NewStoryField): string {
		const code = fieldErrors[field];
		return code ? errorMessage(code) : '';
	}

	function focusFirstProblem() {
		const first = (Object.keys(ids) as NewStoryField[]).find((field) => fieldErrors[field]);
		if (first) document.getElementById(ids[first])?.focus();
		return first !== undefined;
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) return;
		errorCode = '';
		// Quick feedback with the server's rules; the server checks again.
		fieldErrors = checkNewStory(form);
		if (focusFirstProblem()) return;

		submitting = true;
		const result = await api<{ story: Story }>('/api/stories', {
			method: 'POST',
			body: newStoryBody(form)
		});
		submitting = false;

		if (!result.ok) {
			const field = newStoryErrorField(result.code, form);
			if (field) {
				fieldErrors = { [field]: result.code };
				focusFirstProblem();
			} else {
				errorCode = result.code;
			}
			return;
		}
		await goto(`/stories/${result.data.story.id}`);
	}
</script>

<svelte:head><title>{pageTitle(m.story_new_title())}</title></svelte:head>

<div class="mx-auto max-w-xl">
	<h1 class="font-serif text-title font-semibold text-ink">{m.story_new_title()}</h1>

	<!-- novalidate: the page checks the fields itself (lib/storyForm.ts),
	     with the same rules as the server. -->
	<form onsubmit={handleSubmit} novalidate class="mt-6 space-y-8">
		<TextField
			id={ids.title}
			label={m.story_new_field_title()}
			required
			maxlength={TITLE_MAX}
			bind:value={form.title}
			error={errorFor('title')}
			oninput={() => (fieldErrors.title = undefined)}
		/>

		<!-- The number fields are always there, under their option, and only
		     enabled when it's picked: picking an option never moves what's
		     below it. -->
		<RadioGroup
			name="limit-type"
			legend={m.story_new_limit_legend()}
			options={limitOptions}
			bind:value={form.limitType}
		>
			{#snippet extra(value)}
				{#if value === 'chars'}
					<div class="max-w-xs pb-2 pl-8">
						<TextField
							id={ids.limitChars}
							label={m.story_new_chars_label({ min: LIMIT_CHARS_MIN, max: LIMIT_CHARS_MAX })}
							inputmode="numeric"
							autocomplete="off"
							disabled={form.limitType !== 'chars'}
							bind:value={form.limitChars}
							error={form.limitType === 'chars' ? errorFor('limitChars') : ''}
							oninput={() => (fieldErrors.limitChars = undefined)}
						/>
					</div>
				{/if}
			{/snippet}
		</RadioGroup>

		<RadioGroup
			name="visibility"
			legend={m.story_new_visibility_legend()}
			hint={m.story_new_visibility_fixed()}
			options={visibilityOptions}
			bind:value={form.visibility}
		>
			{#snippet extra(value)}
				{#if value === 'blind'}
					<div class="max-w-xs pb-2 pl-8">
						<TextField
							id={ids.blindWindow}
							label={m.story_new_blind_label({ min: BLIND_WINDOW_MIN, max: BLIND_WINDOW_MAX })}
							inputmode="numeric"
							autocomplete="off"
							disabled={form.visibility !== 'blind'}
							bind:value={form.blindWindow}
							error={form.visibility === 'blind' ? errorFor('blindWindow') : ''}
							oninput={() => (fieldErrors.blindWindow = undefined)}
						/>
					</div>
				{/if}
			{/snippet}
		</RadioGroup>

		{#if errorCode}
			<Notice tone="error">{errorMessage(errorCode)}</Notice>
		{/if}

		<!-- On a phone, the main action is on top and full width. -->
		<div class="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
			<Button href="/">{m.story_new_cancel()}</Button>
			<Button type="submit" variant="primary" busy={submitting}>{m.story_new_submit()}</Button>
		</div>
	</form>
</div>
