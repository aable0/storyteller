// Checks that the design tokens (tokens.js) keep WCAG AA contrast in
// every combination the UI uses. Run by `npm run lint`.
//
// Text needs 4.5:1. Edges of controls and the focus ring need 3:1
// (WCAG 1.4.11). A new token, or a new combination (e.g. a coloured
// text on a new background), belongs in the lists below, so a colour
// change that breaks readability fails here instead of on someone's
// phone. The pairs that are deliberately not allowed are documented in
// tokens.js and docs/ui-guide.md (e.g. muted text on `hover`).

import { readFileSync } from 'node:fs';
import twColors from 'tailwindcss/colors.js';
import { authorColors, colors, onFill } from '../tokens.js';

const TEXT = 4.5;
const NON_TEXT = 3;

// WCAG 2.x relative luminance and contrast ratio.
function luminance(hex) {
	const [r, g, b] = [1, 3, 5].map((i) => {
		const v = parseInt(hex.slice(i, i + 2), 16) / 255;
		return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
	});
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
function contrast(a, b) {
	const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
	return (hi + 0.05) / (lo + 0.05);
}

/** [what, foreground, background, minimum] */
const pairs = [];
const surfaces = { canvas: colors.canvas, raised: colors.raised };

// Text tokens on the two surfaces.
for (const name of ['ink', 'muted', 'accent', 'danger', 'warning']) {
	for (const [bg, hex] of Object.entries(surfaces)) {
		pairs.push([`${name} on ${bg}`, colors[name], hex, TEXT]);
	}
}
// Hovered rows and buttons: everything but muted.
for (const name of ['ink', 'accent', 'danger', 'warning']) {
	pairs.push([`${name} on hover`, colors[name], colors.hover, TEXT]);
}
// Filled buttons and badges.
for (const name of ['ink', 'accent', 'danger', 'warning']) {
	pairs.push([`text on a filled ${name}`, onFill, colors[name], TEXT]);
}
// Control edges and the focus ring.
for (const [bg, hex] of Object.entries(surfaces)) {
	pairs.push([`field edge on ${bg}`, colors.field, hex, NON_TEXT]);
	pairs.push([`focus ring on ${bg}`, colors.accent, hex, NON_TEXT]);
	// The danger-outline button's edge, and the newest part's underline.
	pairs.push([`danger edge on ${bg}`, colors.danger, hex, NON_TEXT]);
	pairs.push([`accent underline on ${bg}`, colors.accent, hex, NON_TEXT]);
}
// The Switch: off is a field-coloured track with a muted knob, on a
// sage track with a canvas knob.
for (const [bg, hex] of Object.entries(surfaces)) {
	pairs.push([`switch track (off) on ${bg}`, colors.field, hex, NON_TEXT]);
	pairs.push([`switch knob (off) on ${bg}`, colors.muted, hex, NON_TEXT]);
	pairs.push([`switch track (on) on ${bg}`, colors.accent, hex, NON_TEXT]);
}
pairs.push(['switch knob (on) on the sage track', colors.canvas, colors.accent, NON_TEXT]);

// Author colours ("dark" palette) on the surfaces they appear on: the
// story text (canvas), and the edit list and legend inside the Story
// info panel (raised).
const authorBackgrounds = surfaces;
authorColors.forEach((hex, i) => {
	for (const [bg, bgHex] of Object.entries(authorBackgrounds)) {
		pairs.push([`author ${i + 1} on ${bg}`, hex, bgHex, TEXT]);
	}
});

// The reader's "paper" palette is written as Tailwind classes in
// authorColours.ts; read them from there so the check follows the code.
const source = readFileSync('src/lib/authorColours.ts', 'utf8');
const paperBlock = source.match(/paper:\s*\[([\s\S]*?)\]/)?.[1] ?? '';
const paperShades = [...paperBlock.matchAll(/text-([a-z]+)-(\d+)/g)];
if (paperShades.length === 0) {
	console.error('check-contrast: found no paper colours in src/lib/authorColours.ts');
	process.exit(1);
}
// The reader's own text on the paper: the story, the byline and date,
// "(edited)", "The End", and the drop cap (large text would only need
// 3:1, but it passes 4.5:1 too).
for (const shade of ['900', '600', '500']) {
	pairs.push([`paper stone-${shade} on amber-50`, twColors.stone[shade], twColors.amber[50], TEXT]);
}
pairs.push(['paper drop cap amber-900 on amber-50', twColors.amber[900], twColors.amber[50], TEXT]);
for (const [, hue, shade] of paperShades) {
	pairs.push([`paper ${hue}-${shade} on amber-50`, twColors[hue][shade], twColors.amber[50], TEXT]);
}

let failures = 0;
for (const [what, fg, bg, min] of pairs) {
	const ratio = contrast(fg, bg);
	if (ratio < min) {
		console.error(`${what}: ${ratio.toFixed(2)}:1, needs ${min}:1 (${fg} on ${bg})`);
		failures++;
	}
}
if (failures > 0) {
	console.error(`\n${failures} colour pair(s) below WCAG AA. See tokens.js.`);
	process.exit(1);
}
console.log(`Contrast OK: ${pairs.length} colour pairs meet WCAG AA.`);
