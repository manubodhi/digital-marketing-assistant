import { expect, test, type BrowserContext, type Route } from '@playwright/test';

interface MockAPIController {
	expireCurrentAccessToken: () => void;
	getCurrentRefreshToken: () => string | null;
	getRefreshCallCount: () => number;
	getReuseDetected: () => boolean;
}

function corsHeaders(route: Route): Record<string, string> {
	const origin = route.request().headers()['origin'] ?? 'http://127.0.0.1:4173';
	return {
		'Access-Control-Allow-Origin': origin,
		'Access-Control-Allow-Credentials': 'true',
		'Access-Control-Allow-Methods': 'GET, POST, PUT, PATCH, DELETE, OPTIONS',
		'Access-Control-Allow-Headers': 'Content-Type, Authorization, X-Workspace-ID'
	};
}

function extractCookie(cookieHeader: string | undefined, name: string): string | null {
	if (!cookieHeader) return null;
	for (const part of cookieHeader.split(';')) {
		const [k, ...rest] = part.trim().split('=');
		if (k === name) {
			return rest.join('=');
		}
	}
	return null;
}

async function setupMockAPI(context: BrowserContext): Promise<MockAPIController> {
	const workspaces: Array<{
		id: string;
		name: string;
		slug: string;
		role: string;
		createdAt: string;
	}> = [];
	let currentUser = {
		id: '00000000-0000-7000-8000-000000000001',
		email: 'jane@agency.com',
		fullName: 'Jane Doe',
		isEmailVerified: false,
		totpEnabled: false
	};
	let currentRefreshToken: string | null = null;
	let currentAccessToken: string | null = null;
	let rejectAccessTokensBeforeSeq = 0;
	const usedRefreshTokens = new Set<string>();
	let tokenSeq = 0;
	let accessSeq = 0;
	let refreshInFlight = false;
	let refreshCallCount = 0;
	let reuseDetected = false;

	const linkedIdentities: Array<{
		id: string;
		provider: 'google' | 'facebook';
		providerEmail: string;
		createdAt: string;
	}> = [];
	let oauthPendingRedirect = '';
	let oauthPendingIntent: 'login' | 'link' = 'login';

	const membersByWorkspace = new Map<
		string,
		Array<{
			userId: string;
			email: string;
			fullName: string;
			role: 'owner' | 'admin' | 'member';
			joinedAt: string;
		}>
	>();

	const invitationsByWorkspace = new Map<
		string,
		Array<{
			id: string;
			workspaceId: string;
			email: string;
			role: 'admin' | 'member';
			expiresAt: string;
			createdAt: string;
		}>
	>();

	const ensureDefaultMembers = (wsId: string) => {
		if (!membersByWorkspace.has(wsId)) {
			membersByWorkspace.set(wsId, [
				{
					userId: currentUser.id,
					email: currentUser.email,
					fullName: currentUser.fullName,
					role: 'owner',
					joinedAt: '2026-12-01T10:00:00Z'
				},
				{
					userId: '00000000-0000-7000-8000-000000000002',
					email: 'bob@agency.com',
					fullName: 'Bob Marketer',
					role: 'member',
					joinedAt: '2026-12-01T10:02:00Z'
				}
			]);
		}
		if (!invitationsByWorkspace.has(wsId)) {
			invitationsByWorkspace.set(wsId, []);
		}
	};

	const fulfillJson = (
		route: Route,
		status: number,
		body: unknown,
		extraHeaders: Record<string, string> = {}
	) =>
		route.fulfill({
			status,
			contentType: 'application/json',
			headers: { ...corsHeaders(route), ...extraHeaders },
			body: JSON.stringify(body)
		});

	await context.route('**/api/v1/**', async (route) => {
		const url = route.request().url();
		const method = route.request().method();

		if (method === 'OPTIONS') {
			return route.fulfill({
				status: 204,
				headers: corsHeaders(route)
			});
		}

		if (url.endsWith('/auth/register') && method === 'POST') {
			const body = route.request().postDataJSON();
			tokenSeq += 1;
			accessSeq += 1;
			currentRefreshToken = `rt-${tokenSeq}`;
			currentAccessToken = `mock-jwt-${accessSeq}`;
			currentUser = {
				id: '00000000-0000-7000-8000-000000000001',
				email: body.email,
				fullName: body.fullName,
				isEmailVerified: false,
				totpEnabled: false
			};
			return fulfillJson(
				route,
				201,
				{
					success: true,
					data: {
						accessToken: currentAccessToken,
						user: currentUser
					}
				},
				{
					'Set-Cookie': `refresh_token=${currentRefreshToken}; Path=/; HttpOnly; SameSite=Lax`
				}
			);
		}

		if (url.endsWith('/auth/login') && method === 'POST') {
			const body = route.request().postDataJSON();
			if (currentUser.totpEnabled) {
				return fulfillJson(route, 200, {
					success: true,
					data: {
						mfaRequired: true,
						challengeToken: 'mock-mfa-challenge-jwt'
					}
				});
			}

			tokenSeq += 1;
			accessSeq += 1;
			currentRefreshToken = `rt-${tokenSeq}`;
			currentAccessToken = `mock-jwt-${accessSeq}`;
			currentUser = {
				id: '00000000-0000-7000-8000-000000000001',
				email: body.email,
				fullName: currentUser.fullName || 'Jane Doe',
				isEmailVerified: true,
				totpEnabled: currentUser.totpEnabled
			};
			return fulfillJson(
				route,
				200,
				{
					success: true,
					data: {
						accessToken: currentAccessToken,
						user: currentUser
					}
				},
				{
					'Set-Cookie': `refresh_token=${currentRefreshToken}; Path=/; HttpOnly; SameSite=Lax`
				}
			);
		}

		if (url.endsWith('/auth/2fa/login') && method === 'POST') {
			const body = route.request().postDataJSON();
			if (body.challengeToken !== 'mock-mfa-challenge-jwt' || body.code !== '123456') {
				return fulfillJson(route, 401, {
					success: false,
					error: { code: 'INVALID_TOTP_CODE', message: 'Invalid authenticator or backup code' }
				});
			}
			tokenSeq += 1;
			accessSeq += 1;
			currentRefreshToken = `rt-${tokenSeq}`;
			currentAccessToken = `mock-jwt-${accessSeq}`;
			return fulfillJson(
				route,
				200,
				{
					success: true,
					data: {
						accessToken: currentAccessToken,
						user: currentUser
					}
				},
				{
					'Set-Cookie': `refresh_token=${currentRefreshToken}; Path=/; HttpOnly; SameSite=Lax`
				}
			);
		}

		if (url.endsWith('/auth/refresh') && method === 'POST') {
			if (!currentRefreshToken) {
				return fulfillJson(route, 401, {
					success: false,
					error: { code: 'MISSING_REFRESH_TOKEN', message: 'No session cookie' }
				});
			}

			const cookieToken = extractCookie(route.request().headers()['cookie'], 'refresh_token');
			if (cookieToken) {
				if (usedRefreshTokens.has(cookieToken)) {
					reuseDetected = true;
					currentRefreshToken = null;
					currentAccessToken = null;
					return fulfillJson(route, 401, {
						success: false,
						error: {
							code: 'TOKEN_REVOKED_REUSE_DETECTED',
							message: 'Refresh token reuse detected; session family revoked'
						}
					});
				}
				if (cookieToken !== currentRefreshToken) {
					return fulfillJson(route, 401, {
						success: false,
						error: { code: 'INVALID_REFRESH_TOKEN', message: 'Invalid refresh token' }
					});
				}
			}

			if (refreshInFlight) {
				reuseDetected = true;
				currentRefreshToken = null;
				currentAccessToken = null;
				return fulfillJson(route, 401, {
					success: false,
					error: {
						code: 'TOKEN_REVOKED_REUSE_DETECTED',
						message: 'Concurrent refresh token reuse detected; session family revoked'
					}
				});
			}

			refreshInFlight = true;
			const consumedToken = currentRefreshToken;
			await new Promise((resolve) => setTimeout(resolve, 40));

			usedRefreshTokens.add(consumedToken);
			tokenSeq += 1;
			accessSeq += 1;
			currentRefreshToken = `rt-${tokenSeq}`;
			currentAccessToken = `mock-jwt-${accessSeq}`;
			refreshCallCount += 1;
			refreshInFlight = false;

			return fulfillJson(
				route,
				200,
				{
					success: true,
					data: {
						accessToken: currentAccessToken,
						user: currentUser
					}
				},
				{
					'Set-Cookie': `refresh_token=${currentRefreshToken}; Path=/; HttpOnly; SameSite=Lax`
				}
			);
		}

		if (url.endsWith('/auth/logout') && method === 'POST') {
			if (currentRefreshToken) {
				usedRefreshTokens.add(currentRefreshToken);
			}
			currentRefreshToken = null;
			currentAccessToken = null;
			return fulfillJson(
				route,
				200,
				{
					success: true,
					data: { message: 'Logged out successfully' }
				},
				{
					'Set-Cookie': 'refresh_token=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax'
				}
			);
		}

		if (url.endsWith('/auth/forgot-password') && method === 'POST') {
			return fulfillJson(route, 200, {
				success: true,
				data: {
					message: 'If an account exists with that email, a password reset link has been sent.'
				}
			});
		}

		if (url.endsWith('/auth/reset-password') && method === 'POST') {
			if (currentRefreshToken) {
				usedRefreshTokens.add(currentRefreshToken);
			}
			currentRefreshToken = null;
			currentAccessToken = null;
			return fulfillJson(
				route,
				200,
				{
					success: true,
					data: { message: 'Password has been reset successfully. Please sign in again.' }
				},
				{
					'Set-Cookie': 'refresh_token=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax'
				}
			);
		}

		if (url.endsWith('/auth/verify-email') && method === 'POST') {
			currentUser = { ...currentUser, isEmailVerified: true };
			return fulfillJson(route, 200, {
				success: true,
				data: { message: 'Email verified successfully' }
			});
		}

		if (url.endsWith('/auth/oauth/providers') && method === 'GET') {
			return fulfillJson(route, 200, {
				success: true,
				data: [
					{ provider: 'google', displayName: 'Google', mode: 'mock' },
					{ provider: 'facebook', displayName: 'Facebook', mode: 'mock' }
				]
			});
		}

		const oauthStartMatch = url.match(/\/auth\/oauth\/(google|facebook)\/start$/);
		if (oauthStartMatch && method === 'POST') {
			const provider = oauthStartMatch[1] as 'google' | 'facebook';
			const body = route.request().postDataJSON() ?? {};
			oauthPendingIntent = body.intent === 'link' ? 'link' : 'login';
			oauthPendingRedirect = typeof body.redirect === 'string' ? body.redirect : '';
			return fulfillJson(route, 200, {
				success: true,
				data: {
					provider,
					mode: 'mock',
					authUrl: `http://127.0.0.1:4173/oauth/callback/${provider}?code=mock_${provider}_demo&state=mock-state-${provider}`
				}
			});
		}

		const oauthCbMatch = url.match(/\/auth\/oauth\/(google|facebook)\/callback$/);
		if (oauthCbMatch && method === 'POST') {
			const provider = oauthCbMatch[1] as 'google' | 'facebook';
			const body = route.request().postDataJSON() ?? {};
			if (body.code !== `mock_${provider}_demo` || body.state !== `mock-state-${provider}`) {
				return fulfillJson(route, 400, {
					success: false,
					error: { code: 'INVALID_OAUTH_STATE', message: 'Invalid OAuth verification state' }
				});
			}

			if (oauthPendingIntent === 'link') {
				if (!linkedIdentities.some((id) => id.provider === provider)) {
					linkedIdentities.push({
						id: `ident-${provider}`,
						provider,
						providerEmail: `${provider}.demo@oauth.local`,
						createdAt: '2026-12-03T10:00:00Z'
					});
				}
				return fulfillJson(route, 200, {
					success: true,
					data: {
						intent: 'link',
						linkedProvider: provider,
						safeRedirect: oauthPendingRedirect
					}
				});
			}

			tokenSeq += 1;
			accessSeq += 1;
			currentRefreshToken = `rt-${tokenSeq}`;
			currentAccessToken = `mock-jwt-${accessSeq}`;
			currentUser = {
				id: '00000000-0000-7000-8000-000000000001',
				email: `${provider}.demo@oauth.local`,
				fullName: `${provider === 'google' ? 'Google' : 'Facebook'} Demo User`,
				isEmailVerified: provider === 'google',
				totpEnabled: false
			};
			if (!linkedIdentities.some((id) => id.provider === provider)) {
				linkedIdentities.push({
					id: `ident-${provider}`,
					provider,
					providerEmail: currentUser.email,
					createdAt: '2026-12-03T10:00:00Z'
				});
			}
			if (workspaces.length === 0) {
				workspaces.push({
					id: '11111111-1111-7111-8111-111111111111',
					name: "Demo's Workspace",
					slug: 'demos-workspace',
					role: 'owner',
					createdAt: '2026-12-03T10:00:00Z'
				});
			}
			return fulfillJson(
				route,
				200,
				{
					success: true,
					data: {
						intent: 'login',
						accessToken: currentAccessToken,
						user: currentUser,
						safeRedirect: oauthPendingRedirect
					}
				},
				{
					'Set-Cookie': `refresh_token=${currentRefreshToken}; Path=/; HttpOnly; SameSite=Lax`
				}
			);
		}

		const authHeader = route.request().headers()['authorization'] ?? '';
		const seqMatch = authHeader.match(/^Bearer mock-jwt-(\d+)$/);
		const tokenSeqNum = seqMatch ? Number(seqMatch[1]) : 0;
		if (rejectAccessTokensBeforeSeq > 0 && tokenSeqNum < rejectAccessTokensBeforeSeq) {
			return fulfillJson(route, 401, {
				success: false,
				error: { code: 'UNAUTHORIZED', message: 'Access token expired' }
			});
		}

		if (url.endsWith('/auth/resend-verification') && method === 'POST') {
			return fulfillJson(route, 200, {
				success: true,
				data: { message: 'Verification email sent' }
			});
		}

		if (url.endsWith('/auth/identities') && method === 'GET') {
			return fulfillJson(route, 200, {
				success: true,
				data: {
					hasPassword: true,
					identities: linkedIdentities
				}
			});
		}

		const unlinkMatch = url.match(/\/auth\/identities\/(google|facebook)$/);
		if (unlinkMatch && method === 'DELETE') {
			const provider = unlinkMatch[1];
			const idx = linkedIdentities.findIndex((id) => id.provider === provider);
			if (idx >= 0) {
				linkedIdentities.splice(idx, 1);
			}
			return fulfillJson(route, 200, {
				success: true,
				data: { message: 'Connected account unlinked' }
			});
		}

		if (url.endsWith('/auth/2fa/status') && method === 'GET') {
			return fulfillJson(route, 200, {
				success: true,
				data: {
					enabled: currentUser.totpEnabled,
					backupCodesRemaining: currentUser.totpEnabled ? 10 : 0
				}
			});
		}

		if (url.endsWith('/auth/2fa/setup') && method === 'POST') {
			return fulfillJson(route, 200, {
				success: true,
				data: {
					secret: 'JBSWY3DPEHPK3PXP',
					otpauthUrl: 'otpauth://totp/MarketingAI:jane@agency.com?secret=JBSWY3DPEHPK3PXP&issuer=MarketingAI'
				}
			});
		}

		if (url.endsWith('/auth/2fa/enable') && method === 'POST') {
			const body = route.request().postDataJSON();
			if (body.code !== '123456') {
				return fulfillJson(route, 400, {
					success: false,
					error: { code: 'INVALID_TOTP_CODE', message: 'Invalid authenticator or backup code' }
				});
			}
			currentUser = { ...currentUser, totpEnabled: true };
			return fulfillJson(route, 200, {
				success: true,
				data: {
					enabled: true,
					backupCodes: [
						'ABCD-1111',
						'EFGH-2222',
						'IJKL-3333',
						'MNOP-4444',
						'QRST-5555',
						'UVWX-6666',
						'YZ23-7777',
						'4567-8888',
						'9ABC-9999',
						'DEFG-0000'
					]
				}
			});
		}

		if (url.endsWith('/auth/2fa/backup-codes/regenerate') && method === 'POST') {
			const body = route.request().postDataJSON();
			if (body.code !== '123456') {
				return fulfillJson(route, 400, {
					success: false,
					error: { code: 'INVALID_TOTP_CODE', message: 'Invalid authenticator or backup code' }
				});
			}
			return fulfillJson(route, 200, {
				success: true,
				data: {
					enabled: true,
					backupCodes: [
						'NEW1-1111',
						'NEW2-2222',
						'NEW3-3333',
						'NEW4-4444',
						'NEW5-5555',
						'NEW6-6666',
						'NEW7-7777',
						'NEW8-8888',
						'NEW9-9999',
						'NEW0-0000'
					]
				}
			});
		}

		if (url.endsWith('/auth/2fa/disable') && method === 'POST') {
			const body = route.request().postDataJSON();
			if (body.password !== 'password123' || body.code !== '123456') {
				return fulfillJson(route, 400, {
					success: false,
					error: { code: 'INVALID_TOTP_CODE', message: 'Invalid credentials or code' }
				});
			}
			currentUser = { ...currentUser, totpEnabled: false };
			return fulfillJson(route, 200, {
				success: true,
				data: { message: 'Two-factor authentication has been disabled' }
			});
		}

		if (url.endsWith('/workspaces') && method === 'GET') {
			return fulfillJson(route, 200, {
				success: true,
				data: workspaces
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
			ensureDefaultMembers(created.id);
			return fulfillJson(route, 201, {
				success: true,
				data: created
			});
		}

		if (url.endsWith('/workspaces/invitations/accept') && method === 'POST') {
			const body = route.request().postDataJSON();
			if (body?.token !== 'valid-invite-token') {
				return fulfillJson(route, 400, {
					success: false,
					error: { code: 'INVALID_INVITATION', message: 'Invalid or expired invitation token' }
				});
			}
			const joinedWs = {
				id: '33333333-3333-7333-8333-333333333333',
				name: 'Partner Agency',
				slug: 'partner-agency',
				role: 'admin',
				createdAt: '2026-12-01T10:10:00Z'
			};
			if (!workspaces.some((w) => w.id === joinedWs.id)) {
				workspaces.unshift(joinedWs);
			}
			ensureDefaultMembers(joinedWs.id);
			return fulfillJson(route, 200, {
				success: true,
				data: joinedWs
			});
		}

		const membersMatch = url.match(/\/workspaces\/([^/]+)\/members$/);
		if (membersMatch && method === 'GET') {
			const wsId = membersMatch[1];
			ensureDefaultMembers(wsId);
			return fulfillJson(route, 200, {
				success: true,
				data: membersByWorkspace.get(wsId) ?? []
			});
		}

		const roleMatch = url.match(/\/workspaces\/([^/]+)\/members\/([^/]+)\/role$/);
		if (roleMatch && method === 'PUT') {
			const [, wsId, memberId] = roleMatch;
			ensureDefaultMembers(wsId);
			const body = route.request().postDataJSON();
			const members = membersByWorkspace.get(wsId) ?? [];
			const target = members.find((m) => m.userId === memberId);
			if (!target) {
				return fulfillJson(route, 404, {
					success: false,
					error: { code: 'NOT_FOUND', message: 'Member not found' }
				});
			}
			target.role = body.role;
			return fulfillJson(route, 200, {
				success: true,
				data: target
			});
		}

		const removeMemberMatch = url.match(/\/workspaces\/([^/]+)\/members\/([^/]+)$/);
		if (removeMemberMatch && method === 'DELETE') {
			const [, wsId, memberId] = removeMemberMatch;
			ensureDefaultMembers(wsId);
			const next = (membersByWorkspace.get(wsId) ?? []).filter((m) => m.userId !== memberId);
			membersByWorkspace.set(wsId, next);
			return fulfillJson(route, 200, {
				success: true,
				data: { message: 'Member removed from workspace' }
			});
		}

		const invitationsMatch = url.match(/\/workspaces\/([^/]+)\/invitations$/);
		if (invitationsMatch && method === 'GET') {
			const wsId = invitationsMatch[1];
			ensureDefaultMembers(wsId);
			return fulfillJson(route, 200, {
				success: true,
				data: invitationsByWorkspace.get(wsId) ?? []
			});
		}
		if (invitationsMatch && method === 'POST') {
			const wsId = invitationsMatch[1];
			ensureDefaultMembers(wsId);
			const body = route.request().postDataJSON();
			const existing = (invitationsByWorkspace.get(wsId) ?? []).filter(
				(inv) => inv.email.toLowerCase() !== String(body.email).toLowerCase()
			);
			const createdInvite = {
				id: `inv-${existing.length + 1}`,
				workspaceId: wsId,
				email: String(body.email).toLowerCase(),
				role: body.role as 'admin' | 'member',
				expiresAt: '2026-12-08T10:00:00Z',
				createdAt: '2026-12-01T10:15:00Z'
			};
			invitationsByWorkspace.set(wsId, [createdInvite, ...existing]);
			return fulfillJson(route, 201, {
				success: true,
				data: createdInvite
			});
		}

		const revokeInviteMatch = url.match(/\/workspaces\/([^/]+)\/invitations\/([^/]+)$/);
		if (revokeInviteMatch && method === 'DELETE') {
			const [, wsId, invId] = revokeInviteMatch;
			ensureDefaultMembers(wsId);
			const next = (invitationsByWorkspace.get(wsId) ?? []).filter((inv) => inv.id !== invId);
			invitationsByWorkspace.set(wsId, next);
			return fulfillJson(route, 200, {
				success: true,
				data: { message: 'Invitation revoked' }
			});
		}

		return fulfillJson(route, 404, {
			success: false,
			error: { code: 'NOT_FOUND', message: 'Endpoint not mocked' }
		});
	});

	return {
		expireCurrentAccessToken: () => {
			rejectAccessTokensBeforeSeq = accessSeq + 1;
		},
		getCurrentRefreshToken: () => currentRefreshToken,
		getRefreshCallCount: () => refreshCallCount,
		getReuseDetected: () => reuseDetected
	};
}

test.describe('Milestone 3A & 3B Core Auth, Refresh & Recovery', () => {
	test('landing page renders styled primary CTA button', async ({ page, context }) => {
		await setupMockAPI(context);
		await page.goto('/');
		const ctaButton = page.getByRole('button', { name: /Open Console/i });
		await expect(ctaButton).toBeVisible();

		const bg = await ctaButton.evaluate((el) => getComputedStyle(el).backgroundColor);
		expect(bg).not.toBe('rgba(0, 0, 0, 0)');
		expect(bg).not.toBe('transparent');
	});

	test('unauthenticated dashboard access redirects to login', async ({ page, context }) => {
		await setupMockAPI(context);
		await page.goto('/11111111-1111-7111-8111-111111111111/overview');
		await expect(page).toHaveURL(/\/login$/);
	});

	test('register, persist session on reload, inspect opaque popover, switch workspace, toggle theme, and logout/login', async ({
		page,
		context
	}) => {
		await setupMockAPI(context);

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

	test('forgot password, reset password, and verify email flows work', async ({ page, context }) => {
		await setupMockAPI(context);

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

	test('multi-tab session hydration, concurrent refresh mutex, and cross-tab BroadcastChannel logout', async ({
		page,
		context
	}) => {
		const mock = await setupMockAPI(context);

		// 1. Register on Tab 1 -> lands on /:workspaceId/overview
		await page.goto('/register');
		await page.getByLabel(/Full Name/i).fill('Jane Doe');
		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/Password/i).fill('password123');
		await page.getByRole('button', { name: /Create Account/i }).click();

		await expect(page).toHaveURL(/\/overview$/);
		await expect(page.getByRole('heading', { name: 'Workspace Overview' })).toBeVisible();
		expect(mock.getCurrentRefreshToken()).toBe('rt-1');

		const match = page.url().match(/\/([0-9a-f-]+)\/overview$/);
		expect(match).not.toBeNull();
		const workspaceId = match![1];

		// 2a. New-tab hydration on '/' -> shows "Go to Console" CTA (not "Open Console")
		const tab2 = await context.newPage();
		await tab2.goto('/');
		await expect(tab2.getByRole('button', { name: /Go to Console/i })).toBeVisible();
		await expect(tab2.getByRole('button', { name: /Open Console/i })).toHaveCount(0);
		expect(mock.getCurrentRefreshToken()).toBe('rt-2');

		// 2b. Navigating authenticated Tab 2 to '/login' auto-redirects to /:workspaceId/overview
		await tab2.goto('/login');
		await expect(tab2).toHaveURL(new RegExp(`/${workspaceId}/overview$`));
		await expect(tab2.getByRole('heading', { name: 'Workspace Overview' })).toBeVisible();

		// 3a. Concurrent 401 refresh across Tab 1 and Tab 2 (serialized via navigator.locks + BroadcastChannel)
		const refreshCountBefore401 = mock.getRefreshCallCount();
		mock.expireCurrentAccessToken();

		await Promise.all([
			page.getByRole('button', { name: /Resend Verification/i }).click(),
			tab2.getByRole('button', { name: /Resend Verification/i }).click()
		]);

		await expect(page.getByRole('status')).toContainText('Verification email sent');
		await expect(tab2.getByRole('status')).toContainText('Verification email sent');
		await expect(page).toHaveURL(new RegExp(`/${workspaceId}/overview$`));
		await expect(tab2).toHaveURL(new RegExp(`/${workspaceId}/overview$`));
		expect(mock.getReuseDetected()).toBe(false);
		expect(mock.getRefreshCallCount() - refreshCountBefore401).toBeGreaterThanOrEqual(1);
		expect(mock.getRefreshCallCount() - refreshCountBefore401).toBeLessThanOrEqual(2);

		// 3b. Concurrent reload across Tab 1 and Tab 2 stays authenticated without reuse revocation
		await Promise.all([page.reload(), tab2.reload()]);
		await expect(page).toHaveURL(new RegExp(`/${workspaceId}/overview$`));
		await expect(tab2).toHaveURL(new RegExp(`/${workspaceId}/overview$`));
		await expect(page.getByRole('heading', { name: 'Workspace Overview' })).toBeVisible();
		await expect(tab2.getByRole('heading', { name: 'Workspace Overview' })).toBeVisible();
		expect(mock.getReuseDetected()).toBe(false);

		// 4. Cross-tab logout via BroadcastChannel('dma_auth'): Sign Out on Tab 1 -> Tab 2 auto-redirects to /login
		await page.getByRole('button', { name: /Sign Out/i }).click();
		await expect(page).toHaveURL(/\/login$/);
		await expect(tab2).toHaveURL(/\/login$/);
		expect(mock.getCurrentRefreshToken()).toBeNull();
	});

	test('team management: invite teammate, promote role, revoke invite, remove member', async ({
		page,
		context
	}) => {
		await setupMockAPI(context);

		await page.goto('/register');
		await page.getByLabel(/Full Name/i).fill('Jane Doe');
		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/Password/i).fill('password123');
		await page.getByRole('button', { name: /Create Account/i }).click();
		await expect(page).toHaveURL(/\/overview$/);

		// Navigate via sidebar link to Team page
		await page.getByRole('link', { name: /^Team$/i }).click();
		await expect(page).toHaveURL(/\/team$/);
		await expect(page.getByRole('heading', { name: 'Team & Access Control' })).toBeVisible();
		await expect(page.getByText('Bob Marketer')).toBeVisible();

		// Invite teammate
		await page.getByLabel(/Email Address/i).fill('alex@partner.com');
		await page.getByLabel(/^Role$/i).click();
		const inviteRoleListbox = page.getByRole('listbox', { name: /^Role$/i });
		await expect(inviteRoleListbox).toBeVisible();
		const invitePopoverBg = await inviteRoleListbox.evaluate(
			(el) => getComputedStyle(el).backgroundColor
		);
		expect(invitePopoverBg).not.toBe('rgba(0, 0, 0, 0)');
		expect(invitePopoverBg).not.toBe('transparent');
		await inviteRoleListbox.getByRole('option', { name: 'Admin' }).click();
		await page.getByRole('button', { name: /Send Invite/i }).click();
		await expect(page.getByRole('status')).toContainText('Invitation sent to alex@partner.com');
		await expect(page.getByText('alex@partner.com', { exact: true })).toBeVisible();

		// Promote Bob Marketer to admin
		await page.getByRole('button', { name: 'Role for bob@agency.com' }).click();
		await page
			.getByRole('listbox', { name: 'Role for bob@agency.com' })
			.getByRole('option', { name: 'Admin' })
			.click();
		await expect(page.getByRole('status')).toContainText('Updated role for Bob Marketer to admin');

		// Revoke pending invitation
		await page.getByRole('button', { name: /^Revoke$/i }).click();
		await expect(page.getByRole('status')).toContainText('Invitation revoked.');
		await expect(page.getByText('alex@partner.com')).toHaveCount(0);

		// Remove Bob Marketer
		await page.getByRole('button', { name: /^Remove$/i }).click();
		await expect(page.getByRole('status')).toContainText('Member removed from workspace.');
		await expect(page.getByText('Bob Marketer')).toHaveCount(0);
	});

	test('accept workspace invitation redirects unauthenticated user through login back to workspace', async ({
		page,
		context
	}) => {
		await setupMockAPI(context);

		// Register first so the user already owns an existing workspace, then sign out
		await page.goto('/register');
		await page.getByLabel(/Full Name/i).fill('Jane Doe');
		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/Password/i).fill('password123');
		await page.getByRole('button', { name: /Create Account/i }).click();
		await expect(page).toHaveURL(/\/overview$/);
		await page.getByRole('button', { name: /Sign Out/i }).click();
		await expect(page).toHaveURL(/\/login$/);

		// Open invite link while signed out -> prompts sign in with safe redirect param
		await page.goto('/accept-invite?token=valid-invite-token');
		await expect(page.getByText(/Sign in to accept your workspace invitation/i)).toBeVisible();

		await page.getByRole('link', { name: /Sign In to Accept/i }).click();
		await expect(page).toHaveURL(/\/login\?redirect=/);

		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/^Password/i).fill('password123');
		await page.getByRole('button', { name: /Sign In/i }).click();

		// Must return to /accept-invite?token=valid-invite-token instead of existing workspace overview
		await expect(page).toHaveURL(/\/accept-invite\?token=valid-invite-token$/);
		await expect(page.getByRole('button', { name: /Accept Invitation/i })).toBeVisible();

		await page.getByRole('button', { name: /Accept Invitation/i }).click();
		await expect(page.getByRole('status')).toContainText('Welcome to Partner Agency!');

		await page.getByRole('button', { name: /Open Workspace/i }).click();
		await expect(page).toHaveURL(/\/33333333-3333-7333-8333-333333333333\/overview$/);
	});

	test('two-factor TOTP setup, login MFA challenge, backup code regeneration, and disable', async ({
		page,
		context
	}) => {
		await setupMockAPI(context);

		await page.goto('/register');
		await page.getByLabel(/Full Name/i).fill('Jane Doe');
		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/Password/i).fill('password123');
		await page.getByRole('button', { name: /Create Account/i }).click();
		await expect(page).toHaveURL(/\/overview$/);

		// Navigate to Security Settings
		await page.getByRole('link', { name: /^Security$/i }).click();
		await expect(page).toHaveURL(/\/security$/);
		await expect(page.getByRole('heading', { name: 'Account Security' })).toBeVisible();

		// Setup & Enable 2FA
		await page.getByRole('button', { name: /Set Up 2FA/i }).click();
		await expect(page.getByAltText('Authenticator QR code')).toBeVisible();
		await expect(page.getByText('JBSWY3DPEHPK3PXP')).toBeVisible();

		const codeInput = page.getByLabel(/Verification Code/i);
		const verifyBtn = page.getByRole('button', { name: /Verify & Activate/i });
		const [inputRect, btnRect] = await Promise.all([
			codeInput.boundingBox(),
			verifyBtn.boundingBox()
		]);
		expect(inputRect).not.toBeNull();
		expect(btnRect).not.toBeNull();
		// Must stay single-line and align flush with the input box height
		expect(Math.abs((btnRect!.height ?? 0) - (inputRect!.height ?? 0))).toBeLessThanOrEqual(2);
		expect(
			Math.abs((btnRect!.y + btnRect!.height) - (inputRect!.y + inputRect!.height))
		).toBeLessThanOrEqual(2);
		const btnLineInfo = await verifyBtn.evaluate((el) => {
			const span = el.querySelector('span');
			const style = getComputedStyle(el);
			return {
				bg: style.backgroundColor,
				spanHeight: span?.getBoundingClientRect().height ?? 0
			};
		});
		expect(btnLineInfo.bg).not.toBe('rgba(0, 0, 0, 0)');
		expect(btnLineInfo.spanHeight).toBeLessThanOrEqual(24);

		await codeInput.fill('123456');
		await verifyBtn.click();
		await expect(page.getByText('Two-factor authentication is now enabled.').first()).toBeVisible();
		await expect(page.getByText('ABCD-1111')).toBeVisible();
		await page.getByRole('button', { name: /^Done$/i }).click();

		// Logout and sign in again -> triggers 2FA challenge step
		await page.getByRole('button', { name: /Sign Out/i }).click();
		await expect(page).toHaveURL(/\/login$/);

		await page.getByLabel(/Work Email/i).fill('jane@agency.com');
		await page.getByLabel(/^Password/i).fill('password123');
		await page.getByRole('button', { name: /Sign In/i }).click();

		await expect(page.getByRole('heading', { name: 'Two-Factor Verification' })).toBeVisible();
		await page.getByLabel(/Authentication Code/i).fill('123456');
		await page.getByRole('button', { name: /Verify & Sign In/i }).click();
		await expect(page).toHaveURL(/\/overview$/);

		// Return to Security -> Regenerate Backup Codes -> Disable 2FA
		await page.getByRole('link', { name: /^Security$/i }).click();
		await expect(page).toHaveURL(/\/security$/);

		await page.getByRole('button', { name: /Regenerate Backup Codes/i }).click();
		await page.getByLabel(/Current Authenticator Code/i).fill('123456');
		await page.getByRole('button', { name: /Generate New Codes/i }).click();
		await expect(page.getByText('NEW1-1111')).toBeVisible();
		await page.getByRole('button', { name: /^Done$/i }).click();

		await page.getByRole('button', { name: /Disable 2FA/i }).click();
		await page.getByLabel(/Current Password/i).fill('password123');
		await page.getByLabel(/Authenticator or Backup Code/i).fill('123456');
		await page.getByRole('button', { name: /Confirm Disable/i }).click();
		await expect(
			page.getByText('Two-factor authentication has been disabled').first()
		).toBeVisible();
	});

	test('OAuth mock login with Google and Security Settings Connect/Unlink flow', async ({
		page,
		context
	}) => {
		await setupMockAPI(context);

		// 1. Login page displays configured OAuth provider buttons -> Continue with Google
		await page.goto('/login');
		await expect(page.getByRole('button', { name: /Continue with Google/i })).toBeVisible();
		await expect(page.getByRole('button', { name: /Continue with Facebook/i })).toBeVisible();

		await page.getByRole('button', { name: /Continue with Google/i }).click();
		await expect(page).toHaveURL(/\/11111111-1111-7111-8111-111111111111\/overview$/);

		// 2. Security Settings shows Google connected and allows linking + unlinking Facebook
		await page.getByRole('link', { name: /^Security$/i }).click();
		await expect(page).toHaveURL(/\/security$/);
		await expect(page.getByText('Connected Social Sign-In Accounts')).toBeVisible();
		await expect(page.getByRole('main').getByText('google.demo@oauth.local')).toBeVisible();

		await page.getByRole('button', { name: /^Connect$/i }).click();
		await expect(page).toHaveURL(/\/11111111-1111-7111-8111-111111111111\/security$/);
		await expect(page.getByText('facebook.demo@oauth.local')).toBeVisible();

		await page.getByRole('button', { name: /^Unlink$/i }).last().click();
		await expect(page.getByText('facebook.demo@oauth.local')).toHaveCount(0);
	});
});
