<script lang="ts">
	import { m } from '$lib/paraglide/messages';
	import { getLocale, isLocale, locales, setLocale, type Locale } from '$lib/paraglide/runtime';
	import Select from './ui/Select.svelte';

	interface Props {
		/** Show "Language" above the menu (in the account menu), or keep it for screen readers. */
		showLabel?: boolean;
	}

	let { showLabel = false }: Props = $props();

	// Each language is written in its own language, so someone who can't
	// read the current one still recognises theirs. Not translated on purpose.
	const names: Record<Locale, string> = { en: 'English', tr: 'Türkçe' };
	const options = locales.map((locale) => ({ value: locale, label: names[locale], lang: locale }));

	function change(event: Event & { currentTarget: HTMLSelectElement }) {
		const locale = event.currentTarget.value;
		// Saves the choice in localStorage and reloads the page, which then
		// renders in the new language (see docs/decisions.md).
		if (isLocale(locale)) setLocale(locale);
	}
</script>

<Select
	id="language"
	label={m.language_label()}
	labelHidden={!showLabel}
	value={getLocale()}
	{options}
	onchange={change}
/>
