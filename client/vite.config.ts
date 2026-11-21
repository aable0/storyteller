import { paraglideVitePlugin } from '@inlang/paraglide-js';
import { sveltekit } from '@sveltejs/kit/vite';
import { svelteTesting } from '@testing-library/svelte/vite';
import { defineConfig } from 'vitest/config';

export default defineConfig({
	plugins: [
		// Compiles messages/*.json into typed functions in src/lib/paraglide.
		// The rest of its settings are in project.inlang/paraglide.config.js.
		paraglideVitePlugin({ project: './project.inlang' }),
		sveltekit(),
		// For the component tests: makes Svelte build components for the
		// browser (not SSR) and cleans up the DOM after each test.
		svelteTesting()
	],
	test: {
		// `npm test`: component and unit tests next to the code they test
		// (*.test.ts), in a simulated browser (jsdom).
		environment: 'jsdom',
		include: ['src/**/*.test.ts'],
		setupFiles: ['./src/vitest-setup.ts']
	}
});
