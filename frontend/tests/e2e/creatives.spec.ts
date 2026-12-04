import { expect, test, type BrowserContext, type Route } from '@playwright/test';

// 1x1 PNG sample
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

interface CreativeMockItem {
	id: string;
	workspaceId: string;
	prompt: string;
	aspectRatio: '1:1' | '4:5' | '9:16' | '16:9';
	mediaType: 'poster' | 'reel';
	preset: string;
	imageUrl?: string;
	videoUrl?: string;
	thumbnailUrl?: string;
	copyCaption?: string;
	tags: string[];
	copyVariants: Array<{
		tone: string;
		headline: string;
		caption: string;
		cta: string;
		hashtags: string[];
	}>;
	status: 'generating' | 'ready' | 'failed';
	errorMessage?: string;
	createdAt: string;
}

async function setupCreativesMockAPI(
	context: BrowserContext,
	role: 'owner' | 'admin' | 'member' = 'owner'
) {
	const workspaceId = 'ws-cr-0001-0000-0000-000000000001';
	const workspace = {
		id: workspaceId,
		name: 'Solaris Tea',
		slug: 'solaris-tea',
		role,
		createdAt: '2026-12-01T10:00:00Z'
	};
	const user = {
		id: 'u-cr-1',
		email: 'jane@agency.com',
		fullName: 'Jane Doe',
		isEmailVerified: true,
		totpEnabled: false
	};

	let hasSession = false;
	let seq = 0;
	let reelPollCount = 0;
	const library: CreativeMockItem[] = [];
	let aiConfigState: {
		workspaceId: string;
		mode: 'byok' | 'platform' | 'disabled';
		provider: string;
		hasApiKey: boolean;
		maskedKeyHint?: string;
		copyModel?: string;
		imageModel?: string;
	} = {
		workspaceId,
		mode: 'platform',
		provider: 'mock',
		hasApiKey: false
	};

	await context.route('http://localhost:8080/uploads/**', async (route) => {
		const url = route.request().url();
		if (url.endsWith('.mp4')) {
			await route.fulfill({
				status: 200,
				contentType: 'video/mp4',
				body: Buffer.from('')
			});
			return;
		}
		await route.fulfill({
			status: 200,
			contentType: 'image/png',
			body: SAMPLE_PNG
		});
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
					'Set-Cookie': 'refresh_token=mock-refresh-cr; Path=/; HttpOnly; SameSite=Lax'
				},
				body: JSON.stringify({ success: true, data: { accessToken: 'mock-access-cr', user } })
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
				body: JSON.stringify({ success: true, data: { accessToken: 'mock-access-cr', user } })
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

		if (path === `/workspaces/${workspaceId}/brand-kit` && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({
					success: true,
					data: {
						id: 'bk-cr-1',
						workspaceId,
						isConfigured: true,
						brandName: 'Solaris Tea',
						industry: 'Beverages',
						colors: { primary: '#2563eb', secondary: '#0f172a', accent: '#f59e0b' },
						brandVoice: 'Bold',
						fonts: { heading: 'Outfit', body: 'Inter' }
					}
				})
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/ai-config` && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: aiConfigState })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/ai-config` && req.method() === 'PUT') {
			const payload = req.postDataJSON() as { provider: string; apiKey: string; copyModel?: string; imageModel?: string };
			aiConfigState = {
				workspaceId,
				mode: 'byok',
				provider: payload.provider,
				hasApiKey: true,
				maskedKeyHint: `••••${payload.apiKey.slice(-4)}`,
				copyModel: payload.copyModel,
				imageModel: payload.imageModel
			};
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: aiConfigState })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/ai-config` && req.method() === 'DELETE') {
			aiConfigState = {
				workspaceId,
				mode: 'platform',
				provider: 'mock',
				hasApiKey: false
			};
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: { message: 'Removed' } })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/creatives` && req.method() === 'GET') {
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: library })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/creatives/generate` && req.method() === 'POST') {
			seq += 1;
			const id = `00000000-0000-7000-8000-00000000000${seq}`;
			const body = req.postDataJSON() as {
				prompt: string;
				aspectRatio: '1:1' | '4:5' | '9:16' | '16:9';
				mediaType: 'poster' | 'reel';
				preset: string;
			};

			if (body.mediaType === 'reel') {
				const generatingItem: CreativeMockItem = {
					id,
					workspaceId,
					prompt: body.prompt,
					aspectRatio: body.aspectRatio ?? '9:16',
					mediaType: 'reel',
					preset: body.preset ?? 'new_year',
					tags: [],
					copyVariants: [],
					status: 'generating',
					createdAt: '2026-12-03T18:10:00Z'
				};
				library.unshift(generatingItem);
				await route.fulfill({
					status: 202,
					headers: { ...headers, 'Content-Type': 'application/json' },
					body: JSON.stringify({ success: true, data: generatingItem })
				});
				return;
			}

			const posterItem: CreativeMockItem = {
				id,
				workspaceId,
				prompt: body.prompt,
				aspectRatio: body.aspectRatio ?? '1:1',
				mediaType: 'poster',
				preset: body.preset ?? 'diwali',
				imageUrl: `http://localhost:8080/uploads/workspaces/${workspaceId}/creatives/${id}.png`,
				thumbnailUrl: `http://localhost:8080/uploads/workspaces/${workspaceId}/creatives/${id}.png`,
				copyCaption: 'Celebrate Diwali in glowing warmth with Solaris Tea.',
				tags: ['#SolarisTea', '#DiwaliSale'],
				copyVariants: [
					{
						tone: 'Bold • Promotional',
						headline: 'Illuminate Diwali with Solaris Tea',
						caption: 'Celebrate Diwali in glowing warmth with Solaris Tea.',
						cta: 'Shop Festive Drop',
						hashtags: ['#SolarisTea', '#DiwaliSale']
					},
					{
						tone: 'Bold • Storytelling',
						headline: 'Crafted by Solaris Tea',
						caption: 'Every steep brings festive celebration to your table.',
						cta: 'Explore Collection',
						hashtags: ['#BrandStory', '#SolarisTea']
					}
				],
				status: 'ready',
				createdAt: '2026-12-03T18:05:00Z'
			};
			library.unshift(posterItem);
			await route.fulfill({
				status: 201,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: posterItem })
			});
			return;
		}

		if (path.startsWith(`/workspaces/${workspaceId}/creatives/`) && req.method() === 'GET') {
			const cid = path.split('/').pop()!;
			const idx = library.findIndex((c) => c.id === cid);
			if (idx === -1) {
				await route.fulfill({
					status: 404,
					headers: { ...headers, 'Content-Type': 'application/json' },
					body: JSON.stringify({ success: false, error: { code: 'NOT_FOUND', message: 'Not found' } })
				});
				return;
			}

			if (library[idx].mediaType === 'reel' && library[idx].status === 'generating') {
				reelPollCount += 1;
				// Finish on first poll tick
				library[idx] = {
					...library[idx],
					imageUrl: `http://localhost:8080/uploads/workspaces/${workspaceId}/creatives/${cid}-thumb.png`,
					thumbnailUrl: `http://localhost:8080/uploads/workspaces/${workspaceId}/creatives/${cid}-thumb.png`,
					videoUrl: `http://localhost:8080/uploads/workspaces/${workspaceId}/creatives/${cid}.mp4`,
					copyCaption: 'Ring in the New Year with Solaris Tea.',
					tags: ['#NewYear2027', '#Reels'],
					copyVariants: [
						{
							tone: 'Bold • Promotional',
							headline: 'Fresh Start with Solaris Tea',
							caption: 'Ring in the New Year with Solaris Tea.',
							cta: 'Start Your Year',
							hashtags: ['#NewYear2027', '#Reels']
						}
					],
					status: 'ready'
				};
			}

			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: library[idx] })
			});
			return;
		}

		if (path.startsWith(`/workspaces/${workspaceId}/creatives/`) && req.method() === 'DELETE') {
			if (role === 'member') {
				await route.fulfill({
					status: 403,
					headers: { ...headers, 'Content-Type': 'application/json' },
					body: JSON.stringify({ success: false, error: { code: 'FORBIDDEN', message: 'Forbidden' } })
				});
				return;
			}
			const cid = path.split('/').pop()!;
			const idx = library.findIndex((c) => c.id === cid);
			if (idx !== -1) {
				library.splice(idx, 1);
			}
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: { message: 'Creative deleted' } })
			});
			return;
		}

		await route.fulfill({
			status: 404,
			headers: { ...headers, 'Content-Type': 'application/json' },
			body: JSON.stringify({
				success: false,
				error: { code: 'NOT_FOUND', message: `Unmocked endpoint: ${req.method()} ${path}` }
			})
		});
	});

	return {
		workspaceId,
		getReelPollCount: () => reelPollCount
	};
}

