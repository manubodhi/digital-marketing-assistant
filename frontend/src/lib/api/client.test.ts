import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { APIClient, type AuthData, type WorkspaceSummary } from './client';

function jsonResponse(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': 'application/json' }
	});
}

describe('APIClient', () => {
	const baseUrl = 'http://localhost:8080/api/v1';
	let client: APIClient;

	beforeEach(() => {
		vi.restoreAllMocks();
		client = new APIClient(baseUrl);
	});

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('should auto-refresh on 401 and retry the original request with the new token', async () => {
		client.setToken('expired-token');

		const refreshedAuth: AuthData = {
			accessToken: 'fresh-token',
			user: {
				id: 'user-1',
				email: 'marketer@example.com',
				fullName: 'Marketer',
				isEmailVerified: true,
				totpEnabled: false
			}
		};
		const workspaces: WorkspaceSummary[] = [
			{
				id: 'ws-1',
				name: 'Primary Workspace',
				slug: 'primary',
				role: 'owner',
				createdAt: '2026-01-01T00:00:00Z'
			}
		];

		const onRefreshed = vi.fn();
		const onExpired = vi.fn();
		client.setSessionHandlers(onRefreshed, onExpired);

		const fetchMock = vi
			.fn<typeof fetch>()
			.mockResolvedValueOnce(
				jsonResponse({ success: false, error: { code: 'UNAUTHORIZED', message: 'Expired' } }, 401)
			)
			.mockResolvedValueOnce(jsonResponse({ success: true, data: refreshedAuth }, 200))
			.mockResolvedValueOnce(jsonResponse({ success: true, data: workspaces }, 200));

		vi.stubGlobal('fetch', fetchMock);

		const result = await client.listWorkspaces();

		expect(result).toEqual(workspaces);
		expect(client.getToken()).toBe('fresh-token');
		expect(onRefreshed).toHaveBeenCalledTimes(1);
		expect(onRefreshed).toHaveBeenCalledWith(refreshedAuth);
		expect(onExpired).not.toHaveBeenCalled();

		expect(fetchMock).toHaveBeenCalledTimes(3);
		expect(fetchMock.mock.calls[0][0]).toBe(`${baseUrl}/workspaces`);
		expect((fetchMock.mock.calls[0][1]?.headers as Record<string, string>)['Authorization']).toBe(
			'Bearer expired-token'
		);
		expect(fetchMock.mock.calls[1][0]).toBe(`${baseUrl}/auth/refresh`);
		expect(fetchMock.mock.calls[2][0]).toBe(`${baseUrl}/workspaces`);
		expect((fetchMock.mock.calls[2][1]?.headers as Record<string, string>)['Authorization']).toBe(
			'Bearer fresh-token'
		);
	});

	it('should invoke onSessionExpired when 401 refresh fails', async () => {
		client.setToken('expired-token');

		const onRefreshed = vi.fn();
		const onExpired = vi.fn();
		client.setSessionHandlers(onRefreshed, onExpired);

		const fetchMock = vi
			.fn<typeof fetch>()
			.mockResolvedValueOnce(
				jsonResponse({ success: false, error: { code: 'UNAUTHORIZED', message: 'Expired' } }, 401)
			)
			.mockResolvedValueOnce(
				jsonResponse(
					{ success: false, error: { code: 'UNAUTHORIZED', message: 'Invalid refresh token' } },
					401
				)
			);

		vi.stubGlobal('fetch', fetchMock);

		await expect(client.listWorkspaces()).rejects.toThrow('Expired');
		expect(client.getToken()).toBeNull();
		expect(onRefreshed).not.toHaveBeenCalled();
		expect(onExpired).toHaveBeenCalledTimes(1);
	});

	it('should serialize refresh calls with navigator.locks and skip duplicate /auth/refresh after syncExternalSession', async () => {
		const tabA = new APIClient(baseUrl);
		const tabB = new APIClient(baseUrl);

		tabA.setToken('old-token');
		tabB.setToken('old-token');

		const rotatedAuth: AuthData = {
			accessToken: 'rotated-token',
			user: {
				id: 'user-1',
				email: 'marketer@example.com',
				fullName: 'Marketer',
				isEmailVerified: true,
				totpEnabled: false
			}
		};

		// Simulate Tab A broadcasting SESSION_SYNC to Tab B as soon as Tab A refreshes
		tabA.setSessionHandlers(
			(data) => tabB.syncExternalSession(data),
			() => {}
		);

		// Async mutex simulating browser navigator.locks.request('dma_auth_refresh', cb)
		let lockTail: Promise<void> = Promise.resolve();
		const events: string[] = [];

		const locksMock = {
			request: vi.fn(async (name: string, callback: () => Promise<AuthData | null>) => {
				expect(name).toBe('dma_auth_refresh');
				let release!: () => void;
				const prev = lockTail;
				lockTail = new Promise<void>((res) => {
					release = res;
				});
				await prev;
				events.push('lock:acquired');
				try {
					return await callback();
				} finally {
					events.push('lock:released');
					release();
				}
			})
		};

		vi.stubGlobal('navigator', { locks: locksMock });

		const fetchMock = vi.fn<typeof fetch>().mockImplementation(async () => {
			events.push('fetch:/auth/refresh');
			// Yield a tick to verify Tab B is blocked waiting for lock until Tab A completes
			await Promise.resolve();
			return jsonResponse({ success: true, data: rotatedAuth }, 200);
		});
		vi.stubGlobal('fetch', fetchMock);

		const [resA, resB] = await Promise.all([
			tabA.tryRefreshOnce('old-token'),
			tabB.tryRefreshOnce('old-token')
		]);

		expect(locksMock.request).toHaveBeenCalledTimes(2);
		// Strictly serialized: Tab A acquires & releases before Tab B acquires
		expect(events).toEqual([
			'lock:acquired',
			'fetch:/auth/refresh',
			'lock:released',
			'lock:acquired',
			'lock:released'
		]);
		// Only ONE /auth/refresh HTTP request was sent across both tabs!
		expect(fetchMock).toHaveBeenCalledTimes(1);
		expect(resA).toEqual(rotatedAuth);
		expect(resB).toEqual(rotatedAuth);
		expect(tabA.getToken()).toBe('rotated-token');
		expect(tabB.getToken()).toBe('rotated-token');
	});

	it('should retry a 401 request without calling /auth/refresh if syncExternalSession rotated the token in-flight', async () => {
		client.setToken('stale-token');

		const rotatedAuth: AuthData = {
			accessToken: 'newer-token',
			user: {
				id: 'user-1',
				email: 'marketer@example.com',
				fullName: 'Marketer',
				isEmailVerified: true,
				totpEnabled: false
			}
		};
		const workspaces: WorkspaceSummary[] = [
			{
				id: 'ws-2',
				name: 'Agency Workspace',
				slug: 'agency',
				role: 'admin',
				createdAt: '2026-01-02T00:00:00Z'
			}
		];

		const fetchMock = vi.fn<typeof fetch>(async (url, init) => {
			const authHeader = (init?.headers as Record<string, string>)['Authorization'];
			if (url === `${baseUrl}/workspaces` && authHeader === 'Bearer stale-token') {
				// Simulate BroadcastChannel SESSION_SYNC arriving while this request was in flight
				client.syncExternalSession(rotatedAuth);
				return jsonResponse(
					{ success: false, error: { code: 'UNAUTHORIZED', message: 'Token expired' } },
					401
				);
			}
			if (url === `${baseUrl}/workspaces` && authHeader === 'Bearer newer-token') {
				return jsonResponse({ success: true, data: workspaces }, 200);
			}
			throw new Error(`Unexpected fetch to ${String(url)}`);
		});
		vi.stubGlobal('fetch', fetchMock);

		const result = await client.listWorkspaces();

		expect(result).toEqual(workspaces);
		expect(fetchMock).toHaveBeenCalledTimes(2);
		expect(fetchMock.mock.calls.some(([url]) => url === `${baseUrl}/auth/refresh`)).toBe(false);
	});

	it('should omit Content-Type header when uploading Brand Kit logo via FormData', async () => {
		client.setToken('active-token');
		const wsId = 'ws-brand-1';
		const uploadedUrl = 'http://localhost:8080/uploads/workspaces/ws-brand-1/brand-kit/logo.png';

		const fetchMock = vi
			.fn<typeof fetch>()
			.mockResolvedValueOnce(jsonResponse({ success: true, data: { logoUrl: uploadedUrl } }, 200));
		vi.stubGlobal('fetch', fetchMock);

		const file = new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], 'logo.png', {
			type: 'image/png'
		});

		const res = await client.uploadBrandKitLogo(wsId, file);

		expect(res).toEqual({ logoUrl: uploadedUrl });
		expect(fetchMock).toHaveBeenCalledTimes(1);
		expect(fetchMock.mock.calls[0][0]).toBe(`${baseUrl}/workspaces/${wsId}/brand-kit/logo`);
		const init = fetchMock.mock.calls[0][1];
		const headers = init?.headers as Record<string, string>;
		expect(headers['Content-Type']).toBeUndefined();
		expect(headers['X-Workspace-ID']).toBe(wsId);
		expect(headers['Authorization']).toBe('Bearer active-token');
		expect(init?.body).toBeInstanceOf(FormData);
	});
});
