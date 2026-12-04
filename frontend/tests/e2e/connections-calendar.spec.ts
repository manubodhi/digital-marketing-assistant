import { expect, test, type BrowserContext, type Route } from '@playwright/test';

const SAMPLE_PNG = Buffer.from(
	'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
	'base64'
);

function corsHeaders(route: Route): Record<string, string> {
	const origin = route.request().headers()['origin'] ?? 'http://127.0.0.1:4173';
	return {
		'Access-Control-Allow-Origin': origin,
		'Access-Control-Allow-Credentials': 'true',
		'Access-Control-Allow-Methods': 'GET, POST, PUT, PATCH, DELETE, OPTIONS',
		'Access-Control-Allow-Headers': 'Content-Type, Authorization, X-Workspace-ID'
	};
}

async function setupMilestone6MockAPI(
	context: BrowserContext,
	role: 'owner' | 'admin' | 'member' = 'owner'
) {
	const workspaceId = 'ws-m6-0001-0000-0000-000000000001';
	const creativeId = 'cr-m6-0001-0000-0000-000000000001';
	const workspace = {
		id: workspaceId,
		name: 'Apex Studio',
		slug: 'apex-studio',
		role,
		createdAt: '2026-12-01T10:00:00Z'
	};
	const user = {
		id: 'u-m6-1',
		email: 'jane@agency.com',
		fullName: 'Jane Doe',
		isEmailVerified: true,
		totpEnabled: false
	};

	let hasSession = false;
	let seq = 0;

	const connections: Array<{
		id: string;
		workspaceId: string;
		platform: string;
		accountId: string;
		accountName: string;
		healthStatus: string;
		daysUntilExpiry: number;
		connectedAt: string;
	}> = [];

	const scheduledPosts: Array<{
		id: string;
		workspaceId: string;
		creativeId: string;
		socialAccountId?: string;
		platforms: string[];
		scheduledFor: string;
		captionOverride?: string;
		externalPostId?: string;
		retryCount: number;
		status: string;
		publishedAt?: string;
		createdAt: string;
	}> = [];

	const creatives = [
		{
			id: creativeId,
			workspaceId,
			prompt: 'Diwali Festive Poster',
			aspectRatio: '1:1',
			mediaType: 'poster',
			preset: 'diwali',
			imageUrl: `http://localhost:8080/uploads/workspaces/${workspaceId}/creatives/${creativeId}.png`,
			thumbnailUrl: `http://localhost:8080/uploads/workspaces/${workspaceId}/creatives/${creativeId}.png`,
			copyCaption: 'Illuminate Diwali with Apex Studio.',
			tags: ['#Diwali'],
			copyVariants: [],
			status: 'ready',
			createdAt: '2026-12-04T09:00:00Z'
		}
	];

	await context.route('http://localhost:8080/uploads/**', async (route) => {
		await route.fulfill({ status: 200, contentType: 'image/png', body: SAMPLE_PNG });
	});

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
					'Set-Cookie': 'refresh_token=mock-refresh-m6; Path=/; HttpOnly; SameSite=Lax'
				},
				body: JSON.stringify({ success: true, data: { accessToken: 'mock-access-m6', user } })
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
				body: JSON.stringify({ success: true, data: { accessToken: 'mock-access-m6', user } })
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
				body: JSON.stringify({ success: true, data: creatives })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/connections` && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: connections })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/connections` && req.method() === 'POST') {
			seq += 1;
			const body = req.postDataJSON() as {
				platform: string;
				accountId: string;
				accountName: string;
				expiresInDays?: number;
			};
			const days = body.expiresInDays ?? 60;
			const healthStatus = days <= 0 ? 'expired' : days <= 7 ? 'expiring_soon' : 'healthy';
			const item = {
				id: `conn-${seq}`,
				workspaceId,
				platform: body.platform,
				accountId: body.accountId,
				accountName: body.accountName,
				healthStatus,
				daysUntilExpiry: days,
				connectedAt: '2026-12-04T10:00:00Z'
			};
			connections.unshift(item);
			await route.fulfill({
				status: 201,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: item })
			});
			return;
		}

		if (path.endsWith('/refresh') && path.startsWith(`/workspaces/${workspaceId}/connections/`) && req.method() === 'POST') {
			const connId = path.split('/')[4];
			const body = req.postDataJSON() as { expiresInDays?: number };
			const idx = connections.findIndex((c) => c.id === connId);
			if (idx !== -1) {
				connections[idx] = {
					...connections[idx],
					healthStatus: 'healthy',
					daysUntilExpiry: body.expiresInDays ?? 60
				};
			}
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: connections[idx] })
			});
			return;
		}

		if (path.startsWith(`/workspaces/${workspaceId}/connections/`) && req.method() === 'DELETE') {
			const connId = path.split('/').pop()!;
			const idx = connections.findIndex((c) => c.id === connId);
			if (idx !== -1) connections.splice(idx, 1);
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: { message: 'Disconnected' } })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/scheduled-posts` && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: scheduledPosts })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/scheduled-posts` && req.method() === 'POST') {
			seq += 1;
			const body = req.postDataJSON() as {
				creativeId: string;
				socialAccountId?: string;
				platforms: string[];
				scheduledFor: string;
				captionOverride?: string;
			};
			const item = {
				id: `post-${seq}`,
				workspaceId,
				creativeId: body.creativeId,
				socialAccountId: body.socialAccountId,
				platforms: body.platforms,
				scheduledFor: body.scheduledFor,
				captionOverride: body.captionOverride,
				retryCount: 0,
				status: 'scheduled',
				createdAt: '2026-12-04T11:00:00Z'
			};
			scheduledPosts.push(item);
			await route.fulfill({
				status: 201,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: item })
			});
			return;
		}

		if (path.endsWith('/publish-now') && path.startsWith(`/workspaces/${workspaceId}/scheduled-posts/`) && req.method() === 'POST') {
			const postId = path.split('/')[4];
			const idx = scheduledPosts.findIndex((p) => p.id === postId);
			if (idx !== -1) {
				scheduledPosts[idx] = {
					...scheduledPosts[idx],
					status: 'published',
					externalPostId: `mock_ig_${postId}`,
					publishedAt: '2026-12-04T11:05:00Z'
				};
			}
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: scheduledPosts[idx] })
			});
			return;
		}

		if (path.startsWith(`/workspaces/${workspaceId}/scheduled-posts/`) && req.method() === 'DELETE') {
			const postId = path.split('/').pop()!;
			const idx = scheduledPosts.findIndex((p) => p.id === postId);
			if (idx !== -1) scheduledPosts.splice(idx, 1);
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

test.describe('Milestone 6: Account Connection Hub & Social Calendar', () => {
	test('owner connects Instagram with expiring token, refreshes to healthy, and schedules + publishes post', async ({
		page,
		context
	}) => {
		const api = await setupMilestone6MockAPI(context, 'owner');

		await page.goto('/login');
		await page.getByLabel('Email').fill('jane@agency.com');
		await page.getByLabel('Password').fill('SuperSecret!123');
		await page.getByRole('button', { name: 'Sign In' }).click();
		await page.waitForURL(`**/${api.workspaceId}/overview`);

		// 1. Account Connection Hub
		await page.getByRole('link', { name: 'Connections', exact: true }).click();
		await page.waitForURL(`**/${api.workspaceId}/connections`);
		await expect(page.getByRole('heading', { name: 'Account Connection Hub' })).toBeVisible();

		// Connect Instagram Business with 3-day token -> Expiring Soon alert appears
		const igSection = page.locator('section', { hasText: 'Instagram Business' });
		await igSection.getByRole('button', { name: 'Connect' }).click();
		await page.locator('#connect-id-instagram').fill('17841405793187218');
		await page.locator('#connect-name-instagram').fill('@apex_studio');
		await page.locator('#connect-token-instagram').fill('EAA-expiring-token-123');
		await page.locator('#connect-expiry-instagram').fill('3');
		await page.getByRole('button', { name: 'Save Connection' }).click();

		await expect(page.getByText('Connected @apex_studio (instagram).')).toBeVisible();
		await expect(page.getByText('Expiring Soon (3d)')).toBeVisible();
		await expect(page.getByText(/1 connected account token\(s\) are expiring soon/i)).toBeVisible();

		// Refresh token to 60 days -> Healthy badge
		await igSection.getByRole('button', { name: 'Refresh Token' }).click();
		await page.locator('#refresh-token-conn-1').fill('EAA-fresh-longlived-token');
		await page.getByRole('button', { name: 'Save Token' }).click();
		await expect(page.getByText('Healthy (60d)')).toBeVisible();

		// 2. Visual Social Content Calendar
		await page.getByRole('link', { name: 'Social Calendar', exact: true }).click();
		await page.waitForURL(`**/${api.workspaceId}/calendar`);
		await expect(page.getByRole('heading', { name: 'Social Content Calendar' })).toBeVisible();
		await expect(page.getByText('Your content calendar is empty')).toBeVisible();

		await page.locator('#schedule-caption-input').fill('Custom Diwali Instagram drop');
		await page.getByRole('button', { name: 'Schedule Post' }).click();
		await expect(page.getByText('Post added to your content calendar.')).toBeVisible();
		await expect(page.getByText('Custom Diwali Instagram drop')).toBeVisible();

		// Trigger Publish Now -> status transitions to published
		await page.getByRole('button', { name: 'Publish Now' }).click();
		await expect(page.getByText('Post published successfully.')).toBeVisible();
		await expect(page.getByText('published', { exact: true }).first()).toBeVisible();

		// Reload persistence + delete
		await page.reload();
		await expect(page.getByText('Custom Diwali Instagram drop')).toBeVisible();
		await page.getByRole('button', { name: 'Delete' }).click();
		await expect(page.getByText('Scheduled post removed.')).toBeVisible();
	});
});
