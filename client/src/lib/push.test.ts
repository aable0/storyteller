import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { disablePush, enablePush, forgetPush, pushState, pushSupport, syncPush } from './push';

const api = vi.hoisted(() => vi.fn());
vi.mock('$lib/api', async (original) => ({ ...(await original<object>()), api }));

// jsdom has no push: a fake browser, with one service worker
// registration and at most one subscription.
const KEY =
	'BKL6MJg7qTTvs6WYai3nHGarBbxybrLlhWUzihiWRyUWeaCp137qY_uopHUNk3lGzipo-xpIWMo3NMJftwMRLus';

function fakeSubscription(endpoint = 'https://push.example/abc') {
	const sub = {
		endpoint,
		toJSON: () => ({ endpoint, keys: { p256dh: 'BNc', auth: 'tBH' } }),
		unsubscribe: vi.fn(async () => {
			browser.subscription = null;
			return true;
		})
	};
	return sub;
}

const browser = {
	permission: 'default' as NotificationPermission,
	requestPermission: vi.fn<() => Promise<NotificationPermission>>(),
	subscription: null as ReturnType<typeof fakeSubscription> | null,
	subscribe: vi.fn(async () => (browser.subscription = fakeSubscription()))
};

function install(userAgent = 'Mozilla/5.0 (X11; Linux x86_64) Chrome/140') {
	const registration = {
		pushManager: {
			getSubscription: async () => browser.subscription,
			subscribe: browser.subscribe
		}
	};
	Object.defineProperty(navigator, 'serviceWorker', {
		configurable: true,
		value: { getRegistration: async () => registration, ready: Promise.resolve(registration) }
	});
	Object.defineProperty(navigator, 'userAgent', { configurable: true, value: userAgent });
	vi.stubGlobal('PushManager', function PushManager() {});
	vi.stubGlobal('Notification', {
		get permission() {
			return browser.permission;
		},
		requestPermission: browser.requestPermission
	});
}

beforeEach(() => {
	api.mockReset();
	browser.permission = 'default';
	browser.subscription = null;
	browser.requestPermission.mockReset();
	browser.subscribe.mockClear();
	localStorage.clear();
	install();
});

afterEach(() => {
	vi.unstubAllGlobals();
	// @ts-expect-error: removing the fake again
	delete navigator.serviceWorker;
	// @ts-expect-error: back to jsdom's own
	delete navigator.userAgent;
});

function grant() {
	browser.requestPermission.mockImplementation(async () => (browser.permission = 'granted'));
}

describe('pushSupport', () => {
	it('is ready with the push APIs', () => {
		expect(pushSupport()).toBe('ready');
	});

	it('is unsupported without them', () => {
		vi.stubGlobal('PushManager', undefined);
		// @ts-expect-error: a browser without it
		delete window.PushManager;
		expect(pushSupport()).toBe('unsupported');
	});

	it('asks iPhones and iPads to install the app first', () => {
		install('Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) Safari/604.1');
		expect(pushSupport()).toBe('needs-install');
		// iPadOS says it's a Mac with a touch screen.
		install('Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Safari/605.1.15');
		Object.defineProperty(navigator, 'maxTouchPoints', { configurable: true, value: 5 });
		expect(pushSupport()).toBe('needs-install');
		Object.defineProperty(navigator, 'maxTouchPoints', { configurable: true, value: 0 });
	});

	it('is ready in the installed app on an iPhone', () => {
		install('Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) Safari/604.1');
		Object.defineProperty(navigator, 'standalone', { configurable: true, value: true });
		expect(pushSupport()).toBe('ready');
		// @ts-expect-error: removing the fake again
		delete navigator.standalone;
	});
});

