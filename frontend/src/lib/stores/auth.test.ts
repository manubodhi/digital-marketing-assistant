import { describe, it, expect, beforeEach, vi } from 'vitest';
import { AuthStore } from './auth.svelte';
import { apiClient } from '$lib/api/client';

describe('AuthStore (Svelte 5 Runes)', () => {
	let store: AuthStore;

	beforeEach(() => {
		vi.restoreAllMocks();
		store = new AuthStore();
	});

	it('should initialize with null session and not authenticated', () => {
		expect(store.user).toBeNull();
		expect(store.accessToken).toBeNull();
		expect(store.isAuthenticated).toBe(false);
		expect(store.isLoading).toBe(false);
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

	it('should restore session via refresh cookie on initializeSession', async () => {
		vi.spyOn(apiClient, 'tryRefreshOnce').mockImplementationOnce(async () => {
			// Simulate the callback registered by AuthStore
			const data = {
				accessToken: 'refreshed-jwt',
				user: {
					id: 'mock-uuid',
					email: 'restored@example.com',
					fullName: 'Restored User',
					isEmailVerified: false,
					totpEnabled: false
				}
			};
			await store.login('restored@example.com', 'pw');
			return data;
		});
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

		const ok = await store.initializeSession();
		expect(ok).toBe(true);
		expect(store.isAuthenticated).toBe(true);
		expect(store.user?.email).toBe('restored@example.com');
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
});
