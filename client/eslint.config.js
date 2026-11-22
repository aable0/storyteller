import prettier from 'eslint-config-prettier';
import js from '@eslint/js';
import { includeIgnoreFile } from '@eslint/compat';
import svelte from 'eslint-plugin-svelte';
import globals from 'globals';
import { fileURLToPath } from 'node:url';
import ts from 'typescript-eslint';
const gitignorePath = fileURLToPath(new URL('./.gitignore', import.meta.url));

export default ts.config(
	includeIgnoreFile(gitignorePath),
	js.configs.recommended,
	...ts.configs.recommended,
	...svelte.configs['flat/recommended'],
	prettier,
	...svelte.configs['flat/prettier'],
	{
		languageOptions: {
			globals: {
				...globals.browser,
				...globals.node
			}
		},
		// TypeScript already reports undefined names, and better: ESLint's
		// own rule doesn't know type-only names like a component's
		// `generics="T"` (typescript-eslint recommends turning it off).
		rules: {
			'no-undef': 'off'
		}
	},
	{
		files: ['**/*.svelte'],

		languageOptions: {
			parserOptions: {
				parser: ts.parser,
				svelteConfig: {
					// eslint-plugin-svelte 2 always compiles components as custom
					// elements, so Svelte (5.5x+) warns that `...rest` props can't
					// be exposed on one. The app has no custom elements, so drop
					// that warning; svelte-check still reports every real one.
					onwarn: (warning, handler) => {
						if (warning.code !== 'custom_element_props_identifier') handler(warning);
					}
				}
			}
		}
	}
);
