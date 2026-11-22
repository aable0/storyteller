import { describe, expect, it } from 'vitest';
import { checkNewStory, newStoryBody, newStoryErrorField, type NewStoryForm } from './storyForm';

const ok: NewStoryForm = {
	title: 'Çay Ocağındaki Ejderha',
	limitType: 'sentence',
	limitChars: '280',
	visibility: 'full',
	blindWindow: '3'
};

describe('checkNewStory', () => {
	it('accepts a good form', () => {
		expect(checkNewStory(ok)).toEqual({});
	});

	it('needs a title of 1–100 characters, counted like the server', () => {
		expect(checkNewStory({ ...ok, title: '   ' })).toEqual({ title: 'field_required' });
		expect(checkNewStory({ ...ok, title: 'ş'.repeat(100) })).toEqual({});
		expect(checkNewStory({ ...ok, title: 'ş'.repeat(101) })).toEqual({ title: 'invalid_title' });
	});

	it('checks the characters per turn only when that limit is picked', () => {
		const chars = { ...ok, limitType: 'chars' as const };
		expect(checkNewStory({ ...ok, limitChars: 'lots' })).toEqual({});
		expect(checkNewStory({ ...chars, limitChars: '' })).toEqual({ limitChars: 'field_required' });
		for (const bad of ['9', '2001', '12.5', '-20', 'lots']) {
			expect(checkNewStory({ ...chars, limitChars: bad })).toEqual({
				limitChars: 'limit_chars_range'
			});
		}
		expect(checkNewStory({ ...chars, limitChars: ' 10 ' })).toEqual({});
		expect(checkNewStory({ ...chars, limitChars: '2000' })).toEqual({});
	});

	it('checks the visible parts only in blind mode', () => {
		const blind = { ...ok, visibility: 'blind' as const };
		expect(checkNewStory({ ...ok, blindWindow: '0' })).toEqual({});
		expect(checkNewStory({ ...blind, blindWindow: '' })).toEqual({ blindWindow: 'field_required' });
		expect(checkNewStory({ ...blind, blindWindow: '11' })).toEqual({
			blindWindow: 'blind_window_range'
		});
		expect(checkNewStory({ ...blind, blindWindow: '1' })).toEqual({});
	});
});

describe('newStoryBody', () => {
	it('sends the numbers only with the option they belong to', () => {
		expect(newStoryBody(ok)).toEqual({
			title: ok.title,
			limitType: 'sentence',
			visibility: 'full'
		});
		expect(
			newStoryBody({ ...ok, limitType: 'chars', visibility: 'blind', limitChars: ' 50 ' })
		).toEqual({
			title: ok.title,
			limitType: 'chars',
			limitChars: 50,
			visibility: 'blind',
			blindWindow: 3
		});
	});
});

describe('newStoryErrorField', () => {
	it("puts the server's errors under their field", () => {
		expect(newStoryErrorField('invalid_title', ok)).toBe('title');
		expect(newStoryErrorField('invalid_limit', { ...ok, limitType: 'chars' })).toBe('limitChars');
		expect(newStoryErrorField('invalid_limit', ok)).toBeNull();
		expect(newStoryErrorField('network_error', ok)).toBeNull();
	});
});
