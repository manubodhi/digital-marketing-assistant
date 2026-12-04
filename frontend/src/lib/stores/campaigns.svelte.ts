import {
	apiClient,
	type CampaignDTO,
	type CreateCampaignRequest
} from '$lib/api/client';

export type AdChannel = 'meta' | 'google' | 'whatsapp';

export const AD_CHANNEL_OPTIONS: {
	id: AdChannel;
	name: string;
	objectives: { value: string; label: string }[];
}[] = [
	{
		id: 'meta',
		name: 'Meta Ads (Facebook & Instagram)',
		objectives: [
			{ value: 'traffic', label: 'Website Traffic' },
			{ value: 'lead_gen', label: 'Instant Lead Generation' }
		]
	},
	{
		id: 'google',
		name: 'Google Ads',
		objectives: [
			{ value: 'search', label: 'Google Search' },
			{ value: 'pmax', label: 'Performance Max (PMax)' }
		]
	},
	{
		id: 'whatsapp',
		name: 'WhatsApp Ads (Click-to-WhatsApp)',
		objectives: [{ value: 'click_to_whatsapp', label: 'Click-to-WhatsApp Chat' }]
	}
];

export class CampaignsStore {
	campaigns = $state<CampaignDTO[]>([]);
	isLoading = $state<boolean>(false);
	isMutating = $state<boolean>(false);
	actionId = $state<string | null>(null);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	private loadRequestToken = 0;

	activeCount = $derived<number>(this.campaigns.filter((c) => c.status === 'active').length);
	totalDailyBudget = $derived<number>(
		this.campaigns
			.filter((c) => c.status === 'active')
			.reduce((sum, c) => sum + c.dailyBudget, 0)
	);

	clear(): void {
		this.loadRequestToken++;
		this.campaigns = [];
		this.isLoading = false;
		this.isMutating = false;
		this.actionId = null;
		this.errorMessage = null;
		this.successMessage = null;
	}

	clearMessages(): void {
		this.errorMessage = null;
		this.successMessage = null;
	}

	async loadCampaigns(workspaceId: string): Promise<CampaignDTO[]> {
		const token = ++this.loadRequestToken;
		this.isLoading = true;
		this.errorMessage = null;

		try {
			const list = await apiClient.listCampaigns(workspaceId);
			if (token !== this.loadRequestToken) return [];
			this.campaigns = list;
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

	async createCampaign(workspaceId: string, input: CreateCampaignRequest): Promise<CampaignDTO | null> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const created = await apiClient.createCampaign(workspaceId, input);
			this.campaigns = [created, ...this.campaigns.filter((c) => c.id !== created.id)];
			this.successMessage =
				created.status === 'active'
					? `Campaign "${created.campaignName}" launched.`
					: `Campaign "${created.campaignName}" saved as draft.`;
			return created;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async launch(workspaceId: string, campaignId: string): Promise<CampaignDTO | null> {
		return this.runAction(workspaceId, campaignId, () => apiClient.launchCampaign(workspaceId, campaignId), 'Campaign launched.');
	}

	async pause(workspaceId: string, campaignId: string): Promise<CampaignDTO | null> {
		return this.runAction(workspaceId, campaignId, () => apiClient.pauseCampaign(workspaceId, campaignId), 'Campaign paused.');
	}

	async resume(workspaceId: string, campaignId: string): Promise<CampaignDTO | null> {
		return this.runAction(workspaceId, campaignId, () => apiClient.resumeCampaign(workspaceId, campaignId), 'Campaign resumed.');
	}

	async deleteCampaign(workspaceId: string, campaignId: string): Promise<boolean> {
		this.actionId = campaignId;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			await apiClient.deleteCampaign(workspaceId, campaignId);
			this.campaigns = this.campaigns.filter((c) => c.id !== campaignId);
			this.successMessage = 'Campaign deleted.';
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.actionId = null;
		}
	}

	private async runAction(
		_workspaceId: string,
		campaignId: string,
		fn: () => Promise<CampaignDTO>,
		successMsg: string
	): Promise<CampaignDTO | null> {
		this.actionId = campaignId;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const updated = await fn();
			this.campaigns = this.campaigns.map((c) => (c.id === updated.id ? updated : c));
			this.successMessage = successMsg;
			return updated;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.actionId = null;
		}
	}
}

export const campaignsStore = new CampaignsStore();
