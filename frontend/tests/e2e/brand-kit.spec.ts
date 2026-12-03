import { expect, test, type BrowserContext, type Route } from '@playwright/test';

// 1x1 transparent PNG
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

async function setupBrandKitMockAPI(
	context: BrowserContext,
	role: 'owner' | 'admin' | 'member' = 'owner'
) {
	const workspaceId = 'ws-brand-0001-0000-0000-000000000001';
	const workspace = {
		id: workspaceId,
		name: 'Acme Studio',
		slug: 'acme-studio',
		role,
		createdAt: '2026-12-01T10:00:00Z'
	};

	const user = {
		id: 'u-brand-1',
		email: 'jane@agency.com',
		fullName: 'Jane Doe',
		isEmailVerified: true,
		totpEnabled: false
	};

	let persistedBrandKit: {
		id?: string;
		workspaceId: string;
		isConfigured: boolean;
		brandName: string;
		industry: string;
		colors: { primary: string; secondary: string; accent: string };
		logoUrl?: string;
		brandVoice: string;
		fonts: { heading: string; body: string };
		updatedAt?: string;
	} = {
		workspaceId,
		isConfigured: false,
		brandName: '',
		industry: 'General',
		colors: {
			primary: '#6366f1',
			secondary: '#0f172a',
			accent: '#f59e0b'
		},
		brandVoice: 'Professional',
		fonts: {
			heading: 'Inter',
			body: 'Inter'
		}
	};

	let hasSession = false;
	let logoUploadRequests = 0;

	await context.route('http://127.0.0.1:4173/uploads/**', async (route) => {
		await route.fulfill({
			status: 200,
			contentType: 'image/png',
			body: SAMPLE_PNG
		});
	});

	await context.route('http://localhost:8080/uploads/**', async (route) => {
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
					'Set-Cookie': 'refresh_token=mock-refresh-bk; Path=/; HttpOnly; SameSite=Lax'
				},
				body: JSON.stringify({
					success: true,
					data: { accessToken: 'mock-access-bk', user }
				})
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
					body: JSON.stringify({
						success: false,
						error: { code: 'UNAUTHORIZED', message: 'No active session' }
					})
				});
				return;
			}
			await route.fulfill({
				status: 200,
				headers: {
					...headers,
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					success: true,
					data: { accessToken: 'mock-access-bk', user }
				})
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
				body: JSON.stringify({ success: true, data: persistedBrandKit })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/brand-kit` && req.method() === 'PUT') {
			if (role === 'member') {
				await route.fulfill({
					status: 403,
					headers: { ...headers, 'Content-Type': 'application/json' },
					body: JSON.stringify({
						success: false,
						error: { code: 'FORBIDDEN', message: 'Forbidden' }
					})
				});
				return;
			}
			const payload = req.postDataJSON() as typeof persistedBrandKit;
			persistedBrandKit = {
				id: 'bk-saved-1',
				workspaceId,
				isConfigured: true,
				brandName: payload.brandName,
				industry: payload.industry || 'General',
				colors: payload.colors,
				logoUrl: payload.logoUrl ?? persistedBrandKit.logoUrl,
				brandVoice: payload.brandVoice || 'Professional',
				fonts: payload.fonts,
				updatedAt: '2026-12-03T15:00:00Z'
			};
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: persistedBrandKit })
			});
			return;
		}

		if (path === `/workspaces/${workspaceId}/brand-kit/logo` && req.method() === 'POST') {
			logoUploadRequests++;
			const contentType = req.headers()['content-type'] ?? '';
			if (!contentType.includes('multipart/form-data')) {
				await route.fulfill({
					status: 400,
					headers: { ...headers, 'Content-Type': 'application/json' },
					body: JSON.stringify({
						success: false,
						error: { code: 'INVALID_UPLOAD', message: 'Expected multipart/form-data' }
					})
				});
				return;
			}
			const logoUrl = `http://localhost:8080/uploads/workspaces/${workspaceId}/brand-kit/logo-test.png`;
			persistedBrandKit = { ...persistedBrandKit, logoUrl };
			await route.fulfill({
				status: 200,
				headers: { ...headers, 'Content-Type': 'application/json' },
				body: JSON.stringify({ success: true, data: { logoUrl } })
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
		getLogoUploadRequests: () => logoUploadRequests
	};
}

test.describe('Milestone 4: Brand Kit Studio & Asset Upload', () => {
	test('owner configures Brand Kit, uploads PNG logo, saves, and persists across reload', async ({
		page,
		context
	}) => {
		const api = await setupBrandKitMockAPI(context, 'owner');

		await page.goto('/login');
		await page.getByLabel('Email').fill('jane@agency.com');
		await page.getByLabel('Password').fill('SuperSecret!123');
		await page.getByRole('button', { name: 'Sign In' }).click();

		await page.waitForURL(`**/${api.workspaceId}/overview`);
		await page.getByRole('link', { name: 'Brand Kit', exact: true }).click();
		await page.waitForURL(`**/${api.workspaceId}/brand-kit`);

		await expect(page.getByRole('heading', { name: 'Brand Kit Studio' })).toBeVisible();
		await expect(page.getByText('Set up your workspace Brand Kit')).toBeVisible();

		// Upload PNG logo via hidden file input
		await page.getByTestId('brand-logo-input').setInputFiles({
			name: 'brand-logo.png',
			mimeType: 'image/png',
			buffer: SAMPLE_PNG
		});
		await expect(page.getByText('Logo uploaded.')).toBeVisible();
		expect(api.getLogoUploadRequests()).toBe(1);

		// Update identity, colors, voice, and fonts
		await page.locator('#brand-name-input').fill('Nova Athletics');
		await page.locator('#brand-industry-input').fill('Sportswear');
		await page.getByTestId('brand-color-primary').fill('#e11d48');
		await page.getByTestId('brand-color-accent').fill('#22c55e');

		await page.locator('#brand-voice-select').click();
		await page.getByRole('option', { name: /Bold/i }).click();

		await page.locator('#brand-heading-font-select').click();
		await page.getByRole('option', { name: 'Outfit' }).click();

		// Live ad preview updates reactively before save
		const preview = page.getByLabel('Live Brand Preview');
		await expect(preview).toContainText('Nova Athletics');
		await expect(preview).toContainText('Sportswear');
		await expect(preview).toContainText('Bold');
		await expect(preview).toContainText('#e11d48');

		await page.getByRole('button', { name: 'Save Brand Kit' }).click();
		await expect(page.getByText('Brand kit saved.')).toBeVisible();
		await expect(page.getByText('Set up your workspace Brand Kit')).toHaveCount(0);

		// Reload page and verify persisted state loads cleanly from API
		await page.reload();
		await expect(page.locator('#brand-name-input')).toHaveValue('Nova Athletics');
		await expect(page.locator('#brand-industry-input')).toHaveValue('Sportswear');
		await expect(page.getByTestId('brand-color-primary')).toHaveValue('#e11d48');
		await expect(page.getByRole('img', { name: 'Nova Athletics brand logo' })).toBeVisible();
	});

	test('rejects SVG file client-side without calling backend upload API', async ({
		page,
		context
	}) => {
		const api = await setupBrandKitMockAPI(context, 'owner');

		await page.goto('/login');
		await page.getByLabel('Email').fill('jane@agency.com');
		await page.getByLabel('Password').fill('SuperSecret!123');
		await page.getByRole('button', { name: 'Sign In' }).click();
		await page.waitForURL(`**/${api.workspaceId}/overview`);

		await page.goto(`/${api.workspaceId}/brand-kit`);
		await expect(page.getByRole('heading', { name: 'Brand Kit Studio' })).toBeVisible();

		await page.getByTestId('brand-logo-input').setInputFiles({
			name: 'xss.svg',
			mimeType: 'image/svg+xml',
			buffer: Buffer.from('<svg onload="alert(1)"></svg>', 'utf-8')
		});

		await expect(
			page.getByText('Please select a PNG, JPEG, or WebP image (SVG is disabled for security).')
		).toBeVisible();
		expect(api.getLogoUploadRequests()).toBe(0);
	});

	test('renders read-only Brand Kit view for workspace members', async ({ page, context }) => {
		const api = await setupBrandKitMockAPI(context, 'member');

		await page.goto('/login');
		await page.getByLabel('Email').fill('jane@agency.com');
		await page.getByLabel('Password').fill('SuperSecret!123');
		await page.getByRole('button', { name: 'Sign In' }).click();
		await page.waitForURL(`**/${api.workspaceId}/overview`);

		await page.goto(`/${api.workspaceId}/brand-kit`);
		await expect(page.getByText('Read-only (member)')).toBeVisible();
		await expect(page.locator('#brand-name-input')).toBeDisabled();
		await expect(page.getByTestId('brand-color-primary')).toBeDisabled();
		await expect(page.getByRole('button', { name: 'Save Brand Kit' })).toHaveCount(0);
	});
});
