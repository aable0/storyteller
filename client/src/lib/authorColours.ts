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
// the source, so names built at runtime (`text-${hue}-300`) would be
// missing from the CSS. Contrast (WCAG, target 4.5:1 for normal text):
// the dark shades are 10.6–15.4:1 on gray-950 and 7.8–11.3:1 on the
// blue-950 highlight; the paper shades are 6.1–7.4:1 on amber-50.
const palettes: Record<ColourVariant, AuthorColour[]> = {
	dark: [
		{ text: 'text-blue-300', swatch: 'bg-blue-300' },
		{ text: 'text-rose-300', swatch: 'bg-rose-300' },
		{ text: 'text-emerald-300', swatch: 'bg-emerald-300' },
		{ text: 'text-amber-300', swatch: 'bg-amber-300' },
		{ text: 'text-violet-300', swatch: 'bg-violet-300' },
		{ text: 'text-cyan-300', swatch: 'bg-cyan-300' },
		{ text: 'text-fuchsia-300', swatch: 'bg-fuchsia-300' },
		{ text: 'text-lime-300', swatch: 'bg-lime-300' }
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
