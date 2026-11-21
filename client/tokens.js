// The design tokens: the app's colours, in one place. tailwind.config.ts
// turns them into classes (`bg-canvas`, `text-muted`, `border-field`…),
// and scripts/check-contrast.js checks them against WCAG AA, so the
// numbers can't drift apart. The rules for using them are in
// docs/ui-guide.md. The app is dark only (see docs/decisions.md).

export const colors = {
	/** The page background. */
	canvas: '#141312',
	/** Things above the page: the writing bar, sheets, menus. */
	raised: '#1D1B1A',
	/** Hover/pressed background. Only `ink` text goes on it (muted text would be 4.4:1). */
	hover: '#262422',
	/** Dividers. Decoration only: too faint to be the only edge of a control. */
	line: '#2E2B29',
	/** Edges of inputs and outline buttons (WCAG asks 3:1 for control edges). */
	field: '#77706A',
	/** Main text, and the primary button's fill. */
	ink: '#E6E1D6',
	/** Secondary text (metadata, hints), on `canvas` or `raised` only. */
	muted: '#8E8880',
	/** Sage: your turn, the focus ring, the current page in the navigation. */
	accent: '#9DB58A',
	/** Errors and destructive actions (end, remove). */
	danger: '#F08A80',
	/** Soft warnings: "this may be out of date", "more than one sentence". */
	warning: '#E2B65E'
};

/** Text on a filled `accent`, `danger` or `warning` background, or on the primary (`ink`) button. */
export const onFill = colors.canvas;

/**
 * "Show who wrote what": one colour per author, in byline order (see
 * src/lib/authorColours.ts). Light shades, apart from the accent and the
 * danger red, so no author's text looks like a warning.
 */
export const authorColors = [
	'#8FB8F2', // blue
	'#8FD1A8', // mint
	'#C3A8F0', // violet
	'#E3C46F', // gold
	'#EBA3C7', // pink
	'#7FCFD8', // cyan
	'#F2B48C', // peach
	'#C2D67A' // lime
];
