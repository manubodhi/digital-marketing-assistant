import { expect, test, type Page } from '@playwright/test';

async function setupMockAPI(page: Page) {
	const workspaces: Array<{
		id: string;
		name: string;
		slug: string;
		role: string;
		createdAt: string;
	}> = [];

	await page.route('**/api/v1/**', async (route) => {
		const url = route.request().url();
		const method = route.request().method();

		if (url.endsWith('/auth/register') && method === 'POST') {
			const body = route.request().postDataJSON();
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

test.describe('Milestone 3A Core Auth & Workspace Console', () => {
	test('landing page renders styled primary CTA button', async ({ page }) => {
		await page.goto('/');
		const ctaButton = page.getByRole('button', { name: /Open Console/i });
		await expect(ctaButton).toBeVisible();

		const bg = await ctaButton.evaluate((el) => getComputedStyle(el).backgroundColor);
		expect(bg).not.toBe('rgba(0, 0, 0, 0)');
		expect(bg).not.toBe('transparent');
	});

	test('unauthenticated dashboard access redirects to login', async ({ page }) => {
		await page.goto('/11111111-1111-7111-8111-111111111111/overview');
		await expect(page).toHaveURL(/\/login$/);
	});

	test('register, inspect opaque workspace popover, switch workspace, toggle theme, and logout/login', async ({
		page
	}) => {
		await setupMockAPI(page);

		// 1. Register flow
		await page.goto('/register');
		await page.getByLabel(/Full Name/i).fill('Jane Doe');
		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/Password/i).fill('password123');
		await page.getByRole('button', { name: /Create Account/i }).click();

		// Should auto-create workspace and land on overview
		await expect(page).toHaveURL(/\/overview$/);
		await expect(page.getByRole('heading', { name: 'Workspace Overview' })).toBeVisible();

		// 2. Open WorkspaceSwitcher popover and verify it is opaque (not transparent)
		const switcherBtn = page.getByRole('button', { name: /Workspace/i });
		await switcherBtn.click();

		const popover = page.getByTestId('workspace-popover');
		await expect(popover).toBeVisible();
		await expect(page.getByRole('listbox')).toBeVisible();

		const popoverBg = await popover.evaluate((el) => getComputedStyle(el).backgroundColor);
		expect(popoverBg).not.toBe('rgba(0, 0, 0, 0)');
		expect(popoverBg).not.toBe('transparent');

		// 3. Create a new workspace via the popover and verify navigation updates URL
		await page.getByRole('button', { name: /New Workspace/i }).click();
		await page.getByPlaceholder('Workspace name').fill('Diwali Campaign');
		await page.getByRole('button', { name: 'Create', exact: true }).click();

		await expect(page).toHaveURL(/\/22222222-2222-7222-8222-222222222222\/overview$/);
		await expect(page.getByRole('button', { name: /Diwali Campaign/i })).toBeVisible();
		await expect(page.getByText('Active tenant:')).toContainText('Diwali Campaign');

		// 4. Toggle theme between dark and light and verify root class & background change
		const darkBg = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
		await page.getByRole('button', { name: /Switch to light mode/i }).click();
		await expect(page.locator('html')).not.toHaveClass(/dark/);
		const lightBg = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
		expect(lightBg).not.toBe(darkBg);

		// 5. Logout redirects to /login, then Login works
		await page.getByRole('button', { name: /Sign Out/i }).click();
		await expect(page).toHaveURL(/\/login$/);

		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/Password/i).fill('password123');
		await page.getByRole('button', { name: /Sign In/i }).click();
		await expect(page).toHaveURL(/\/overview$/);
	});
});
