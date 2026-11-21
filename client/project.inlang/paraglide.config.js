// Paraglide settings, shared by the Vite plugin (dev server and build)
// and the `paraglide-js compile` CLI (used by `npm run check`), so both
// generate the same code. See docs/decisions.md ("i18n with Paraglide").
import { defineConfig } from '@inlang/paraglide-js';

export default defineConfig({
	// Generated code; git-ignored (Paraglide writes its own .gitignore).
	outdir: './src/lib/paraglide',
	// How the language is picked, first match wins:
	// 1. the choice saved by the language switcher (localStorage),
	// 2. the browser's language (navigator.languages; "tr-TR" counts as "tr"),
	// 3. English.
	// There's no "url" strategy: URLs stay the same in every language.
	strategy: ['localStorage', 'preferredLanguage', 'baseLocale'],
	// One module per language. The CLI and the Vite plugin have different
	// defaults, so pin it to keep their output identical.
	outputStructure: 'locale-modules'
});
