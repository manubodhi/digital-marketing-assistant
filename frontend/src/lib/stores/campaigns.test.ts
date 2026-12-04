import { describe, it, expect, beforeEach, vi } from 'vitest';
import { CampaignsStore } from './campaigns.svelte';
import { apiClient, type CampaignDTO } from '$lib/api/client';

describe('CampaignsStore (Svelte 5 Runes)', () => {
	let store: CampaignsStore;
	const wsId = 'ws-camp-1111';

	beforeEach(() => {
		vi.restoreAllMocks();
		store = new CampaignsStore();
	});

	it('should create, launch, pause, resume, and delete campaigns cleanly', async () => {
		const draft: CampaignDTO = {
			id: 'camp-1',
			workspaceId: wsId,
			channel: 'meta',
			objective: 'lead_gen',
			campaignName: 'Diwali Leads',
			dailyBudget: 40,
			status: 'draft',
			targeting: { locations: ['India'], ageMin: 21, ageMax: 45 },
			metrics: { spend: 0, impressions: 0, clicks: 0, leads: 0 },
			createdAt: '2026-12-04T12:00:00Z',
			updatedAt: '2026-12-04T12:00:00Z'
		};

		vi.spyOn(apiClient, 'createCampaign').mockResolvedValueOnce(draft);
		await store.createCampaign(wsId, {
			channel: 'meta',
			objective: 'lead_gen',
			campaignName: 'Diwali Leads',
			dailyBudget: 40
		});
		expect(store.campaigns).toHaveLength(1);
		expect(store.activeCount).toBe(0);

		vi.spyOn(apiClient, 'launchCampaign').mockResolvedValueOnce({
			...draft,
			status: 'active',
			externalCampaignId: 'mock_camp_meta_123'
		});
		await store.launch(wsId, 'camp-1');
		expect(store.activeCount).toBe(1);
		expect(store.totalDailyBudget).toBe(40);

		vi.spyOn(apiClient, 'pauseCampaign').mockResolvedValueOnce({ ...draft, status: 'paused' });
		await store.pause(wsId, 'camp-1');
		expect(store.activeCount).toBe(0);

		vi.spyOn(apiClient, 'resumeCampaign').mockResolvedValueOnce({ ...draft, status: 'active' });
		await store.resume(wsId, 'camp-1');
		expect(store.activeCount).toBe(1);

		vi.spyOn(apiClient, 'deleteCampaign').mockResolvedValueOnce({ message: 'Deleted' });
		const deleted = await store.deleteCampaign(wsId, 'camp-1');
		expect(deleted).toBe(true);
		expect(store.campaigns).toEqual([]);
	});
});
