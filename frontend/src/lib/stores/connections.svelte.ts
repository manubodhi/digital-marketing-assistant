import {
	apiClient,
	type ConnectAccountRequest,
	type RefreshAccountRequest,
	type SocialAccountDTO
} from '$lib/api/client';

export type SocialPlatform = 'meta' | 'instagram' | 'google_ads' | 'whatsapp';

export const SOCIAL_PLATFORMS: {
	id: SocialPlatform;
	name: string;
	description: string;
	accountIdLabel: string;
	placeholderId: string;
}[] = [
	{
		id: 'meta',
		name: 'Meta (Facebook Pages)',
		description: 'Publish organic posts, Reels, and run Meta Traffic & Lead ads.',
		accountIdLabel: 'Facebook Page ID',
		placeholderId: '1048592038412'
	},
	{
		id: 'instagram',
		name: 'Instagram Business',
		description: 'Auto-publish feed posters, carousels, and vertical Reels.',
		accountIdLabel: 'IG Business Account ID',
		placeholderId: '17841405793187218'
	},
	{
		id: 'google_ads',
		name: 'Google Ads',
		description: 'Sync Search & Performance Max campaigns cleanly.',
		accountIdLabel: 'Customer ID',
		placeholderId: '123-456-7890'
	},
	{
		id: 'whatsapp',
		name: 'WhatsApp Business Cloud API',
		description: 'Click-to-WhatsApp ads, instant lead alerts & auto-replies.',
		accountIdLabel: 'Phone Number ID',
		placeholderId: '2849102938471'
	}
];

export class ConnectionsStore {
	accounts = $state<SocialAccountDTO[]>([]);
	isLoading = $state<boolean>(false);
	isMutating = $state<boolean>(false);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	private loadRequestToken = 0;

	expiringAlertCount = $derived<number>(
		this.accounts.filter((a) => a.healthStatus === 'expiring_soon' || a.healthStatus === 'expired').length
	);

	clear(): void {
		this.loadRequestToken++;
		this.accounts = [];
		this.isLoading = false;
		this.isMutating = false;
		this.errorMessage = null;
		this.successMessage = null;
	}

	clearMessages(): void {
		this.errorMessage = null;
		this.successMessage = null;
	}

	async loadConnections(workspaceId: string): Promise<SocialAccountDTO[]> {
		const token = ++this.loadRequestToken;
		this.isLoading = true;
		this.errorMessage = null;

		try {
			const list = await apiClient.listConnections(workspaceId);
			if (token !== this.loadRequestToken) return [];
			this.accounts = list;
			return list;
		} catch (err) {
			if (token === this.loadRequestToken) {
				this.errorMessage = (err as Error).message;
			}
			return [];
		} finally {
			if (token === this.loadRequestToken) {
				this.isLoading = false;
			}
		}
	}

	async connect(workspaceId: string, input: ConnectAccountRequest): Promise<SocialAccountDTO | null> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const connected = await apiClient.connectAccount(workspaceId, input);
			this.accounts = [connected, ...this.accounts.filter((a) => a.id !== connected.id)];
			this.successMessage = `Connected ${connected.accountName} (${connected.platform}).`;
			return connected;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async refresh(
		workspaceId: string,
		connectionId: string,
		input: RefreshAccountRequest
	): Promise<SocialAccountDTO | null> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const updated = await apiClient.refreshConnection(workspaceId, connectionId, input);
			this.accounts = this.accounts.map((a) => (a.id === updated.id ? updated : a));
			this.successMessage = `Token refreshed for ${updated.accountName}.`;
			return updated;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async disconnect(workspaceId: string, connectionId: string): Promise<boolean> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			await apiClient.disconnectAccount(workspaceId, connectionId);
			this.accounts = this.accounts.filter((a) => a.id !== connectionId);
			this.successMessage = 'Account disconnected.';
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isMutating = false;
		}
	}
}

export const connectionsStore = new ConnectionsStore();
