<script lang="ts">
	import { m } from '$lib/paraglide/messages';
	import { getLocale, isLocale, locales, setLocale, type Locale } from '$lib/paraglide/runtime';

	// Each language is written in its own language, so someone who can't
	// read the current one still recognises theirs. Not translated on purpose.
	const names: Record<Locale, string> = { en: 'English', tr: 'Türkçe' };

	function change(event: Event & { currentTarget: HTMLSelectElement }) {
		const locale = event.currentTarget.value;
		// Saves the choice in localStorage and reloads the page, which then
		// renders in the new language (see docs/decisions.md).
		if (isLocale(locale)) setLocale(locale);
	}
</script>

<label class="inline-flex shrink-0 items-center">
	<span class="sr-only">{m.language_label()}</span>
	<select
		value={getLocale()}
		onchange={change}
		class="rounded-md border-0 bg-gray-800 py-1 pl-2 pr-8 text-sm text-white ring-1 ring-inset ring-gray-700"
	>
		{#each locales as locale (locale)}
			<option value={locale} lang={locale}>{names[locale]}</option>
		{/each}
	</select>
</label>
