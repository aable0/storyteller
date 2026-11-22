// "5 minutes ago", "yesterday", "3 weeks ago", in the interface language
// (Intl.RelativeTimeFormat), for when a story last changed.

const units: [Intl.RelativeTimeFormatUnit, number][] = [
	['year', 365 * 24 * 3600],
	['month', 30 * 24 * 3600],
	['week', 7 * 24 * 3600],
	['day', 24 * 3600],
	['hour', 3600],
	['minute', 60]
];

/** How long ago `iso` was, from `now`. Under a minute is "now". */
export function timeAgo(iso: string, locale: string, now = Date.now()): string {
	const format = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });
	const seconds = Math.max(0, (now - new Date(iso).getTime()) / 1000);
	for (const [unit, size] of units) {
		if (seconds >= size) return format.format(-Math.floor(seconds / size), unit);
	}
	return format.format(0, 'second');
}
