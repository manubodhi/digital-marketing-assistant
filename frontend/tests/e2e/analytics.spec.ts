import { expect, test } from '@playwright/test';

test.describe('Unified Analytics & Autonomous AI Optimizer Flow', () => {
	test('user can view live KPIs, channel breakdown, and approve an AI optimizer recommendation', async ({
		page
	}) => {
		const workspaceId = 'ws-e2e-analytics';
		const overview = {
			days: 30,
			kpis: {
				totalSpend: 320.5,
				impressions: 15000,
				clicks: 450,
				ctr: 3.0,
				leadsCount: 16,
				cpl: 20.03,
				conversions: 5,
				revenue: 960,
				roas: 3.0,
				engagement: 180,
				activeCampaigns: 2,
				scheduledPosts: 4,
				totalCrmLeads: 16
			},
			dailySeries: [],
			channelSummary: [
				{
					channel: 'meta',
					spend: 320.5,
					impressions: 15000,
					clicks: 450,
					ctr: 3.0,
					leadsCount: 16,
					cpl: 20.03,
					revenue: 960,
					roas: 3.0,
					engagement: 0
				}
			],
			recommendations: [
				{
					id: 'rec-e2e-1',
					workspaceId,
					category: 'budget_reallocation',
					severity: 'medium',
					title: 'Scale meta budget (3.00x ROAS)',
					rationale: 'Strong conversion velocity across 5 conversions.',
					suggestedAction: 'Increase meta daily budget by 20%.',
					autoApplyRule: 'scale_budget_20pct',
					status: 'pending',
					createdAt: '2026-12-04T10:00:00Z'
				}
			]
		};

		await page.route('**/api/v1/auth/refresh', async (route) => {
			await route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: {
						accessToken: 'e2e-access-token',
						user: { id: 'u1', email: 'owner@example.com', fullName: 'Owner' }
					}
				})
			});
		});

		await page.route('**/api/v1/workspaces', async (route) => {
			await route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: [{ id: workspaceId, name: 'Acme Marketing', role: 'owner' }]
				})
			});
		});

		await page.route(`**/api/v1/workspaces/${workspaceId}/analytics/overview*`, async (route) => {
			await route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({ success: true, data: overview })
			});
		});

		await page.route(
			`**/api/v1/workspaces/${workspaceId}/analytics/recommendations/rec-e2e-1/approve`,
			async (route) => {
				overview.recommendations[0].status = 'approved';
				await route.fulfill({
					status: 200,
					contentType: 'application/json',
					body: JSON.stringify({ success: true, data: overview.recommendations[0] })
				});
			}
		);

		await page.goto(`/${workspaceId}/overview`);
		await expect(
			page.getByRole('heading', { name: 'Unified Analytics & AI Optimizer' })
		).toBeVisible();
		await expect(page.getByText('$320.50').first()).toBeVisible();
		await expect(page.getByText('Scale meta budget (3.00x ROAS)')).toBeVisible();

		await page.getByRole('button', { name: 'Approve' }).click();
		await expect(page.getByText('Recommendation approved.')).toBeVisible();
	});
});
