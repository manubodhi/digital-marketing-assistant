import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { AuthStore } from './auth.svelte';
import { workspaceStore } from './workspace.svelte';
import { apiClient, type AuthData } from '$lib/api/client';

class MockBroadcastChannel {
	static channels = new Map<string, Set<MockBroadcastChannel>>();
	name: string;
	onmessage: ((event: MessageEvent) => void) | null = null;
	closed = false;

	constructor(name: string) {
		this.name = name;
		if (!MockBroadcastChannel.channels.has(name)) {
			MockBroadcastChannel.channels.set(name, new Set());
		}
		MockBroadcastChannel.channels.get(name)!.add(this);
	}

	postMessage(data: unknown) {
		if (this.closed) return;
		const peers = MockBroadcastChannel.channels.get(this.name);
		if (!peers) return;
		for (const peer of peers) {
			if (peer !== this && !peer.closed && peer.onmessage) {
				peer.onmessage({ data } as MessageEvent);
			}
		}
	}

	close() {
		this.closed = true;
		MockBroadcastChannel.channels.get(this.name)?.delete(this);
	}
}

describe('AuthStore (Svelte 5 Runes)', () => {
	let store: AuthStore;
	let secondStore: AuthStore | null = null;

	beforeEach(() => {
		vi.restoreAllMocks();
		MockBroadcastChannel.channels.clear();
		vi.stubGlobal('BroadcastChannel', MockBroadcastChannel);
		apiClient.setToken(null);
		workspaceStore.clear();
		store = new AuthStore();
		secondStore = null;
	});

	afterEach(() => {
		store.destroy();
		secondStore?.destroy();
		MockBroadcastChannel.channels.clear();
		vi.unstubAllGlobals();
	});

	it('should initialize with null session and not authenticated', () => {
		expect(store.user).toBeNull();
		expect(store.accessToken).toBeNull();
		expect(store.isAuthenticated).toBe(false);
		expect(store.isLoading).toBe(false);
		expect(store.hasInitialized).toBe(false);
		expect(store.isInitializing).toBe(false);
	});

	it('should successfully login and store access token in memory', async () => {
		vi.spyOn(apiClient, 'login').mockResolvedValueOnce({
			accessToken: 'mock-jwt-token',
			user: {
				id: 'mock-uuid',
				email: 'test@example.com',
				fullName: 'Test Marketer',
				isEmailVerified: true,
				totpEnabled: false
			}
		});

		const success = await store.login('test@example.com', 'password123');

		expect(success).toBe(true);
		expect(store.isAuthenticated).toBe(true);
		expect(store.user?.email).toBe('test@example.com');
		expect(store.user?.fullName).toBe('Test Marketer');
		expect(store.accessToken).toBe('mock-jwt-token');
		expect(apiClient.getToken()).toBe('mock-jwt-token');
		expect(store.errorMessage).toBeNull();
	});

	it('should handle login error gracefully', async () => {
		vi.spyOn(apiClient, 'login').mockRejectedValueOnce(new Error('Invalid email or password'));

		const success = await store.login('test@example.com', 'wrongpassword');

		expect(success).toBe(false);
		expect(store.isAuthenticated).toBe(false);
		expect(store.errorMessage).toBe('Invalid email or password');
		expect(store.isLoading).toBe(false);
	});

	it('should restore session via refresh cookie on initializeSession and deduplicate concurrent calls', async () => {
		let resolveRefresh!: (val: AuthData | null) => void;
		const tryRefreshSpy = vi.spyOn(apiClient, 'tryRefreshOnce').mockImplementationOnce(
			() =>
				new Promise<AuthData | null>((resolve) => {
					resolveRefresh = resolve;
				})
		);

		const p1 = store.initializeSession();
		const p2 = store.initializeSession();

		expect(store.isInitializing).toBe(true);
		expect(store.hasInitialized).toBe(false);
		expect(tryRefreshSpy).toHaveBeenCalledTimes(1);
		expect(tryRefreshSpy).toHaveBeenCalledWith(null);

		// Simulate session restoration during refresh
		vi.spyOn(apiClient, 'login').mockResolvedValueOnce({
			accessToken: 'refreshed-jwt',
			user: {
				id: 'mock-uuid',
				email: 'restored@example.com',
				fullName: 'Restored User',
				isEmailVerified: false,
				totpEnabled: false
			}
		});
		await store.login('restored@example.com', 'pw');
		resolveRefresh({
			accessToken: 'refreshed-jwt',
			user: {
				id: 'mock-uuid',
				email: 'restored@example.com',
				fullName: 'Restored User',
				isEmailVerified: false,
				totpEnabled: false
			}
		});

		const [ok1, ok2] = await Promise.all([p1, p2]);
		expect(ok1).toBe(true);
		expect(ok2).toBe(true);
		expect(store.isAuthenticated).toBe(true);
		expect(store.hasInitialized).toBe(true);
		expect(store.isInitializing).toBe(false);
		expect(store.user?.email).toBe('restored@example.com');
	});

	it('should mark hasInitialized = true and return false when refresh fails on initializeSession', async () => {
		vi.spyOn(apiClient, 'tryRefreshOnce').mockResolvedValueOnce(null);

		const ok = await store.initializeSession();

		expect(ok).toBe(false);
		expect(store.isAuthenticated).toBe(false);
		expect(store.hasInitialized).toBe(true);
		expect(store.isInitializing).toBe(false);
	});

	it('should handle forgotPassword, resetPassword, and verifyEmail', async () => {
		vi.spyOn(apiClient, 'forgotPassword').mockResolvedValueOnce({
			message: 'If an account exists with that email, a password reset link has been sent.'
		});
		expect(await store.forgotPassword('test@example.com')).toBe(true);
		expect(store.successMessage).toContain('password reset link');

		vi.spyOn(apiClient, 'resetPassword').mockResolvedValueOnce({
			message: 'Password has been reset successfully.'
		});
		expect(await store.resetPassword('reset-tok', 'newPassword123')).toBe(true);
		expect(store.successMessage).toContain('Password has been reset');

		vi.spyOn(apiClient, 'verifyEmail').mockResolvedValueOnce({
			message: 'Email verified successfully'
		});
		expect(await store.verifyEmail('verify-tok')).toBe(true);
		expect(store.successMessage).toBe('Email verified successfully');
	});

	it('should clear session on logout', async () => {
		vi.spyOn(apiClient, 'login').mockResolvedValueOnce({
			accessToken: 'mock-jwt-token',
			user: {
				id: 'mock-uuid',
				email: 'test@example.com',
				fullName: 'Test Marketer',
				isEmailVerified: true,
				totpEnabled: false
			}
		});
		vi.spyOn(apiClient, 'logout').mockResolvedValueOnce({ message: 'Logged out successfully' });

		await store.login('test@example.com', 'password123');
		expect(store.isAuthenticated).toBe(true);

		await store.logout();
		expect(store.isAuthenticated).toBe(false);
		expect(store.user).toBeNull();
		expect(store.accessToken).toBeNull();
	});

	it('should broadcast SESSION_SYNC across two AuthStore instances on login and verifyEmail without re-broadcasting', async () => {
		secondStore = new AuthStore();
		const syncSpy = vi.spyOn(apiClient, 'syncExternalSession');

		const loginData: AuthData = {
			accessToken: 'tab1-jwt',
			user: {
				id: 'user-1',
				email: 'cross@example.com',
				fullName: 'Cross Tab User',
				isEmailVerified: false,
				totpEnabled: false
			}
		};
		vi.spyOn(apiClient, 'login').mockResolvedValueOnce(loginData);

		await store.login('cross@example.com', 'password123');

		// Second tab receives SESSION_SYNC immediately
		expect(secondStore.isAuthenticated).toBe(true);
		expect(secondStore.accessToken).toBe('tab1-jwt');
		expect(secondStore.user?.email).toBe('cross@example.com');
		expect(secondStore.user?.isEmailVerified).toBe(false);
		expect(secondStore.hasInitialized).toBe(true);
		// Called once by tab1 setSession and once by tab2 applyExternalSync (no infinite loop)
		expect(syncSpy).toHaveBeenCalledTimes(2);
		expect(syncSpy).toHaveBeenLastCalledWith(loginData);

		// Verify email in tab1 also syncs updated user to tab2
		vi.spyOn(apiClient, 'verifyEmail').mockResolvedValueOnce({ message: 'Verified' });
		await store.verifyEmail('verify-tok');

		expect(store.user?.isEmailVerified).toBe(true);
		expect(secondStore.user?.isEmailVerified).toBe(true);
	});

	it('should broadcast SESSION_LOGOUT across two AuthStore instances on logout and clear workspaceStore', async () => {
		secondStore = new AuthStore();

		vi.spyOn(apiClient, 'login').mockResolvedValueOnce({
			accessToken: 'shared-jwt',
			user: {
				id: 'user-1',
				email: 'cross@example.com',
				fullName: 'Cross Tab User',
				isEmailVerified: true,
				totpEnabled: false
			}
		});
		await store.login('cross@example.com', 'password123');

		workspaceStore.workspaces = [
			{
				id: 'ws-1',
				name: 'Workspace One',
				slug: 'workspace-one',
				role: 'owner',
				createdAt: '2026-01-01T00:00:00Z'
			}
		];
		workspaceStore.selectWorkspace('ws-1');
		expect(secondStore.isAuthenticated).toBe(true);

		vi.spyOn(apiClient, 'logout').mockResolvedValueOnce({ message: 'Logged out' });
		await store.logout();

		expect(store.isAuthenticated).toBe(false);
		expect(secondStore.isAuthenticated).toBe(false);
		expect(secondStore.user).toBeNull();
		expect(secondStore.accessToken).toBeNull();
		expect(apiClient.getToken()).toBeNull();
		expect(workspaceStore.workspaces).toHaveLength(0);
		expect(workspaceStore.currentWorkspace).toBeNull();
	});

	it('should broadcast SESSION_LOGOUT across tabs on resetPassword', async () => {
		secondStore = new AuthStore();

		vi.spyOn(apiClient, 'login').mockResolvedValueOnce({
			accessToken: 'shared-jwt',
			user: {
				id: 'user-1',
				email: 'cross@example.com',
				fullName: 'Cross Tab User',
				isEmailVerified: true,
				totpEnabled: false
			}
		});
		await store.login('cross@example.com', 'password123');
		expect(secondStore.isAuthenticated).toBe(true);

		vi.spyOn(apiClient, 'resetPassword').mockResolvedValueOnce({
			message: 'Password has been reset successfully.'
		});
		await store.resetPassword('reset-tok', 'newPass123!');

		expect(store.isAuthenticated).toBe(false);
		expect(secondStore.isAuthenticated).toBe(false);
		expect(secondStore.user).toBeNull();
		expect(secondStore.accessToken).toBeNull();
	});

	it('should handle 2FA login challenge and broadcast session once TOTP is verified', async () => {
		secondStore = new AuthStore();

		vi.spyOn(apiClient, 'login').mockResolvedValueOnce({
			mfaRequired: true,
			challengeToken: 'mfa-challenge-jwt'
		});

		const immediateOk = await store.login('2fa@example.com', 'password123');
		expect(immediateOk).toBe(false);
		expect(store.isAuthenticated).toBe(false);
		expect(store.hasPendingMfaChallenge).toBe(true);
		expect(store.mfaChallengeToken).toBe('mfa-challenge-jwt');
		expect(store.errorMessage).toBeNull();

		vi.spyOn(apiClient, 'verifyTwoFactorLogin').mockResolvedValueOnce({
			accessToken: 'mfa-verified-jwt',
			user: {
				id: 'user-mfa',
				email: '2fa@example.com',
				fullName: 'MFA User',
				isEmailVerified: true,
				totpEnabled: true
			}
		});

		const mfaOk = await store.verifyTwoFactorLogin('123456');
		expect(mfaOk).toBe(true);
		expect(store.hasPendingMfaChallenge).toBe(false);
		expect(store.isAuthenticated).toBe(true);
		expect(secondStore.isAuthenticated).toBe(true);
		expect(secondStore.user?.totpEnabled).toBe(true);
	});

	it('should manage 2FA setup, enable, backup code regeneration, and disable lifecycle', async () => {
		vi.spyOn(apiClient, 'login').mockResolvedValueOnce({
			accessToken: 'jwt-1',
			user: {
				id: 'u-1',
				email: 'user@example.com',
				fullName: 'User One',
				isEmailVerified: true,
				totpEnabled: false
			}
		});
		await store.login('user@example.com', 'pw123456');

		vi.spyOn(apiClient, 'getTwoFactorStatus').mockResolvedValueOnce({
			enabled: false,
			backupCodesRemaining: 0
		});
		await store.loadTwoFactorStatus();
		expect(store.twoFactorStatus?.enabled).toBe(false);

		vi.spyOn(apiClient, 'setupTwoFactor').mockResolvedValueOnce({
			secret: 'JBSWY3DPEHPK3PXP',
			otpauthUrl: 'otpauth://totp/MarketingAI:user@example.com?secret=JBSWY3DPEHPK3PXP'
		});
		expect(await store.setupTwoFactor()).toBe(true);
		expect(store.twoFactorSetup?.secret).toBe('JBSWY3DPEHPK3PXP');

		vi.spyOn(apiClient, 'enableTwoFactor').mockResolvedValueOnce({
			enabled: true,
			backupCodes: ['ABCD-1234', 'EFGH-5678']
		});
		expect(await store.enableTwoFactor('654321')).toBe(true);
		expect(store.user?.totpEnabled).toBe(true);
		expect(store.twoFactorSetup).toBeNull();
		expect(store.backupCodes).toEqual(['ABCD-1234', 'EFGH-5678']);
		expect(store.twoFactorStatus?.backupCodesRemaining).toBe(2);

		vi.spyOn(apiClient, 'regenerateBackupCodes').mockResolvedValueOnce({
			enabled: true,
			backupCodes: ['ZZZZ-9999']
		});
		expect(await store.regenerateBackupCodes('654321')).toBe(true);
		expect(store.backupCodes).toEqual(['ZZZZ-9999']);

		vi.spyOn(apiClient, 'disableTwoFactor').mockResolvedValueOnce({
			message: 'Two-factor authentication has been disabled'
		});
		expect(await store.disableTwoFactor('pw123456', '654321')).toBe(true);
		expect(store.user?.totpEnabled).toBe(false);
		expect(store.twoFactorStatus?.enabled).toBe(false);
		expect(store.backupCodes).toBeNull();
	});

	it('should discover OAuth providers, complete login/MFA callbacks, and manage linked identities', async () => {
		secondStore = new AuthStore();

		vi.spyOn(apiClient, 'listOAuthProviders').mockResolvedValueOnce([
			{ provider: 'google', displayName: 'Google', mode: 'mock' },
			{ provider: 'facebook', displayName: 'Facebook', mode: 'mock' }
		]);
		await store.loadOAuthProviders();
		expect(store.oauthProviders).toHaveLength(2);

		vi.spyOn(apiClient, 'startOAuth').mockResolvedValueOnce({
			authUrl: 'http://localhost:5173/oauth/callback/google?code=mock_google_demo&state=s1',
			provider: 'google',
			mode: 'mock'
		});
		const start = await store.startOAuth('google', 'login', '/overview');
		expect(start?.provider).toBe('google');

		vi.spyOn(apiClient, 'completeOAuthCallback').mockResolvedValueOnce({
			intent: 'login',
			accessToken: 'oauth-jwt-1',
			safeRedirect: '/overview',
			user: {
				id: 'u-oauth',
				email: 'oauth@acme.com',
				fullName: 'OAuth User',
				isEmailVerified: true,
				totpEnabled: false
			}
		});
		const cb = await store.completeOAuthCallback('google', 'mock_google_demo', 's1');
		expect(cb?.safeRedirect).toBe('/overview');
		expect(store.isAuthenticated).toBe(true);
		expect(secondStore.isAuthenticated).toBe(true);

		// Linking & unlinking identity updates identitiesState
		vi.spyOn(apiClient, 'completeOAuthCallback').mockResolvedValueOnce({
			intent: 'link',
			linkedProvider: 'facebook',
			safeRedirect: '/ws/security'
		});
		vi.spyOn(apiClient, 'listIdentities').mockResolvedValueOnce({
			hasPassword: false,
			identities: [
				{
					id: 'id-1',
					provider: 'google',
					providerEmail: 'oauth@acme.com',
					createdAt: '2026-12-03T10:00:00Z'
				},
				{
					id: 'id-2',
					provider: 'facebook',
					providerEmail: 'fb@acme.com',
					createdAt: '2026-12-03T10:01:00Z'
				}
			]
		});
		const linkRes = await store.completeOAuthCallback('facebook', 'mock_facebook_demo', 's2');
		expect(linkRes?.linkedProvider).toBe('facebook');
		expect(store.identitiesState?.identities).toHaveLength(2);

		vi.spyOn(apiClient, 'unlinkIdentity').mockResolvedValueOnce({
			message: 'Connected account unlinked'
		});
		vi.spyOn(apiClient, 'listIdentities').mockResolvedValueOnce({
			hasPassword: false,
			identities: [
				{
					id: 'id-2',
					provider: 'facebook',
					providerEmail: 'fb@acme.com',
					createdAt: '2026-12-03T10:01:00Z'
				}
			]
		});
		expect(await store.unlinkIdentity('google')).toBe(true);
		expect(store.identitiesState?.identities).toHaveLength(1);
	});
});
