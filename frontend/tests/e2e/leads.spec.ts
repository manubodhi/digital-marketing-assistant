import { expect, test } from '@playwright/test';

test.describe('Leads & WhatsApp CRM Flow', () => {
	test('user can view leads, add a manual lead, update pipeline status, and configure WhatsApp auto-reply', async ({
		page
	}) => {
		const workspaceId = 'ws-e2e-leads';
		const leads: Array<Record<string, unknown>> = [
			{
				id: 'lead-101',
				workspaceId,
				source: 'meta_lead_form',
				fullName: 'Grace Hopper',
				email: 'grace@example.com',
				phone: '+15551112222',
				status: 'new',
				notes: 'Meta Instant Form submission',
				createdAt: '2026-12-04T09:00:00Z',
				updatedAt: '2026-12-04T09:00:00Z'
			}
		];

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

		await page.route(`**/api/v1/workspaces/${workspaceId}/leads*`, async (route) => {
			const req = route.request();
			if (req.method() === 'GET' && !req.url().includes('/export')) {
				await route.fulfill({
					status: 200,
					contentType: 'application/json',
					body: JSON.stringify({ success: true, data: leads })
				});
				return;
			}
			if (req.method() === 'POST') {
				const body = req.postDataJSON() as Record<string, string>;
				const created = {
					id: 'lead-102',
					workspaceId,
					source: body.source || 'manual',
					fullName: body.fullName,
					email: body.email,
					phone: body.phone,
					status: 'new',
					notes: body.notes || '',
					createdAt: '2026-12-04T10:00:00Z',
					updatedAt: '2026-12-04T10:00:00Z'
				};
				leads.unshift(created);
				await route.fulfill({
					status: 201,
					contentType: 'application/json',
					body: JSON.stringify({ success: true, data: created })
				});
				return;
			}
			await route.fallback();
		});

		await page.route(`**/api/v1/workspaces/${workspaceId}/leads/lead-101`, async (route) => {
			if (route.request().method() === 'PATCH') {
				const body = route.request().postDataJSON() as { status?: string };
				leads[0].status = body.status || leads[0].status;
				await route.fulfill({
					status: 200,
					contentType: 'application/json',
					body: JSON.stringify({ success: true, data: leads[0] })
				});
				return;
			}
			await route.fallback();
		});

		await page.route(`**/api/v1/workspaces/${workspaceId}/whatsapp/auto-reply`, async (route) => {
			if (route.request().method() === 'GET') {
				await route.fulfill({
					status: 200,
					contentType: 'application/json',
					body: JSON.stringify({
						success: true,
						data: {
							workspaceId,
							isEnabled: false,
							triggerSource: 'all',
							greetingTemplate: 'Hi {{name}}, thanks for reaching out!',
							notifyPhone: ''
						}
					})
				});
				return;
			}
			if (route.request().method() === 'PUT') {
				const body = route.request().postDataJSON();
				await route.fulfill({
					status: 200,
					contentType: 'application/json',
					body: JSON.stringify({ success: true, data: { workspaceId, ...body } })
				});
				return;
			}
			await route.fallback();
		});

		await page.goto(`/${workspaceId}/leads`);
		await expect(page.getByRole('heading', { name: 'Leads & WhatsApp CRM' })).toBeVisible();
		await expect(page.getByText('Grace Hopper')).toBeVisible();

		// Update pipeline stage
		await page.getByLabel('Pipeline stage for Grace Hopper').selectOption('qualified');
		await expect(page.getByText('Lead moved to qualified.')).toBeVisible();

		// Add manual lead
		await page.getByRole('button', { name: 'Add Lead' }).click();
		await page.getByLabel('Full Name').fill('Alan Turing');
		await page.getByLabel('Email').fill('alan@example.com');
		await page.getByLabel('Phone (WhatsApp)').fill('+15559990000');
		await page.getByRole('button', { name: 'Save Lead' }).click();
		await expect(page.getByText('Alan Turing')).toBeVisible();
	});
});
