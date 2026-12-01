import { apiClient, type UserDTO } from '$lib/api/client';

export type User = UserDTO;

export class AuthStore {
	user = $state<User | null>(null);
	accessToken = $state<string | null>(null);
	isLoading = $state<boolean>(false);
	isInitializing = $state<boolean>(false);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	isAuthenticated = $derived<boolean>(this.user !== null && this.accessToken !== null);

	private initPromise: Promise<boolean> | null = null;

	constructor() {
		// Wire automatic 401 refresh & expiration callbacks to keep accessToken strictly in memory
		apiClient.setSessionHandlers(
			(data) => this.setSession(data.accessToken, data.user),
			() => this.clearLocalSession()
		);
	}

	async initializeSession(): Promise<boolean> {
		if (this.isAuthenticated) {
			return true;
		}
		if (this.initPromise) {
			return this.initPromise;
		}

		this.isInitializing = true;
		this.initPromise = (async () => {
			const refreshed = await apiClient.tryRefreshOnce();
			this.isInitializing = false;
			this.initPromise = null;
			return refreshed !== null;
		})();

		return this.initPromise;
	}

	async register(email: string, password: string, fullName: string): Promise<boolean> {
		this.isLoading = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const res = await apiClient.register(email, password, fullName);
			this.setSession(res.accessToken, res.user);
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isLoading = false;
		}
	}

	async login(email: string, password: string): Promise<boolean> {
		this.isLoading = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const res = await apiClient.login(email, password);
			this.setSession(res.accessToken, res.user);
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isLoading = false;
		}
	}

	async forgotPassword(email: string): Promise<boolean> {
		this.isLoading = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const res = await apiClient.forgotPassword(email);
			this.successMessage = res.message;
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isLoading = false;
		}
	}

	async resetPassword(token: string, newPassword: string): Promise<boolean> {
		this.isLoading = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const res = await apiClient.resetPassword(token, newPassword);
			this.successMessage = res.message;
			this.clearLocalSession();
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isLoading = false;
		}
	}

	async verifyEmail(token: string): Promise<boolean> {
		this.isLoading = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const res = await apiClient.verifyEmail(token);
			this.successMessage = res.message;
			if (this.user) {
				this.user = { ...this.user, isEmailVerified: true };
			}
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isLoading = false;
		}
	}

	async resendVerification(): Promise<boolean> {
		this.isLoading = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const res = await apiClient.resendVerification();
			this.successMessage = res.message;
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isLoading = false;
		}
	}

	async logout(): Promise<void> {
		try {
			await apiClient.logout();
		} catch {
			// Best-effort revocation; always clear local state
		} finally {
			this.clearLocalSession();
		}
	}

	clearMessages(): void {
		this.errorMessage = null;
		this.successMessage = null;
	}

	private clearLocalSession(): void {
		this.user = null;
		this.accessToken = null;
		this.errorMessage = null;
		apiClient.setToken(null);
	}

	private setSession(token: string, user: User): void {
		this.accessToken = token;
		this.user = user;
		apiClient.setToken(token);
	}
}

export const authStore = new AuthStore();
