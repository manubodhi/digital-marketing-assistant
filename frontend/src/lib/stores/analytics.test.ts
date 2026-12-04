import { beforeEach, describe, expect, it, vi } from 'vitest';
import { apiClient, type AnalyticsOverviewDTO } from '$lib/api/client';
import { AnalyticsStore } from './analytics.svelte';

const sampleOverview: AnalyticsOverviewDTO = {
	days: 30,
	kpis: {
		totalSpend: 450,
		impressions: 12000,
		clicks: 360,
		ctr: 3.0,
		leadsCount: 15,
		cpl: 30.0,
		conversions: 6,
		revenue: 1350,
		roas: 3.0,
		engagement: 240,
		activeCampaigns: 2,
		scheduledPosts: 5,
		totalCrmLeads: 15
	},
	dailySeries: [],
	channelSummary: [
		{
			channel: 'meta',
			spend: 450,
			impressions: 12000,
			clicks: 360,
			ctr: 3.0,
			leadsCount: 15,
			cpl: 30.0,
			revenue: 1350,
			roas: 3.0,
			engagement: 0
		}
	],
	recommendations: [
		{
			id: 'rec-1',
			workspaceId: 'ws-1',
			category: 'budget_reallocation',
			severity: 'medium',
			title: 'Scale meta budget (3.00x ROAS)',
			rationale: 'Strong conversion velocity.',
			suggestedAction: 'Increase daily budget by 20%.',
			autoApplyRule: 'scale_budget_20pct',
			status: 'pending',
			createdAt: '2026-12-04T10:00:00Z'
		}
	]
};

describe('AnalyticsStore', () => {
	let store: AnalyticsStore;

	beforeEach(() => {
		store = new AnalyticsStore();
		vi.restoreAllMocks();
	});

	it('loads overview KPIs and separates pending recommendations', async () => {
		vi.spyOn(apiClient, 'getAnalyticsOverview').mockResolvedValue(sampleOverview);
		await store.loadOverview('ws-1');
		expect(store.overview?.kpis.totalSpend).toBe(450);
		expect(store.pendingRecommendations).toHaveLength(1);
		expect(store.resolvedRecommendations).toHaveLength(0);
	});

	it('approves a recommendation and updates derived lists', async () => {
		store.overview = sampleOverview;
		vi.spyOn(apiClient, 'approveRecommendation').mockResolvedValue({
			...sampleOverview.recommendations[0],
			status: 'approved'
		});
		const ok = await store.approveRecommendation('ws-1', 'rec-1');
		expect(ok).toBe(true);
		expect(store.pendingRecommendations).toHaveLength(0);
		expect(store.resolvedRecommendations).toHaveLength(1);
	});

	it('exports analytics CSV', async () => {
		vi.spyOn(apiClient, 'exportAnalyticsCsv').mockResolvedValue('Date,Channel,Spend\n2026-12-04,meta,450.00\n');
		const csv = await store.exportCsv('ws-1');
		expect(csv).toContain('450.00');
	});
});
