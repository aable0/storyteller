<script lang="ts">
	import '../app.css';
	import { getLocale } from '$lib/paraglide/runtime';

	let { children } = $props();

	// Tell the browser (screen readers, hyphenation, spell check) which
	// language the page is in. app.html says "en" until this runs; the
	// language only changes through a page reload, so once is enough.
	document.documentElement.lang = getLocale();
</script>

{@render children()}
