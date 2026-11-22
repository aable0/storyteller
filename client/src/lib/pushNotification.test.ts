import { describe, expect, it } from 'vitest';
import { buildNotification, isAppPath, readPushData } from './pushNotification';

const turn = (kind: string, extra: object = {}) => ({
	kind,
	storyId: 7,
	title: 'Dragons',
	locale: 'en',
	...extra
});

describe('buildNotification', () => {
	it('words "your turn" with the story as the title, and opens the story', () => {
		const n = buildNotification(turn('your_turn'));
		expect(n.title).toBe('Dragons');
		expect(n.options.body).toBe("It's your turn to write.");
		expect(n.options.data).toEqual({ url: '/stories/7' });
		expect(n.options.tag).toBe('turn-7');
		expect(n.options.renotify).toBe(true);
		expect(n.options.icon).toBe('/icons/icon-192.png');
		expect(n.options.badge).toBe('/icons/badge-96.png');
	});

	it("uses the device's language from the message", () => {
		const n = buildNotification(turn('turn_passed', { name: 'cem', locale: 'tr' }));
		expect(n.options.body).toBe('Bir tur atlandı. Sıra artık cem kullanıcısında.');
		expect(n.options.lang).toBe('tr');
	});

	it('names the writer or requester', () => {
		expect(buildNotification(turn('turn_written', { name: 'bob' })).options.body).toBe(
			'bob wrote their turn.'
		);
		expect(buildNotification(turn('edit_requested', { name: 'bob' })).options.body).toBe(
			'bob wants to edit one of their parts.'
		);
	});

	it('keeps edit news apart from turn news', () => {
		for (const kind of ['edit_requested', 'edit_approved', 'edit_rejected']) {
			expect(buildNotification(turn(kind)).options.tag).toBe('edit-7');
		}
		expect(buildNotification(turn('edit_rejected')).options.body).toBe(
			'The host rejected your edit.'
		);
	});

	it('opens a finished story in the library', () => {
		const n = buildNotification(turn('story_finished'));
		expect(n.options.body).toBe('The story is finished. Read it in the library.');
		expect(n.options.data).toEqual({ url: '/library/7' });
	});

	it('words the test notification and opens Settings', () => {
		const n = buildNotification({ kind: 'test', locale: 'tr' });
		expect(n.title).toBe('StoryTeller');
		expect(n.options.body).toBe('Bildirimler bu cihazda çalışıyor.');
		expect(n.options.data).toEqual({ url: '/settings' });
	});

	it('still shows something for a message it does not understand', () => {
		for (const data of [undefined, null, 'text', { kind: 'your_turn' }, { storyId: -1 }]) {
			const n = buildNotification(data);
			expect(n.title).toBe('StoryTeller');
			expect(n.options.body).toBe("There's news in one of your stories.");
			expect(n.options.data).toEqual({ url: '/' });
		}
		// A new kind for a known story opens that story.
		const n = buildNotification(turn('something_new'));
		expect(n.options.body).toBe("There's news in one of your stories.");
		expect(n.options.data).toEqual({ url: '/stories/7' });
	});

	it('falls back to English for an unknown language', () => {
		expect(buildNotification(turn('your_turn', { locale: 'de' })).options.body).toBe(
			"It's your turn to write."
		);
	});
});

describe('readPushData', () => {
	it('reads JSON, and gives undefined for anything else', () => {
		expect(readPushData({ json: () => ({ kind: 'test' }) })).toEqual({ kind: 'test' });
		expect(
			readPushData({
				json: () => {
					throw new SyntaxError('not JSON');
				}
			})
		).toBeUndefined();
		expect(readPushData(null)).toBeUndefined();
	});
});

describe('isAppPath', () => {
	it('accepts paths inside the app only', () => {
		for (const ok of ['/', '/stories/7', '/library/7?x=1']) expect(isAppPath(ok)).toBe(true);
		for (const bad of [
			'//evil.example/x',
			'/\\evil.example',
			'https://evil.example',
			'stories/7',
			'',
			undefined,
			7
		]) {
			expect(isAppPath(bad)).toBe(false);
		}
	});
});
