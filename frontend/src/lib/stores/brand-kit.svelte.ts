import {
	apiClient,
	type BrandKitColors,
	type BrandKitDTO,
	type BrandKitFonts,
	type UpsertBrandKitRequest
} from '$lib/api/client';

export const DEFAULT_BRAND_COLORS: BrandKitColors = {
	primary: '#6366f1',
	secondary: '#0f172a',
	accent: '#f59e0b'
};

export const DEFAULT_BRAND_FONTS: BrandKitFonts = {
	heading: 'Inter',
	body: 'Inter'
};

export const BRAND_VOICE_OPTIONS = [
	{ value: 'Professional', label: 'Professional — Clear, authoritative & trustworthy' },
	{ value: 'Friendly', label: 'Friendly — Warm, conversational & approachable' },
	{ value: 'Bold', label: 'Bold — Energetic, confident & direct' },
	{ value: 'Playful', label: 'Playful — Witty, vibrant & expressive' },
	{ value: 'Luxury', label: 'Luxury — Refined, poised & editorial' },
	{ value: 'Minimalist', label: 'Minimalist — Crisp, calm & uncluttered' }
] as const;

export const BRAND_FONT_OPTIONS = [
	{ value: 'Inter', label: 'Inter' },
	{ value: 'Plus Jakarta Sans', label: 'Plus Jakarta Sans' },
	{ value: 'Outfit', label: 'Outfit' },
	{ value: 'DM Sans', label: 'DM Sans' },
	{ value: 'Space Grotesk', label: 'Space Grotesk' },
	{ value: 'Playfair Display', label: 'Playfair Display' }
] as const;

export class BrandKitStore {
	brandKit = $state<BrandKitDTO | null>(null);
	isLoading = $state<boolean>(false);
	isSaving = $state<boolean>(false);
	isUploadingLogo = $state<boolean>(false);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	private loadRequestToken = 0;

	isConfigured = $derived<boolean>(Boolean(this.brandKit?.isConfigured));

	clear(): void {
		this.loadRequestToken++;
		this.brandKit = null;
		this.isLoading = false;
		this.isSaving = false;
		this.isUploadingLogo = false;
		this.errorMessage = null;
		this.successMessage = null;
	}

	clearMessages(): void {
		this.errorMessage = null;
		this.successMessage = null;
	}

	async loadBrandKit(workspaceId: string): Promise<BrandKitDTO | null> {
		const requestToken = ++this.loadRequestToken;
		this.isLoading = true;
		this.errorMessage = null;

		try {
			const data = await apiClient.getBrandKit(workspaceId);
			if (requestToken !== this.loadRequestToken) {
				return null;
			}
			this.brandKit = data;
			return data;
		} catch (err) {
			if (requestToken === this.loadRequestToken) {
				this.errorMessage = (err as Error).message;
			}
			return null;
		} finally {
			if (requestToken === this.loadRequestToken) {
				this.isLoading = false;
			}
		}
	}

	async saveBrandKit(workspaceId: string, input: UpsertBrandKitRequest): Promise<BrandKitDTO | null> {
		this.isSaving = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const saved = await apiClient.upsertBrandKit(workspaceId, {
				...input,
				brandName: input.brandName.trim(),
				industry: input.industry?.trim() || 'General',
				brandVoice: input.brandVoice?.trim() || 'Professional'
			});
			this.brandKit = saved;
			this.successMessage = 'Brand kit saved.';
			return saved;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isSaving = false;
		}
	}

	async uploadLogo(workspaceId: string, file: File): Promise<string | null> {
		this.isUploadingLogo = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const { logoUrl } = await apiClient.uploadBrandKitLogo(workspaceId, file);
			if (this.brandKit && this.brandKit.workspaceId === workspaceId) {
				this.brandKit = {
					...this.brandKit,
					logoUrl
				};
			} else {
				this.brandKit = {
					workspaceId,
					isConfigured: false,
					brandName: '',
					industry: 'General',
					colors: { ...DEFAULT_BRAND_COLORS },
					logoUrl,
					brandVoice: 'Professional',
					fonts: { ...DEFAULT_BRAND_FONTS }
				};
			}
			this.successMessage = 'Logo uploaded.';
			return logoUrl;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isUploadingLogo = false;
		}
	}
}

export const brandKitStore = new BrandKitStore();