test.describe('Milestone 5: AI Creative Studio (Posters, Copy & Reels)', () => {
	test('owner generates festival poster, polls async Reel to ready, persists across reload, and deletes', async ({
		page,
		context
	}) => {
		const api = await setupCreativesMockAPI(context, 'owner');

		await page.goto('/login');
		await page.getByLabel('Email').fill('jane@agency.com');
		await page.getByLabel('Password').fill('SuperSecret!123');
		await page.getByRole('button', { name: 'Sign In' }).click();

		await page.waitForURL(`**/${api.workspaceId}/overview`);
		await page.getByRole('link', { name: 'Creative Studio', exact: true }).click();
		await page.waitForURL(`**/${api.workspaceId}/creatives`);

		await expect(page.getByRole('heading', { name: 'AI Creative Studio' })).toBeVisible();
		await expect(page.getByText('No creatives generated yet')).toBeVisible();
		await expect(page.getByText(/Bold\s+voice/i)).toBeVisible();

		// Configure BYOK API Key (Owner allowed)
		await expect(page.getByText('Platform Managed (mock)')).toBeVisible();
		await page.getByRole('button', { name: /Connect Own API Key/i }).click();
		await page.locator('#byok-api-key-input').fill('AIzaSy-test-key-9999');
		await page.getByRole('button', { name: 'Save Encrypted Key' }).click();
		await expect(page.getByText('BYOK: gemini (••••9999)')).toBeVisible();

		// Generate 4:5 Diwali Poster
		await page.getByRole('button', { name: '4:5' }).click();
		await page.getByRole('button', { name: 'Generate Poster' }).click();

		await expect(page.getByText('Creative poster & copy variants generated.')).toBeVisible();
		await expect(page.getByText('Illuminate Diwali with Solaris Tea')).toBeVisible();
		await expect(page.getByRole('heading', { name: 'Workspace Creative Library' })).toBeVisible();

		// Switch to Instagram Reel and trigger async render + poll to ready
		await page.getByRole('button', { name: 'Instagram Reel' }).click();
		await page.getByRole('button', { name: /New Year Drop/i }).click();
		await page.locator('#creative-prompt-input').fill('Countdown launch Reel for Solaris Tea New Year box');
		await page.getByRole('button', { name: 'Generate Reel' }).click();

		// Should transition cleanly via polling to Ready video player
		await expect(page.getByText('Reel video is ready to preview.')).toBeVisible({ timeout: 6000 });
		expect(api.getReelPollCount()).toBeGreaterThanOrEqual(1);
		await expect(page.locator('video')).toBeVisible();

		// Reload page -> both creative library items persist
		await page.reload();
		await expect(page.getByText('2 assets')).toBeVisible();

		// Delete selected asset (Owner role allowed)
		await page.getByRole('button', { name: 'Delete' }).click();
		await expect(page.getByText('Creative removed.')).toBeVisible();
		await expect(page.getByText('1 assets')).toBeVisible();
	});

	test('workspace member can generate creatives but does not see Delete control', async ({
		page,
		context
	}) => {
		const api = await setupCreativesMockAPI(context, 'member');

		await page.goto('/login');
		await page.getByLabel('Email').fill('jane@agency.com');
		await page.getByLabel('Password').fill('SuperSecret!123');
		await page.getByRole('button', { name: 'Sign In' }).click();
		await page.waitForURL(`**/${api.workspaceId}/overview`);

		await page.goto(`/${api.workspaceId}/creatives`);
		await expect(page.getByRole('button', { name: /Connect Own API Key/i })).toHaveCount(0);
		await page.getByRole('button', { name: 'Generate Poster' }).click();
		await expect(page.getByText('Illuminate Diwali with Solaris Tea')).toBeVisible();
		await expect(page.getByRole('button', { name: 'Delete' })).toHaveCount(0);
	});
});
