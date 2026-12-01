import { expect, test, type Page } from '@playwright/test';

async function setupMockAPI(page: Page) {
	const workspaces: Array<{
		id: string;
		name: string;
		slug: string;
		role: string;
		createdAt: string;
	}> = [];
	let hasRefreshSession = false;

	await page.route('**/api/v1/**', async (route) => {
		const url = route.request().url();
		const method = route.request().method();

		if (url.endsWith('/auth/register') && method === 'POST') {
			const body = route.request().postDataJSON();
			hasRefreshSession = true;
			return route.fulfill({
				status: 201,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: {
						accessToken: 'mock-jwt-token',
						user: {
							id: '00000000-0000-7000-8000-000000000001',
							email: body.email,
							fullName: body.fullName,
							isEmailVerified: false,
							totpEnabled: false
						}
					}
				})
			});
		}

		if (url.endsWith('/auth/login') && method === 'POST') {
			const body = route.request().postDataJSON();
			hasRefreshSession = true;
			return route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: {
						accessToken: 'mock-jwt-token',
						user: {
							id: '00000000-0000-7000-8000-000000000001',
							email: body.email,
							fullName: 'Jane Doe',
							isEmailVerified: true,
							totpEnabled: false
						}
					}
				})
			});
		}

		if (url.endsWith('/auth/refresh') && method === 'POST') {
			if (!hasRefreshSession) {
				return route.fulfill({
					status: 401,
					contentType: 'application/json',
					body: JSON.stringify({
						success: false,
						error: { code: 'MISSING_REFRESH_TOKEN', message: 'No session cookie' }
					})
				});
			}
			return route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: {
						accessToken: 'refreshed-jwt-token',
						user: {
							id: '00000000-0000-7000-8000-000000000001',
							email: 'jane@agency.com',
							fullName: 'Jane Doe',
							isEmailVerified: false,
							totpEnabled: false
						}
					}
				})
			});
		}

		if (url.endsWith('/auth/logout') && method === 'POST') {
			hasRefreshSession = false;
			return route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: { message: 'Logged out successfully' }
				})
			});
		}

		if (url.endsWith('/auth/forgot-password') && method === 'POST') {
			return route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: {
						message: 'If an account exists with that email, a password reset link has been sent.'
					}
				})
			});
		}

		if (url.endsWith('/auth/reset-password') && method === 'POST') {
			hasRefreshSession = false;
			return route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: { message: 'Password has been reset successfully. Please sign in again.' }
				})
			});
		}

		if (url.endsWith('/auth/verify-email') && method === 'POST') {
			return route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: { message: 'Email verified successfully' }
				})
			});
		}

		if (url.endsWith('/workspaces') && method === 'GET') {
			return route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: workspaces
				})
			});
		}

		if (url.endsWith('/workspaces') && method === 'POST') {
			const body = route.request().postDataJSON();
			const created = {
				id: `22222222-2222-7222-8222-22222222222${workspaces.length + 1}`,
				name: body.name,
				slug: body.name.toLowerCase().replace(/[^a-z0-9]+/g, '-'),
				role: 'owner',
				createdAt: '2026-12-01T10:05:00Z'
			};
			workspaces.unshift(created);
			return route.fulfill({
				status: 201,
				contentType: 'application/json',
				body: JSON.stringify({
					success: true,
					data: created
				})
			});
		}

		return route.fulfill({
			status: 404,
			contentType: 'application/json',
			body: JSON.stringify({
				success: false,
				error: { code: 'NOT_FOUND', message: 'Endpoint not mocked' }
			})
		});
	});
}

