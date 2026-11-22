import { describe, expect, it } from 'vitest';
import { timeAgo } from './relativeTime';

const now = new Date('2026-11-22T12:00:00Z').getTime();
const ago = (seconds: number) => new Date(now - seconds * 1000).toISOString();

describe('timeAgo', () => {
	it('picks the largest whole unit', () => {
		expect(timeAgo(ago(20), 'en', now)).toBe('now');
		expect(timeAgo(ago(5 * 60), 'en', now)).toBe('5 minutes ago');
		expect(timeAgo(ago(3 * 3600 + 59 * 60), 'en', now)).toBe('3 hours ago');
		expect(timeAgo(ago(26 * 3600), 'en', now)).toBe('yesterday');
		expect(timeAgo(ago(15 * 24 * 3600), 'en', now)).toBe('2 weeks ago');
		expect(timeAgo(ago(400 * 24 * 3600), 'en', now)).toBe('last year');
	});

	it('speaks Turkish', () => {
		expect(timeAgo(ago(5 * 60), 'tr', now)).toBe('5 dakika önce');
	});

	it("treats a time just ahead of this computer's clock as now", () => {
		expect(timeAgo(ago(-30), 'en', now)).toBe('now');
	});
});
