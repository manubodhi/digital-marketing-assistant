import {
	apiClient,
	type CreativeDTO,
	type GenerateCreativeRequest,
	type UpsertWorkspaceAIConfigRequest,
	type WorkspaceAIConfigDTO
} from '$lib/api/client';

export type CreativePresetId = 'diwali' | 'new_year' | 'flash_sale' | 'product_launch' | 'custom';
export type CreativeAspectRatio = '1:1' | '4:5' | '9:16' | '16:9';
export type CreativeMediaType = 'poster' | 'reel';

export interface CreativePresetOption {
	id: CreativePresetId;
	label: string;
	badge: string;
	defaultPrompt: string;
}

export const CREATIVE_PRESETS: CreativePresetOption[] = [
	{
		id: 'diwali',
		label: 'Diwali Festival',
		badge: 'Festive',
		defaultPrompt: 'Warm celebratory Diwali studio poster featuring glowing diyas and festive offer highlights.'
	},
	{
		id: 'new_year',
		label: 'New Year Drop',
		badge: 'Seasonal',
		defaultPrompt: 'Modern New Year campaign visual with clean editorial confetti accents and fresh beginnings.'
	},
	{
		id: 'flash_sale',
		label: 'Flash Sale',
		badge: 'Promo',
		defaultPrompt: 'High-contrast 48-hour flash sale creative highlighting limited-time savings.'
	},
	{
		id: 'product_launch',
		label: 'Product Launch',
		badge: 'Spotlight',
		defaultPrompt: 'Clean hero product spotlight backdrop with soft depth lighting and launch announcement framing.'
	},
	{
		id: 'custom',
		label: 'Daily / Custom',
		badge: 'Everyday',
		defaultPrompt: 'Engaging daily social post highlighting our signature quality and brand story.'
	}
];

export const CREATIVE_ASPECT_RATIOS: { value: CreativeAspectRatio; label: string; hint: string }[] = [
	{ value: '1:1', label: '1:1 Square', hint: 'Instagram & Facebook Feed (1080×1080)' },
	{ value: '4:5', label: '4:5 Portrait', hint: 'High-engagement Feed Poster (1080×1350)' },
	{ value: '9:16', label: '9:16 Vertical', hint: 'Instagram Reels & Stories (1080×1920)' },
	{ value: '16:9', label: '16:9 Wide', hint: 'YouTube, X & Web Banners (1920×1080)' }
];

export class CreativesStore {
	creatives = $state<CreativeDTO[]>([]);
	aiConfig = $state<WorkspaceAIConfigDTO | null>(null);
	selectedId = $state<string | null>(null);
	isLoading = $state<boolean>(false);
	isGenerating = $state<boolean>(false);
	isSavingAIConfig = $state<boolean>(false);
	deletingId = $state<string | null>(null);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	private loadRequestToken = 0;
	private pollTimer: ReturnType<typeof setInterval> | null = null;
	private activePollWorkspaceId: string | null = null;
	private pollIntervalMs: number;

	constructor(pollIntervalMs = 1500) {
		this.pollIntervalMs = pollIntervalMs;
	}

	selectedCreative = $derived<CreativeDTO | null>(
		this.creatives.find((c) => c.id === this.selectedId) ?? this.creatives[0] ?? null
	);

	generatingCount = $derived<number>(
		this.creatives.filter((c) => c.status === 'generating').length
	);

	clear(): void {
		this.stopPolling();
		this.loadRequestToken++;
		this.creatives = [];
		this.aiConfig = null;
		this.selectedId = null;
		this.isLoading = false;
		this.isGenerating = false;
		this.isSavingAIConfig = false;
		this.deletingId = null;
		this.errorMessage = null;
		this.successMessage = null;
	}

	clearMessages(): void {
		this.errorMessage = null;
		this.successMessage = null;
	}

	selectCreative(id: string): void {
		this.selectedId = id;
	}

	stopPolling(): void {
		if (this.pollTimer !== null) {
			clearInterval(this.pollTimer);
			this.pollTimer = null;
		}
		this.activePollWorkspaceId = null;
	}

