<script lang="ts">
	import { goto } from '$app/navigation';
	import FormElement from '../../../../components/FormElement.svelte';
	import { api } from '$lib/api';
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
	import { pageTitle } from '$lib/title';

	let title = $state('');
	let limitType = $state<LimitType>('sentence');
	let limitChars = $state(280);
	let visibility = $state<Visibility>('full');
	let blindWindow = $state(3);
	let errorCode = $state('');
	let submitting = $state(false);

	// `label` is a message function, called when rendering.
	const options: { value: LimitType; label: () => string }[] = [
		{ value: 'word', label: m.story_limit_word },
		{ value: 'sentence', label: m.story_limit_sentence },
		{ value: 'chars', label: m.story_new_limit_chars_option }
	];
	const visibilityOptions: { value: Visibility; label: () => string }[] = [
		{ value: 'full', label: m.story_new_visibility_full },
		{ value: 'blind', label: m.story_new_visibility_blind }
	];

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		errorCode = '';
		submitting = true;
		// limitChars is only allowed with "chars", and blindWindow only
		// with "blind".
		const result = await api<{ story: Story }>('/api/stories', {
			method: 'POST',
			body: {
				title,
				limitType,
				...(limitType === 'chars' && { limitChars }),
				visibility,
				...(visibility === 'blind' && { blindWindow })
			}
		});
		submitting = false;

		if (!result.ok) {
			errorCode = result.code;
			return;
		}
		await goto(`/stories/${result.data.story.id}`);
	}
</script>

<svelte:head><title>{pageTitle(m.story_new_title())}</title></svelte:head>

<h1 class="text-3xl font-bold">{m.story_new_title()}</h1>

<form onsubmit={handleSubmit} class="mt-6 flex max-w-md flex-col space-y-6">
	<FormElement
		label={m.story_new_field_title()}
		id="title"
		required
		maxLength={TITLE_MAX}
		bind:value={title}
	/>

	<fieldset>
		<legend class="text-sm font-medium leading-6">{m.story_new_limit_legend()}</legend>
		<div class="mt-2 space-y-2">
			{#each options as option (option.value)}
				<label class="flex items-center gap-2">
					<input type="radio" name="limitType" value={option.value} bind:group={limitType} />
					{option.label()}
				</label>
			{/each}
		</div>
		{#if limitType === 'sentence'}
			<p class="mt-2 text-sm text-gray-400">{m.story_new_sentence_hint()}</p>
		{/if}
		{#if limitType === 'chars'}
			<label for="limitChars" class="mt-4 block text-sm font-medium leading-6">
				{m.story_new_chars_label({ min: LIMIT_CHARS_MIN, max: LIMIT_CHARS_MAX })}
			</label>
			<input
				id="limitChars"
				type="number"
				required
				min={LIMIT_CHARS_MIN}
				max={LIMIT_CHARS_MAX}
				bind:value={limitChars}
				class="mt-2 block w-32 rounded-md border-0 px-1.5 py-1.5 text-gray-900 ring-1 ring-inset ring-gray-300"
			/>
		{/if}
	</fieldset>

	<fieldset>
		<legend class="text-sm font-medium leading-6">{m.story_new_visibility_legend()}</legend>
		<p class="text-sm text-gray-400">{m.story_new_visibility_fixed()}</p>
		<div class="mt-2 space-y-2">
			{#each visibilityOptions as option (option.value)}
				<label class="flex items-center gap-2">
					<input type="radio" name="visibility" value={option.value} bind:group={visibility} />
					{option.label()}
				</label>
			{/each}
		</div>
		{#if visibility === 'blind'}
			<p class="mt-2 text-sm text-gray-400">{m.story_new_blind_hint()}</p>
			<label for="blindWindow" class="mt-4 block text-sm font-medium leading-6">
				{m.story_new_blind_label({ min: BLIND_WINDOW_MIN, max: BLIND_WINDOW_MAX })}
			</label>
			<input
				id="blindWindow"
				type="number"
				required
				min={BLIND_WINDOW_MIN}
				max={BLIND_WINDOW_MAX}
				bind:value={blindWindow}
				class="mt-2 block w-32 rounded-md border-0 px-1.5 py-1.5 text-gray-900 ring-1 ring-inset ring-gray-300"
			/>
		{/if}
	</fieldset>

	{#if errorCode}
		<p role="alert" class="text-sm text-red-400">{errorMessage(errorCode)}</p>
	{/if}
	<div>
		<button class="btn btn-blue" disabled={submitting}>{m.story_new_submit()}</button>
	</div>
</form>
