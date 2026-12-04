import { describe, it, expect, beforeEach, vi } from 'vitest';
import { ConnectionsStore } from './connections.svelte';
import { apiClient, type SocialAccountDTO } from '$lib/api/client';

describe('ConnectionsStore (Svelte 5 Runes)', () => {
	let store: ConnectionsStore;
	const wsId = 'ws-conn-1111';

	beforeEach(() => {
		vi.restoreAllMocks();
		store = new ConnectionsStore();
	});

	it('should load connections and compute expiringAlertCount', async () => {
		const accounts: SocialAccountDTO[] = [
			{
				id: 'conn-1',
				workspaceId: wsId,
				platform: 'instagram',
				accountId: 'ig-1',
				accountName: '@solaris',
				healthStatus: 'expiring_soon',
				daysUntilExpiry: 3,
				connectedAt: '2026-12-01T10:00:00Z'
			},
			{
				id: 'conn-2',
				workspaceId: wsId,
				platform: 'meta',
				accountId: 'page-1',
				accountName: 'Solaris Tea Page',
				healthStatus: 'healthy',
				daysUntilExpiry: 55,
				connectedAt: '2026-12-01T10:00:00Z'
			}
		];

		vi.spyOn(apiClient, 'listConnections').mockResolvedValueOnce(accounts);

		await store.loadConnections(wsId);
		expect(store.accounts).toEqual(accounts);
		expect(store.expiringAlertCount).toBe(1);
	});

	it('should connect, refresh token, and disconnect account cleanly', async () => {
		const connected: SocialAccountDTO = {
			id: 'conn-new',
			workspaceId: wsId,
			platform: 'whatsapp',
			accountId: 'wa-100',
			accountName: 'Solaris Support',
			healthStatus: 'expiring_soon',
			daysUntilExpiry: 2,
			connectedAt: '2026-12-04T10:00:00Z'
		};

		vi.spyOn(apiClient, 'connectAccount').mockResolvedValueOnce(connected);
		await store.connect(wsId, {
			platform: 'whatsapp',
			accountId: 'wa-100',
			accountName: 'Solaris Support',
			accessToken: 'EAA-secret-token'
		});
		expect(store.accounts).toHaveLength(1);
		expect(store.expiringAlertCount).toBe(1);

		vi.spyOn(apiClient, 'refreshConnection').mockResolvedValueOnce({
			...connected,
			healthStatus: 'healthy',
			daysUntilExpiry: 60
		});
		await store.refresh(wsId, 'conn-new', { accessToken: 'EAA-new-token', expiresInDays: 60 });
		expect(store.accounts[0].healthStatus).toBe('healthy');
		expect(store.expiringAlertCount).toBe(0);

		vi.spyOn(apiClient, 'disconnectAccount').mockResolvedValueOnce({ message: 'Disconnected' });
		const ok = await store.disconnect(wsId, 'conn-new');
		expect(ok).toBe(true);
		expect(store.accounts).toEqual([]);
	});
});
