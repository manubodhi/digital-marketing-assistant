import { expect, test } from '@playwright/test';

test.describe('SEO Optimization Suite Flow', () => {
	test('user can scout keywords, generate a brand-voice article, and inspect its SEO checklist', async ({
		page
	}) => {
		const workspaceId = 'ws-e2e-seo';
		const keywords: Array<Record<string, unknown>> = [];
		const articles: Array<Record<string, unknown>> = [];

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

		await page.route(`**/api/v1/workspaces/${workspaceId}/seo/keywords`, async (route) => {
			await route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({ success: true, data: keywords })
			});
		});

		await page.route(`**/api/v1/workspaces/${workspaceId}/seo/keywords/scout`, async (route) => {
			const scouted = [
				{
					id: 'kw-1',
					workspaceId,
					seedTopic: 'whatsapp crm',
					keyword: 'whatsapp crm automation',
					searchIntent: 'commercial',
					searchVolumeEst: 1800,
					difficultyScore: 32,
					isTracked: true,
					createdAt: '2026-12-04T10:00:00Z'
				}
			];
			keywords.unshift(...scouted);
			await route.fulfill({
				status: 201,
				contentType: 'application/json',
				body: JSON.stringify({ success: true, data: scouted })
			});
		});

		await page.route(`**/api/v1/workspaces/${workspaceId}/seo/articles`, async (route) => {
			await route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({ success: true, data: articles })
			});
		});

		await page.route(`**/api/v1/workspaces/${workspaceId}/seo/articles/generate`, async (route) => {
			const art = {
				id: 'art-1',
				workspaceId,
				targetKeyword: 'whatsapp crm automation',
				title: 'WhatsApp CRM Automation: Complete Guide',
				slug: 'whatsapp-crm-automation-complete-guide',
				metaDescription:
					'Discover how WhatsApp CRM automation helps marketing teams convert leads faster.',
				contentMarkdown: '# WhatsApp CRM Automation\n\n## Why It Matters\n\nDetailed guide...',
				seoScore: 88,
				checklist: [
					{
						id: 'title_keyword',
						label: 'Target Keyword in Title',
						passed: true,
						detail: 'Included in title'
					}
				],
				status: 'draft',
				createdAt: '2026-12-04T10:05:00Z',
				updatedAt: '2026-12-04T10:05:00Z'
			};
			articles.unshift(art);
			await route.fulfill({
				status: 201,
				contentType: 'application/json',
				body: JSON.stringify({ success: true, data: art })
			});
		});

		await page.goto(`/${workspaceId}/seo`);
		await expect(page.getByRole('heading', { name: 'SEO Studio' })).toBeVisible();

		await page.getByLabel('Seed topic').fill('whatsapp crm');
		await page.getByRole('button', { name: 'Scout' }).click();
		await expect(page.getByText('whatsapp crm automation')).toBeVisible();

		await page.getByRole('button', { name: 'Use' }).click();
		await page.getByRole('button', { name: 'Generate Brand-Voice Draft' }).click();
		await expect(page.getByText('Target Keyword in Title')).toBeVisible();
		await expect(page.getByText('88/100').first()).toBeVisible();
	});
});
