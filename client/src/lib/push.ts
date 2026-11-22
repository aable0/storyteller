// Push notifications on this device (Settings → "Notifications on this
// device"). A browser subscribes at its push service (Google, Mozilla,
// Apple) with the server's public key, and the server stores the
// subscription with the app's language here (see docs/api.md, "Push
// notifications"). The service worker shows what arrives.
//
// The device remembers which user turned it on (OWNER_KEY), so that if
// someone else logs in on it later, they don't get the first person's
// notifications: `syncPush` drops a subscription that isn't theirs.
import { api } from '$lib/api';
import { getLocale } from '$lib/paraglide/runtime';

/**
 * - `ready`: this browser can do push.
 * - `needs-install`: an iPhone or iPad outside the installed app. iOS
 *   only allows push in an app added to the home screen.
 * - `unsupported`: no push in this browser.
 */
export type PushSupport = 'ready' | 'needs-install' | 'unsupported';

/** Whether notifications are on for this device (`denied`: the browser blocks them). */
export type PushState = 'on' | 'off' | 'denied';

const OWNER_KEY = 'storyteller-push-owner';

/** How long to wait for the service worker before giving up. */
const WORKER_TIMEOUT_MS = 10_000;

function isIos(): boolean {
	const ua = navigator.userAgent;
	// iPadOS says it's a Mac; its touch screen gives it away.
	return /iPhone|iPad|iPod/.test(ua) || (ua.includes('Macintosh') && navigator.maxTouchPoints > 1);
}

function isBrave(): boolean {
	return 'brave' in navigator;
}

function isInstalled(): boolean {
	return (
		window.matchMedia?.('(display-mode: standalone)').matches === true ||
		(navigator as Navigator & { standalone?: boolean }).standalone === true
	);
}

export function pushSupport(): PushSupport {
	if (isIos() && !isInstalled()) return 'needs-install';
	const ok = 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;
	return ok ? 'ready' : 'unsupported';
}

/** Whether notifications are on here, for this user. */
export async function pushState(userId: number): Promise<PushState> {
	if (Notification.permission === 'denied') return 'denied';
	const sub = await currentSubscription();
	return sub && Notification.permission === 'granted' && owner() === String(userId) ? 'on' : 'off';
}

export interface PushChange {
	state: PushState;
	/** An error code for `errorMessage`, when it didn't work. */
	code?: string;
}

/**
 * Turns notifications on for this device: asks for permission,
 * subscribes, and sends the subscription to the server.
 *
 * Must be called straight from a click: asking for permission is the
 * first thing it does, because Safari only shows the prompt while it
 * still counts as the user's action (nothing awaited before it).
 */
export async function enablePush(userId: number): Promise<PushChange> {
	const permission = await Notification.requestPermission();
	if (permission === 'denied') return { state: 'denied' };
	if (permission !== 'granted') return { state: 'off' }; // the prompt was dismissed

	const key = await api<{ publicKey: string }>('/api/push/key');
	if (!key.ok) return { state: 'off', code: key.code };

	let sub: PushSubscription;
	try {
		sub = await subscribe(key.data.publicKey);
	} catch {
		// Brave doesn't reach Google's push service (which it, like
		// Chrome, relies on) until the user turns that on, so say how.
		return { state: 'off', code: isBrave() ? 'push_brave_disabled' : 'push_subscribe_failed' };
	}
	const saved = await sendSubscription(sub);
	if (!saved.ok) {
		await sub.unsubscribe().catch(() => {});
		return { state: 'off', code: saved.code };
	}
	setOwner(String(userId));
	return { state: 'on' };
}

/**
 * Turns notifications off for this device. The browser's subscription
 * is cancelled even if the server can't be reached: its endpoint then
 * stops working, and the server deletes it the next time it tries.
 */
export async function disablePush(): Promise<PushState> {
	await forgetPush();
	return Notification.permission === 'denied' ? 'denied' : 'off';
}

/**
 * Logging out: this device stops notifying the account. Never throws,
 * so logging out always goes on. Call it while still logged in.
 */
export async function forgetPush(): Promise<void> {
	try {
		const sub = await currentSubscription();
		if (sub) {
			await api('/api/push/unsubscribe', { method: 'POST', body: { endpoint: sub.endpoint } });
			await sub.unsubscribe();
		}
	} catch {
		// Nothing to do: the subscription may already be gone.
	}
	setOwner(null);
}

/**
 * On every app load: re-sends this device's subscription, so the server
 * has its current language (switching language reloads the page) and
 * keys. A subscription some other user turned on is cancelled instead.
 */
export async function syncPush(userId: number): Promise<void> {
	try {
		if (pushSupport() !== 'ready' || Notification.permission !== 'granted') return;
		const sub = await currentSubscription();
		if (!sub) return;
		if (owner() !== String(userId)) {
			await sub.unsubscribe();
			setOwner(null);
			return;
		}
		await sendSubscription(sub);
	} catch {
		// Best effort: the next load tries again.
	}
}

/** Sends a test notification to the user's devices. */
export function testPush() {
	return api<{ sent: number; gone: number; failed: number }>('/api/push/test', {
		method: 'POST'
	});
}

async function currentSubscription(): Promise<PushSubscription | null> {
	const registration = await navigator.serviceWorker.getRegistration();
	return (await registration?.pushManager.getSubscription()) ?? null;
}

/**
 * Subscribes at the browser's push service. If the browser still holds
 * a subscription made with another key (the server's keys changed), it
 * is replaced.
 */
async function subscribe(publicKey: string): Promise<PushSubscription> {
	const registration = await workerReady();
	const options = { userVisibleOnly: true, applicationServerKey: base64UrlToBytes(publicKey) };
	try {
		return await registration.pushManager.subscribe(options);
	} catch (error) {
		const old = await registration.pushManager.getSubscription();
		if (!old) throw error;
		await old.unsubscribe();
		return registration.pushManager.subscribe(options);
	}
}

function sendSubscription(sub: PushSubscription) {
	const { endpoint, keys } = sub.toJSON();
	return api('/api/push/subscribe', {
		method: 'POST',
		body: { endpoint, keys, locale: getLocale() }
	});
}

/** The active service worker (SvelteKit registers it on load). */
function workerReady(): Promise<ServiceWorkerRegistration> {
	return Promise.race([
		navigator.serviceWorker.ready,
		new Promise<never>((_, reject) =>
			setTimeout(() => reject(new Error('no service worker')), WORKER_TIMEOUT_MS)
		)
	]);
}

function base64UrlToBytes(value: string): Uint8Array<ArrayBuffer> {
	const base64 = value.replace(/-/g, '+').replace(/_/g, '/');
	const binary = atob(base64 + '='.repeat((4 - (base64.length % 4)) % 4));
	return Uint8Array.from(binary, (c) => c.charCodeAt(0));
}

function owner(): string | null {
	try {
		return localStorage.getItem(OWNER_KEY);
	} catch {
		return null;
	}
}

function setOwner(userId: string | null) {
	try {
		if (userId === null) localStorage.removeItem(OWNER_KEY);
		else localStorage.setItem(OWNER_KEY, userId);
	} catch {
		// Storage is blocked: syncPush then treats the device as not ours,
		// which errs on the side of fewer notifications.
	}
}
