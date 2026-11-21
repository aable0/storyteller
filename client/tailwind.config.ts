import forms from '@tailwindcss/forms';
import type { Config } from 'tailwindcss';
import defaultTheme from 'tailwindcss/defaultTheme';
import { authorColors, colors } from './tokens.js';

export default {
	content: ['./src/**/*.{html,js,svelte,ts}'],

	theme: {
		extend: {
			// Tailwind's own palette (gray-900, blue-500…) stays for the pages
			// not rebuilt yet; new UI uses only these (docs/ui-guide.md).
			colors: {
				...colors,
				// `text-author-1` … `text-author-8`, `bg-author-1` …
				author: Object.fromEntries(authorColors.map((hex, i) => [String(i + 1), hex]))
			},
			// Self-hosted (imported in src/routes/+layout.svelte). Replacing the
			// defaults means every `font-sans`/`font-serif` uses them, old pages too.
			fontFamily: {
				sans: ['"Inter Variable"', ...defaultTheme.fontFamily.sans],
				serif: ['"Newsreader Variable"', ...defaultTheme.fontFamily.serif]
			},
			// Next to Tailwind's text-sm (14 px) and text-base (16 px, the UI
			// default and the minimum for inputs: iPhone Safari zooms into
			// smaller ones).
			fontSize: {
				/** Metadata only (dates, "Started by…"), never buttons or labels. */
				meta: ['0.8125rem', { lineHeight: '1.125rem' }],
				/** Buttons and field labels. */
				control: ['0.9375rem', { lineHeight: '1.25rem' }],
				/** Story text and the boxes you write it in. */
				story: ['1.125rem', { lineHeight: '1.7' }],
				/** Page and story titles (with font-serif font-semibold). */
				title: ['1.75rem', { lineHeight: '1.2' }]
			},
			borderRadius: {
				/** Buttons and inputs. */
				control: '10px',
				/** Sheets and menus. */
				sheet: '16px'
			},
			boxShadow: {
				/** Anything that floats over the page (menus, sheets). */
				float: '0 12px 32px rgb(0 0 0 / 0.5)'
			}
		}
	},

	plugins: [forms]
} satisfies Config;
