import { render, screen, waitFor } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { setUser } from '$lib/session.svelte';
import Page from './+page.svelte';

const api = vi.hoisted(() => vi.fn());
vi.mock('$lib/api', async (original) => ({ ...(await original<object>()), api }));

// The browser side is tested in $lib/push.test.ts; here it's a stand-in.
const push = vi.hoisted(() => ({
	pushSupport: vi.fn(),
	pushState: vi.fn(),
	enablePush: vi.fn(),
	disablePush: vi.fn(),
	testPush: vi.fn()
}));
vi.mock('$lib/push', () => push);

beforeEach(() => {
	api.mockReset();
	Object.values(push).forEach((fn) => fn.mockReset());
	setUser({ id: 4, username: 'alice', email: 'alice@example.com' });
	push.pushSupport.mockReturnValue('ready');
	push.pushState.mockResolvedValue('off');
	api.mockResolvedValue({ ok: true, data: { publicKey: 'BK' } });
});

async function theSwitch() {
	const sw = screen.getByRole('switch', { name: 'Notifications on this device' });
	await waitFor(() => expect(sw).toBeEnabled());
	return sw;
}

describe('Settings', () => {
	it('turns notifications on, then sends a test', async () => {
		const user = userEvent.setup();
		push.enablePush.mockResolvedValue({ state: 'on' });
		push.testPush.mockResolvedValue({ ok: true, data: { sent: 1, gone: 0, failed: 0 } });
		render(Page);

		const sw = await theSwitch();
		expect(sw).toHaveAttribute('aria-checked', 'false');
		expect(screen.queryByRole('button', { name: 'Send a test notification' })).toBeNull();

		await user.click(sw);
		expect(push.enablePush).toHaveBeenCalledWith(4);
		await waitFor(() => expect(sw).toHaveAttribute('aria-checked', 'true'));

		await user.click(screen.getByRole('button', { name: 'Send a test notification' }));
		expect(await screen.findByRole('status')).toHaveTextContent('Sent.');
	});

	it('says when the test reached no device', async () => {
		const user = userEvent.setup();
		push.pushState.mockResolvedValue('on');
		push.testPush.mockResolvedValue({ ok: true, data: { sent: 0, gone: 1, failed: 0 } });
		render(Page);
		await theSwitch();
		await user.click(screen.getByRole('button', { name: 'Send a test notification' }));
		expect(await screen.findByRole('alert')).toHaveTextContent("couldn't be delivered");
	});

	it('turns notifications off', async () => {
		const user = userEvent.setup();
		push.pushState.mockResolvedValue('on');
		push.disablePush.mockResolvedValue('off');
		render(Page);
		const sw = await theSwitch();
		await waitFor(() => expect(sw).toHaveAttribute('aria-checked', 'true'));

		await user.click(sw);
		expect(push.disablePush).toHaveBeenCalled();
		await waitFor(() => expect(sw).toHaveAttribute('aria-checked', 'false'));
	});

	it('shows why turning it on failed', async () => {
		const user = userEvent.setup();
		push.enablePush.mockResolvedValue({ state: 'off', code: 'push_subscribe_failed' });
		render(Page);
		await user.click(await theSwitch());
		expect(await screen.findByRole('alert')).toHaveTextContent("This browser couldn't turn");
	});

	it('explains a blocked permission, with the switch disabled', async () => {
		push.pushState.mockResolvedValue('denied');
		render(Page);
		expect(await screen.findByText(/Notifications are blocked for this site/)).toBeInTheDocument();
		expect(screen.getByRole('switch')).toBeDisabled();
	});

	it('says when the server has no push keys', async () => {
		api.mockResolvedValue({ ok: false, code: 'push_unavailable', status: 503 });
		render(Page);
		expect(await screen.findByText(/aren't set up on this server/)).toBeInTheDocument();
		expect(screen.getByRole('switch')).toBeDisabled();
	});

	it("still lets a device that's on turn off when the server has no keys", async () => {
		api.mockResolvedValue({ ok: false, code: 'push_unavailable', status: 503 });
		push.pushState.mockResolvedValue('on');
		render(Page);
		const sw = await theSwitch();
		expect(sw).toHaveAttribute('aria-checked', 'true');
	});

	it("shows the switch as off when the browser can't say", async () => {
		push.pushState.mockRejectedValue(new Error('broken service worker'));
		render(Page);
		const sw = await theSwitch();
		expect(sw).toHaveAttribute('aria-checked', 'false');
	});

	it('tells iPhone users to install the app first', () => {
		push.pushSupport.mockReturnValue('needs-install');
		render(Page);
		expect(screen.getByText(/Add to Home Screen/)).toBeInTheDocument();
		expect(screen.queryByRole('switch')).toBeNull();
	});

	it('says when the browser has no push', () => {
		push.pushSupport.mockReturnValue('unsupported');
		render(Page);
		expect(screen.getByText(/This browser can't show notifications/)).toBeInTheDocument();
		expect(screen.queryByRole('switch')).toBeNull();
	});
});
