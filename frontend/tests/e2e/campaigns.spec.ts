import { expect, test, type BrowserContext, type Route } from '@playwright/test';

function corsHeaders(route: Route): Record<string, string> {
	const origin = route.request().headers()['origin'] ?? 'http://127.0.0.1:4173';
	return {
		'Access-Control-Allow-Origin': origin,
		'Access-Control-Allow-Credentials': 'true',
		'Access-Control-Allow-Methods': 'GET, POST, PUT, PATCH, DELETE, OPTIONS',
		'Access-Control-Allow-Headers': 'Content-Type, Authorization, X-Workspace-ID'
	};
}

async function setupCampaignsMockAPI(
	context: BrowserContext,
	role: 'owner' | 'admin' | 'member' = 'owner'
) {
	const workspaceId = 'ws-m7-0001-0000-0000-000000000001';
	const workspace = {
		id: workspaceId,
		name: 'Growth Lab',
		slug: 'growth-lab',
		role,
		createdAt: '2026-12-01T10:00:00Z'
	};
	const user = {
		id: 'u-m7-1',
		email: 'jane@agency.com',
		fullName: 'Jane Doe',
		isEmailVerified: true,
		totpEnabled: false
	};

	let hasSession = false;
	let seq = 0;

	const campaigns: Array<{
		id: string;
		workspaceId: string;
		channel: string;
		objective: string;
		externalCampaignId?: string;
		campaignName: string;
		dailyBudget: number;
		status: string;
		targeting: Record<string, unknown>;
		metrics: { spend: number; impressions: number; clicks: number; leads: number };
		createdAt: string;
		updatedAt: string;
	}> = [];

	await context.route('**/api/v1/**', async (route) => {
		const req = route.request();
		const url = new URL(req.url());
		const path = url.pathname.replace(/^\/api\/v1/, '');
		const headers = corsHeaders(route);

		if (req.method() === 'OPTIONS') {
			await route.fulfill({ status: 204, headers });
			return;
		}

		if (path === '/auth/login' && req.method() === 'POST') {
			hasSession = true;
			await route.fulfill({
				status: 200,
				headers: {
					...headers,
					'Content-Type': 'application/json',
					'Set-Cookie': 'refresh_token=mock-refresh-m7; Path=/; HttpOnly; SameSite=Lax'
				},
				body: JSON.stringify({ success: true, data: { accessToken: 'mock-access-m7', user } })
			});
			return;
		}

		if (path === '/auth/oauth/providers' && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: { providers: [] } })
			});
			return;
		}

		if (path === '/auth/refresh' && req.method() === 'POST') {
			if (!hasSession) {
				await route.fulfill({
					status: 401,
					headers: { ...headers, 'Content-Type': 'application/json' },
					body: JSON.stringify({ success: false, error: { code: 'UNAUTHORIZED', message: 'No session' } })
				});
				return;
			}
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: { accessToken: 'mock-access-m7', user } })
			});
			return;
		}

		if (path === '/workspaces' && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: [workspace] })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/creatives` && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: [] })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/campaigns` && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: campaigns })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/campaigns` && req.method() === 'POST') {
			seq += 1;
			const body = req.postDataJSON() as {
				channel: string;
				objective?: string;
				campaignName: string;
				dailyBudget: number;
				targeting?: Record<string, unknown>;
				launchNow?: boolean;
			};
			const id = `camp-${seq}`;
			const item = {
				id,
				workspaceId,
				channel: body.channel,
				objective: body.objective ?? 'traffic',
				externalCampaignId: body.launchNow ? `mock_camp_${body.channel}_${seq}` : undefined,
				campaignName: body.campaignName,
				dailyBudget: body.dailyBudget,
				status: body.launchNow ? 'active' : 'draft',
				targeting: body.targeting ?? {},
				metrics: { spend: 0, impressions: 0, clicks: 0, leads: 0 },
				createdAt: '2026-12-04T12:00:00Z',
				updatedAt: '2026-12-04T12:00:00Z'
			};
			campaigns.unshift(item);
			await route.fulfill({
				status: 201,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: item })
			});
			return;
		}

		if (
			(path.endsWith('/pause') || path.endsWith('/resume') || path.endsWith('/launch')) &&
			path.startsWith(`/workspaces/${workspaceId}/campaigns/`) &&
			req.method() === 'POST'
		) {
			const parts = path.split('/');
			const cid = parts[4];
			const action = parts[5];
			const idx = campaigns.findIndex((c) => c.id === cid);
			if (idx !== -1) {
				campaigns[idx] = {
					...campaigns[idx],
					status: action === 'pause' ? 'paused' : 'active',
					externalCampaignId:
						campaigns[idx].externalCampaignId ?? `mock_camp_${campaigns[idx].channel}_${cid}`
				};
			}
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: campaigns[idx] })
			});
			return;
		}

		if (path.startsWith(`/workspaces/${workspaceId}/campaigns/`) && req.method() === 'DELETE') {
			const cid = path.split('/').pop()!;
			const idx = campaigns.findIndex((c) => c.id === cid);
			if (idx !== -1) campaigns.splice(idx, 1);
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: { message: 'Deleted' } })
			});
			return;
		}

		await route.fulfill({
			status: 404,
			headers: { ...headers, 'Content-Type': 'application/json' },
			body: JSON.stringify({ success: false, error: { code: 'NOT_FOUND', message: `Unmocked ${req.method()} ${path}` } })
		});
	});

	return { workspaceId };
}

test.describe('Milestone 7: Multi-Channel Paid Ad Launcher', () => {
	test('owner launches Click-to-WhatsApp campaign, pauses, resumes, reloads, and deletes', async ({
		page,
		context
	}) => {
		const api = await setupCampaignsMockAPI(context, 'owner');

		await page.goto('/login');
		await page.getByLabel('Email').fill('jane@agency.com');
		await page.getByLabel('Password').fill('SuperSecret!123');
		await page.getByRole('button', { name: 'Sign In' }).click();
		await page.waitForURL(`**/${api.workspaceId}/overview`);

		await page.getByRole('link', { name: 'Paid Ads', exact: true }).click();
		await page.waitForURL(`**/${api.workspaceId}/campaigns`);
		await expect(page.getByRole('heading', { name: 'Paid Ad Campaigns' })).toBeVisible();
		await expect(page.getByText('No paid campaigns yet')).toBeVisible();

		await page.getByRole('button', { name: /WhatsApp Ads/i }).click();
		await page.locator('#campaign-name-input').fill('Diwali WhatsApp Lead Funnel');
		await page.locator('#campaign-budget-input').fill('45');
		await page.getByRole('button', { name: 'Launch Campaign' }).click();

		await expect(page.getByText('Campaign "Diwali WhatsApp Lead Funnel" launched.')).toBeVisible();
		await expect(page.getByText('$45.00/day').first()).toBeVisible();

		// Pause -> Resume
		await page.getByRole('button', { name: 'Pause' }).click();
		await expect(page.getByText('Campaign paused.')).toBeVisible();
		await page.getByRole('button', { name: 'Resume' }).click();
		await expect(page.getByText('Campaign resumed.')).toBeVisible();

		// Reload persistence + delete
		await page.reload();
		await expect(page.getByText('Diwali WhatsApp Lead Funnel')).toBeVisible();
		await page.getByRole('button', { name: 'Delete' }).click();
		await expect(page.getByText('Campaign deleted.')).toBeVisible();
	});

	test('workspace member sees read-only Paid Ads view without launch controls', async ({
		page,
		context
	}) => {
		const api = await setupCampaignsMockAPI(context, 'member');

		await page.goto('/login');
		await page.getByLabel('Email').fill('jane@agency.com');
		await page.getByLabel('Password').fill('SuperSecret!123');
		await page.getByRole('button', { name: 'Sign In' }).click();
		await page.waitForURL(`**/${api.workspaceId}/overview`);

		await page.goto(`/${api.workspaceId}/campaigns`);
		await expect(page.getByText('Read-only (member)')).toBeVisible();
		await expect(page.getByRole('button', { name: 'Launch Campaign' })).toHaveCount(0);
	});
});
