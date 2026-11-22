import { describe, expect, it } from 'vitest';
import { hasDropCap } from './stories';

// The same cases as TestSplitDropCap in backend/internal/pdf/book_test.go:
// the reader and the PDF must agree on when there's a drop cap.
describe('hasDropCap', () => {
	it.each([
		['Once', true],
		['İstanbul', true],
		['“Hello', true],
		['—Yes', true],
		['A', true],
		['7th', true],
		['...', false],
		['—', false],
		['…and', true],
		['“😀”', false]
	])('%s → %s', (text, expected) => {
		expect(hasDropCap(text)).toBe(expected);
	});
});
