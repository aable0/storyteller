import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

/** @type {import('@sveltejs/kit').Config} */
const config = {
	// Consult https://svelte.dev/docs/kit/integrations
	// for more information about preprocessors
	preprocess: vitePreprocess(),

	kit: {
		// The app is built into plain files in build/ (no Node server):
		// every page renders in the browser (ssr = false in +layout.ts).
		// `fallback` writes an index.html that the web server returns for
		// any path without a file of its own, so links opened cold from a
		// chat message (/join/<token>, /read/<token>) still load the app.
		// See docs/decisions.md.
		adapter: adapter({ fallback: 'index.html' })
	}
};

export default config;
