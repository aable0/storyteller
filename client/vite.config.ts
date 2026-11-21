import { paraglideVitePlugin } from '@inlang/paraglide-js';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		// Compiles messages/*.json into typed functions in src/lib/paraglide.
		// The rest of its settings are in project.inlang/paraglide.config.js.
		paraglideVitePlugin({ project: './project.inlang' }),
		sveltekit()
	]
});