describe('enablePush', () => {
	it('asks for permission before awaiting anything else (Safari needs the click)', async () => {
		grant();
		api.mockResolvedValue({ ok: false, code: 'push_unavailable', status: 503 });
		const done = enablePush(1);
		// Called synchronously, in the click's own turn.
		expect(browser.requestPermission).toHaveBeenCalled();
		expect(api).not.toHaveBeenCalled();
		await done;
	});

	it('subscribes with the server key and sends the subscription with the language', async () => {
		grant();
		api.mockResolvedValueOnce({ ok: true, data: { publicKey: KEY } });
		api.mockResolvedValueOnce({ ok: true, data: {} });

		expect(await enablePush(1)).toEqual({ state: 'on' });

		expect(api).toHaveBeenNthCalledWith(1, '/api/push/key');
		const [options] = browser.subscribe.mock.calls[0] as unknown as [PushSubscriptionOptionsInit];
		expect(options.userVisibleOnly).toBe(true);
		expect((options.applicationServerKey as Uint8Array).length).toBe(65);
		expect(api).toHaveBeenNthCalledWith(2, '/api/push/subscribe', {
			method: 'POST',
			body: {
				endpoint: 'https://push.example/abc',
				keys: { p256dh: 'BNc', auth: 'tBH' },
				locale: 'en'
			}
		});
		expect(await pushState(1)).toBe('on');
		// Someone else logged in on this device doesn't count as on.
		expect(await pushState(2)).toBe('off');
	});

	it('stops when permission is refused or the prompt is dismissed', async () => {
		browser.requestPermission.mockImplementation(async () => (browser.permission = 'denied'));
		expect(await enablePush(1)).toEqual({ state: 'denied' });
		browser.permission = 'default';
		browser.requestPermission.mockResolvedValue('default');
		expect(await enablePush(1)).toEqual({ state: 'off' });
		expect(api).not.toHaveBeenCalled();
		expect(browser.subscribe).not.toHaveBeenCalled();
	});

	it("reports the server's error, and cancels a subscription it didn't keep", async () => {
		grant();
		api.mockResolvedValueOnce({ ok: false, code: 'push_unavailable', status: 503 });
		expect(await enablePush(1)).toEqual({ state: 'off', code: 'push_unavailable' });

		api.mockResolvedValueOnce({ ok: true, data: { publicKey: KEY } });
		api.mockResolvedValueOnce({ ok: false, code: 'invalid_subscription', status: 400 });
		expect(await enablePush(1)).toEqual({ state: 'off', code: 'invalid_subscription' });
		expect(browser.subscription).toBeNull();
	});

	it('replaces a subscription made with an old key', async () => {
		grant();
		browser.subscription = fakeSubscription('https://push.example/old');
		const old = browser.subscription;
		browser.subscribe.mockRejectedValueOnce(new DOMException('other key', 'InvalidStateError'));
		api.mockResolvedValue({ ok: true, data: { publicKey: KEY } });

		expect(await enablePush(1)).toEqual({ state: 'on' });
		expect(old.unsubscribe).toHaveBeenCalled();
		expect(browser.subscribe).toHaveBeenCalledTimes(2);
	});

	it('reports a browser that refuses to subscribe', async () => {
		grant();
		browser.subscribe.mockRejectedValueOnce(new DOMException('no', 'AbortError'));
		api.mockResolvedValue({ ok: true, data: { publicKey: KEY } });
		expect(await enablePush(1)).toEqual({ state: 'off', code: 'push_subscribe_failed' });
	});

	it("tells Brave users to turn on Brave's push service", async () => {
		grant();
		Object.defineProperty(navigator, 'brave', { configurable: true, value: {} });
		browser.subscribe.mockRejectedValueOnce(
			new DOMException('Registration failed - push service error', 'AbortError')
		);
		api.mockResolvedValue({ ok: true, data: { publicKey: KEY } });
		expect(await enablePush(1)).toEqual({ state: 'off', code: 'push_brave_disabled' });
		// @ts-expect-error: removing the fake again
		delete navigator.brave;
	});
});

describe('turning it off', () => {
	async function enabled() {
		grant();
		api.mockResolvedValue({ ok: true, data: { publicKey: KEY } });
		await enablePush(1);
		api.mockReset();
	}

	it('disablePush tells the server and cancels the subscription', async () => {
		await enabled();
		const sub = browser.subscription!;
		api.mockResolvedValue({ ok: true, data: {} });
		expect(await disablePush()).toBe('off');
		expect(api).toHaveBeenCalledWith('/api/push/unsubscribe', {
			method: 'POST',
			body: { endpoint: 'https://push.example/abc' }
		});
		expect(sub.unsubscribe).toHaveBeenCalled();
		expect(await pushState(1)).toBe('off');
	});

	it('forgetPush (logging out) never throws, even when the server is unreachable', async () => {
		await enabled();
		const sub = browser.subscription!;
		api.mockResolvedValue({ ok: false, code: 'network_error', status: 0 });
		await expect(forgetPush()).resolves.toBeUndefined();
		expect(sub.unsubscribe).toHaveBeenCalled();

		Object.defineProperty(navigator, 'serviceWorker', {
			configurable: true,
			value: { getRegistration: () => Promise.reject(new Error('broken')) }
		});
		await expect(forgetPush()).resolves.toBeUndefined();
	});
});

describe('syncPush', () => {
	it("re-sends this device's subscription with the current language", async () => {
		browser.permission = 'granted';
		browser.subscription = fakeSubscription();
		localStorage.setItem('storyteller-push-owner', '1');
		api.mockResolvedValue({ ok: true, data: {} });

		await syncPush(1);
		expect(api).toHaveBeenCalledWith('/api/push/subscribe', {
			method: 'POST',
			body: expect.objectContaining({ endpoint: 'https://push.example/abc', locale: 'en' })
		});
	});

	it("cancels a subscription someone else turned on, so they don't get this user's", async () => {
		browser.permission = 'granted';
		const sub = fakeSubscription();
		browser.subscription = sub;
		localStorage.setItem('storyteller-push-owner', '1');

		await syncPush(2);
		expect(sub.unsubscribe).toHaveBeenCalled();
		expect(api).not.toHaveBeenCalled();
		expect(localStorage.getItem('storyteller-push-owner')).toBeNull();
	});

	it('does nothing without permission or a subscription', async () => {
		await syncPush(1);
		browser.permission = 'granted';
		await syncPush(1);
		expect(api).not.toHaveBeenCalled();
	});
});