	async loadCreatives(workspaceId: string): Promise<CreativeDTO[]> {
		const token = ++this.loadRequestToken;
		this.stopPolling();
		this.isLoading = true;
		this.errorMessage = null;

		try {
			const list = await apiClient.listCreatives(workspaceId);
			if (token !== this.loadRequestToken) {
				return [];
			}
			this.creatives = list;
			if (list.length > 0 && !list.some((c) => c.id === this.selectedId)) {
				this.selectedId = list[0].id;
			}
			if (list.some((c) => c.status === 'generating')) {
				this.ensurePolling(workspaceId);
			}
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

	async generateCreative(
		workspaceId: string,
		input: GenerateCreativeRequest
	): Promise<CreativeDTO | null> {
		this.isGenerating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const created = await apiClient.generateCreative(workspaceId, {
				...input,
				prompt: input.prompt.trim()
			});
			this.creatives = [created, ...this.creatives.filter((c) => c.id !== created.id)];
			this.selectedId = created.id;

			if (created.status === 'generating') {
				this.successMessage = 'Reel generation started — rendering video and cover frame.';
				this.ensurePolling(workspaceId);
			} else {
				this.successMessage = 'Creative poster & copy variants generated.';
			}
			return created;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isGenerating = false;
		}
	}

	async pollPending(workspaceId: string): Promise<void> {
		const pending = this.creatives.filter((c) => c.status === 'generating');
		if (pending.length === 0) {
			this.stopPolling();
			return;
		}

		await Promise.all(
			pending.map(async (item) => {
				try {
					const fresh = await apiClient.getCreative(workspaceId, item.id);
					this.creatives = this.creatives.map((c) => (c.id === fresh.id ? fresh : c));
					if (fresh.status === 'ready' && this.selectedId === fresh.id) {
						this.successMessage =
							fresh.mediaType === 'reel' ? 'Reel video is ready to preview.' : 'Creative ready.';
					} else if (fresh.status === 'failed' && this.selectedId === fresh.id) {
						this.errorMessage = fresh.errorMessage || 'Reel rendering failed.';
					}
				} catch {
					// Transient network hiccup keeps item polling until next tick
				}
			})
		);

		if (!this.creatives.some((c) => c.status === 'generating')) {
			this.stopPolling();
		}
	}

	async deleteCreative(workspaceId: string, creativeId: string): Promise<boolean> {
		this.deletingId = creativeId;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			await apiClient.deleteCreative(workspaceId, creativeId);
			this.creatives = this.creatives.filter((c) => c.id !== creativeId);
			if (this.selectedId === creativeId) {
				this.selectedId = this.creatives[0]?.id ?? null;
			}
			if (!this.creatives.some((c) => c.status === 'generating')) {
				this.stopPolling();
			}
			this.successMessage = 'Creative removed.';
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.deletingId = null;
		}
	}

	async loadAIConfig(workspaceId: string): Promise<WorkspaceAIConfigDTO | null> {
		try {
			const cfg = await apiClient.getWorkspaceAIConfig(workspaceId);
			this.aiConfig = cfg;
			return cfg;
		} catch {
			return null;
		}
	}

	async saveAIConfig(
		workspaceId: string,
		input: UpsertWorkspaceAIConfigRequest
	): Promise<WorkspaceAIConfigDTO | null> {
		this.isSavingAIConfig = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const saved = await apiClient.upsertWorkspaceAIConfig(workspaceId, input);
			this.aiConfig = saved;
			this.successMessage = `Workspace BYOK key saved (${saved.provider}).`;
			return saved;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isSavingAIConfig = false;
		}
	}

	async removeAIConfig(workspaceId: string): Promise<boolean> {
		this.isSavingAIConfig = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			await apiClient.deleteWorkspaceAIConfig(workspaceId);
			await this.loadAIConfig(workspaceId);
			this.successMessage = 'Removed custom AI key; reverted to platform defaults.';
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isSavingAIConfig = false;
		}
	}

	private ensurePolling(workspaceId: string): void {
		if (this.pollTimer !== null && this.activePollWorkspaceId === workspaceId) {
			return;
		}
		this.stopPolling();
		this.activePollWorkspaceId = workspaceId;
		this.pollTimer = setInterval(() => {
			void this.pollPending(workspaceId);
		}, this.pollIntervalMs);
	}
}

export const creativesStore = new CreativesStore();
