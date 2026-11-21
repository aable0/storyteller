// Author colours for "Show who wrote what". Every author gets a number
// (their place in the byline, from 1) and a colour. Colour is never the
// only cue: each part also starts with its author's number, explained by
// a legend, so a reader who can't tell two colours apart (or a story
// with more authors than colours) still works.

export type ColourVariant = 'dark' | 'paper';

interface AuthorColour {
	/** Text colour for the author's parts, number and legend entry. */
	text: string;
	/** Background for the legend's colour swatch. */
	swatch: string;
}

// Written out in full: Tailwind only keeps class names it can find in
// the source, so names built at runtime (`text-author-${n}`) would be
// missing from the CSS. The dark shades are the `author-1…8` tokens
// (tokens.js), and the paper shades are Tailwind's. Both are checked
// against WCAG AA (4.5:1) by scripts/check-contrast.js, which reads the
// paper classes from this file.
const palettes: Record<ColourVariant, AuthorColour[]> = {
	dark: [
		{ text: 'text-author-1', swatch: 'bg-author-1' },
		{ text: 'text-author-2', swatch: 'bg-author-2' },
		{ text: 'text-author-3', swatch: 'bg-author-3' },
		{ text: 'text-author-4', swatch: 'bg-author-4' },
		{ text: 'text-author-5', swatch: 'bg-author-5' },
		{ text: 'text-author-6', swatch: 'bg-author-6' },
		{ text: 'text-author-7', swatch: 'bg-author-7' },
		{ text: 'text-author-8', swatch: 'bg-author-8' }
	],
	paper: [
		{ text: 'text-blue-700', swatch: 'bg-blue-700' },
		{ text: 'text-rose-700', swatch: 'bg-rose-700' },
		{ text: 'text-emerald-800', swatch: 'bg-emerald-800' },
		{ text: 'text-amber-800', swatch: 'bg-amber-800' },
		{ text: 'text-violet-700', swatch: 'bg-violet-700' },
		{ text: 'text-cyan-800', swatch: 'bg-cyan-800' },
		{ text: 'text-fuchsia-700', swatch: 'bg-fuchsia-700' },
		{ text: 'text-lime-800', swatch: 'bg-lime-800' }
	]
};

/**
 * Each author's number: their place in the byline, from 1. Keyed by
 * username, because the public story has no user IDs (usernames are
 * unique). The byline lists members in turn order, then removed members
 * who wrote something, so removing a member renumbers those after them.
 */
export function authorNumbers(authors: { username: string }[]): Map<string, number> {
	return new Map(authors.map((author, i) => [author.username, i + 1]));
}

/** The colour for author number `n`. Past the palette's end, colours repeat (numbers don't). */
export function authorColour(n: number, variant: ColourVariant): AuthorColour {
	const palette = palettes[variant];
	return palette[(n - 1) % palette.length];
}
