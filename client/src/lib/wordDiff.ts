// What an edit changes, word by word, so the host can spot a small
// change (an added ", please") instead of comparing two long texts.
// Shown as <del>/<ins> in the edit requests.

export interface DiffPart {
	/** `same` text is in both; `removed` only in the old, `added` only in the new. */
	kind: 'same' | 'removed' | 'added';
	text: string;
}

// Words and punctuation marks, each with the spaces after it, so
// joining the parts gives the texts back exactly (line breaks
// included). Punctuation is its own token: "tea." → "tea, please."
// then only changes the "." instead of the whole word.
function tokens(text: string): string[] {
	return text.match(/[\p{L}\p{N}\p{M}'’-]+\s*|[^\p{L}\p{N}\p{M}\s]\s*|\s+/gu) ?? [];
}

// Above this many tokens on both sides the table would get big
// (a story part is at most 2000 characters), so the whole text is
// shown as replaced instead.
const MAX_CELLS = 250_000;

/**
 * The difference between `before` and `after`: the longest run of
 * shared words stays `same`, the rest is `removed` or `added`.
 * Neighbouring parts of the same kind are merged.
 */
export function wordDiff(before: string, after: string): DiffPart[] {
	const a = tokens(before);
	const b = tokens(after);
	const parts: DiffPart[] = [];
	const push = (kind: DiffPart['kind'], text: string) => {
		const last = parts[parts.length - 1];
		if (last?.kind === kind) last.text += text;
		else parts.push({ kind, text });
	};

	if ((a.length + 1) * (b.length + 1) > MAX_CELLS) {
		if (before) push('removed', before);
		if (after) push('added', after);
		return parts;
	}

	// lcs[i][j]: the longest common run of a[i..] and b[j..]. Words are
	// compared without their trailing space, so "end" and "end " match.
	const same = (i: number, j: number) => a[i].trimEnd() === b[j].trimEnd();
	const lcs = Array.from({ length: a.length + 1 }, () => new Array<number>(b.length + 1).fill(0));
	for (let i = a.length - 1; i >= 0; i--) {
		for (let j = b.length - 1; j >= 0; j--) {
			lcs[i][j] = same(i, j) ? lcs[i + 1][j + 1] + 1 : Math.max(lcs[i + 1][j], lcs[i][j + 1]);
		}
	}

	// The space a shared word had in the old text but not in the new one
	// ("fourteen from" → "fourteen, edited"): it goes in front of the
	// removed words, so they don't run into the word before them.
	let oldSpace = '';
	const remove = (token: string) => {
		push('removed', oldSpace + token);
		oldSpace = '';
	};

	let i = 0;
	let j = 0;
	while (i < a.length && j < b.length) {
		if (same(i, j)) {
			// The new text's spacing wins.
			push('same', b[j]);
			oldSpace = b[j].trimEnd() === b[j] ? a[i].slice(a[i].trimEnd().length) : '';
			i++;
			j++;
		} else if (lcs[i + 1][j] >= lcs[i][j + 1]) {
			remove(a[i++]);
		} else {
			push('added', b[j++]);
			oldSpace = '';
		}
	}
	while (i < a.length) remove(a[i++]);
	while (j < b.length) push('added', b[j++]);
	return parts;
}
