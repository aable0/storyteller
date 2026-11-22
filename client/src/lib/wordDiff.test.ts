import { describe, expect, it } from 'vitest';
import { wordDiff } from './wordDiff';

describe('wordDiff', () => {
	it('marks added words, keeping a word whose punctuation changed', () => {
		expect(wordDiff('Bring me tea.', 'Bring me tea, please.')).toEqual([
			{ kind: 'same', text: 'Bring me tea' },
			{ kind: 'added', text: ', please' },
			{ kind: 'same', text: '.' }
		]);
	});

	it('marks a replaced word in the middle, keeping the rest', () => {
		expect(wordDiff('Nobody came for weeks.', 'Not a single guest came for weeks.')).toEqual([
			{ kind: 'removed', text: 'Nobody ' },
			{ kind: 'added', text: 'Not a single guest ' },
			{ kind: 'same', text: 'came for weeks.' }
		]);
	});

	it('gives the new text back when the removed parts are left out', () => {
		const before = 'Çay ocağında\nbir ejderha vardı.';
		const after = 'Çay ocağında\nkocaman bir ejderha  vardı!';
		const parts = wordDiff(before, after);
		const kept = (kind: string) =>
			parts
				.filter((p) => p.kind !== kind)
				.map((p) => p.text)
				.join('');
		expect(kept('removed')).toBe(after);
	});

	it('keeps a removed word apart from the word before it', () => {
		expect(wordDiff('turn fourteen from curl.', 'turn fourteen, edited.')).toEqual([
			{ kind: 'same', text: 'turn fourteen' },
			{ kind: 'removed', text: ' from curl' },
			{ kind: 'added', text: ', edited' },
			{ kind: 'same', text: '.' }
		]);
	});

	it('handles an empty side', () => {
		expect(wordDiff('', 'Once')).toEqual([{ kind: 'added', text: 'Once' }]);
		expect(wordDiff('Once', '')).toEqual([{ kind: 'removed', text: 'Once' }]);
		expect(wordDiff('Same', 'Same')).toEqual([{ kind: 'same', text: 'Same' }]);
	});
});
