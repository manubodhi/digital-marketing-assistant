import { apiClient, type AuthData, type UserDTO } from '$lib/api/client';
import { workspaceStore } from './workspace.svelte';

export type User = UserDTO;

export type AuthBroadcastMessage =
	| { type: 'SESSION_SYNC'; payload: AuthData }
	| { type: 'SESSION_LOGOUT' };

const AUTH_CHANNEL_NAME = 'dma_auth';

export class AuthStore {
	user = $state<User | null>(null);
	accessToken = $state<string | null>(null);
	isLoading = $state<boolean>(false);
	isInitializing = $state<boolean>(false);
	hasInitialized = $state<boolean>(false);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	isAuthenticated = $derived<boolean>(this.user !== null && this.accessToken !== null);

	private initPromise: Promise<boolean> | null = null;
	private channel: BroadcastChannel | null = null;

	constructor() {
		// Wire automatic 401 refresh & expiration callbacks to keep accessToken strictly in memory
		apiClient.setSessionHandlers(
			(data) => this.setSession(data.accessToken, data.user, true),
			() => {
				this.clearLocalSession(true);
				workspaceStore.clear();
			}
		);

		if (typeof BroadcastChannel !== 'undefined') {
			this.channel = new BroadcastChannel(AUTH_CHANNEL_NAME);
			this.channel.onmessage = (event: MessageEvent<AuthBroadcastMessage>) => {
				const msg = event.data;
				if (!msg || typeof msg !== 'object') return;

				if (
					msg.type === 'SESSION_SYNC' &&
					msg.payload &&
					typeof msg.payload.accessToken === 'string' &&
					msg.payload.user &&
					typeof msg.payload.user.id === 'string'
				) {
					this.applyExternalSync(msg.payload);
				} else if (msg.type === 'SESSION_LOGOUT') {
					this.clearLocalSession(false);
					workspaceStore.clear();
				}
			};
		}
	}

	destroy(): void {
		if (this.channel) {
			this.channel.onmessage = null;
			this.channel.close();
			this.channel = null;
		}
	}

	async initializeSession(): Promise<boolean> {
		if (this.isAuthenticated) {
			this.hasInitialized = true;
			return true;
		}
		if (this.initPromise) {
			return this.initPromise;
		}

		this.isInitializing = true;
		this.initPromise = (async () => {
			try {
				await apiClient.tryRefreshOnce(null);
				return this.isAuthenticated;
			} finally {
				this.hasInitialized = true;
				this.isInitializing = false;
				this.initPromise = null;
			}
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
			this.clearLocalSession(true);
			workspaceStore.clear();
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
				const updatedUser: User = { ...this.user, isEmailVerified: true };
				if (this.accessToken) {
					this.setSession(this.accessToken, updatedUser, true);
				} else {
					this.user = updatedUser;
				}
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
			this.clearLocalSession(true);
			workspaceStore.clear();
		}
	}

	clearMessages(): void {
		this.errorMessage = null;
		this.successMessage = null;
	}

	private clearLocalSession(broadcast = true): void {
		this.user = null;
		this.accessToken = null;
		this.errorMessage = null;
		apiClient.setToken(null);
		if (broadcast) {
			this.broadcastMessage({ type: 'SESSION_LOGOUT' });
		}
	}

	private setSession(token: string, user: User, broadcast = true): void {
		const payload: AuthData = { accessToken: token, user };
		this.accessToken = token;
		this.user = user;
		this.hasInitialized = true;
		apiClient.syncExternalSession(payload);
		if (broadcast) {
			this.broadcastMessage({ type: 'SESSION_SYNC', payload });
		}
	}

	private applyExternalSync(payload: AuthData): void {
		if (this.user?.id && this.user.id !== payload.user.id) {
			workspaceStore.clear();
		}
		this.accessToken = payload.accessToken;
		this.user = payload.user;
		this.hasInitialized = true;
		this.isInitializing = false;
		apiClient.syncExternalSession(payload);
	}

	private broadcastMessage(message: AuthBroadcastMessage): void {
		try {
			this.channel?.postMessage(message);
		} catch {
			// Ignore if channel is closed
		}
	}
}

export const authStore = new AuthStore();