test.describe('Milestone 3A & 3B Core Auth, Refresh & Recovery', () => {
	test('landing page renders styled primary CTA button', async ({ page }) => {
		await page.goto('/');
		const ctaButton = page.getByRole('button', { name: /Open Console/i });
		await expect(ctaButton).toBeVisible();

		const bg = await ctaButton.evaluate((el) => getComputedStyle(el).backgroundColor);
		expect(bg).not.toBe('rgba(0, 0, 0, 0)');
		expect(bg).not.toBe('transparent');
	});

	test('unauthenticated dashboard access redirects to login', async ({ page }) => {
		await setupMockAPI(page);
		await page.goto('/11111111-1111-7111-8111-111111111111/overview');
		await expect(page).toHaveURL(/\/login$/);
	});

	test('register, persist session on reload, inspect opaque popover, switch workspace, toggle theme, and logout/login', async ({
		page
	}) => {
		await setupMockAPI(page);

		// 1. Register flow
		await page.goto('/register');
		await page.getByLabel(/Full Name/i).fill('Jane Doe');
		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/Password/i).fill('password123');
		await page.getByRole('button', { name: /Create Account/i }).click();

		await expect(page).toHaveURL(/\/overview$/);
		await expect(page.getByRole('heading', { name: 'Workspace Overview' })).toBeVisible();

		// Verify unverified email banner appears
		await expect(page.getByRole('button', { name: /Resend Verification/i })).toBeVisible();

		// 2. Reload page and verify session persists via /auth/refresh (without localStorage JWT!)
		await page.reload();
		await expect(page).toHaveURL(/\/overview$/);
		await expect(page.getByRole('heading', { name: 'Workspace Overview' })).toBeVisible();

		// 3. Open WorkspaceSwitcher popover and verify it is opaque
		const switcherBtn = page.getByRole('button', { name: /Workspace/i });
		await switcherBtn.click();

		const popover = page.getByTestId('workspace-popover');
		await expect(popover).toBeVisible();
		await expect(page.getByRole('listbox')).toBeVisible();

		const popoverBg = await popover.evaluate((el) => getComputedStyle(el).backgroundColor);
		expect(popoverBg).not.toBe('rgba(0, 0, 0, 0)');
		expect(popoverBg).not.toBe('transparent');

		// 4. Create a new workspace via the popover and verify navigation updates URL
		await page.getByRole('button', { name: /New Workspace/i }).click();
		await page.getByPlaceholder('Workspace name').fill('Diwali Campaign');
		await page.getByRole('button', { name: 'Create', exact: true }).click();

		await expect(page).toHaveURL(/\/22222222-2222-7222-8222-222222222222\/overview$/);
		await expect(page.getByRole('button', { name: /Diwali Campaign/i })).toBeVisible();
		await expect(page.getByText('Active tenant:')).toContainText('Diwali Campaign');

		// 5. Toggle theme between dark and light
		const darkBg = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
		await page.getByRole('button', { name: /Switch to light mode/i }).click();
		await expect(page.locator('html')).not.toHaveClass(/dark/);
		const lightBg = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
		expect(lightBg).not.toBe(darkBg);

		// 6. Logout redirects to /login, then Login works
		await page.getByRole('button', { name: /Sign Out/i }).click();
		await expect(page).toHaveURL(/\/login$/);

		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/^Password/i).fill('password123');
		await page.getByRole('button', { name: /Sign In/i }).click();
		await expect(page).toHaveURL(/\/overview$/);
	});

	test('forgot password, reset password, and verify email flows work', async ({ page }) => {
		await setupMockAPI(page);

		// Navigate from Login -> Forgot Password
		await page.goto('/login');
		await page.getByRole('link', { name: /Forgot password\?/i }).click();
		await expect(page).toHaveURL(/\/forgot-password$/);

		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByRole('button', { name: /Send Reset Link/i }).click();
		await expect(page.getByRole('status')).toContainText(/password reset link/i);

		// Reset Password page with token
		await page.goto('/reset-password?token=mock-reset-token');
		await page.getByLabel(/^New Password/i).fill('newStrongPass123');
		await page.getByLabel(/Confirm New Password/i).fill('newStrongPass123');
		await page.getByRole('button', { name: /Reset Password/i }).click();
		await expect(page.getByRole('status')).toContainText(/Password has been reset/i);

		// Verify Email page with token
		await page.goto('/verify-email?token=mock-verify-token');
		await expect(page.getByRole('status')).toContainText(/Email verified successfully/i);
	});
});
