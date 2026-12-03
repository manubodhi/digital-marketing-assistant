import { describe, it, expect, beforeEach, vi } from 'vitest';
import { BrandKitStore, DEFAULT_BRAND_COLORS, DEFAULT_BRAND_FONTS } from './brand-kit.svelte';
import { apiClient, type BrandKitDTO } from '$lib/api/client';

describe('BrandKitStore (Svelte 5 Runes)', () => {
	let store: BrandKitStore;
	const wsId = 'ws-1111-2222-3333-444444444444';

	beforeEach(() => {
		vi.restoreAllMocks();
		store = new BrandKitStore();
	});

	it('should initialize with empty brand kit state', () => {
		expect(store.brandKit).toBeNull();
		expect(store.isConfigured).toBe(false);
		expect(store.isLoading).toBe(false);
		expect(store.isSaving).toBe(false);
		expect(store.isUploadingLogo).toBe(false);
		expect(store.errorMessage).toBeNull();
		expect(store.successMessage).toBeNull();
	});

	it('should load an unconfigured default template cleanly', async () => {
		const mockUnconfigured: BrandKitDTO = {
			workspaceId: wsId,
			isConfigured: false,
			brandName: '',
			industry: 'General',
			colors: { ...DEFAULT_BRAND_COLORS },
			brandVoice: 'Professional',
			fonts: { ...DEFAULT_BRAND_FONTS }
		};

		vi.spyOn(apiClient, 'getBrandKit').mockResolvedValueOnce(mockUnconfigured);

		const result = await store.loadBrandKit(wsId);

		expect(result).toEqual(mockUnconfigured);
		expect(store.brandKit).toEqual(mockUnconfigured);
		expect(store.isConfigured).toBe(false);
		expect(store.isLoading).toBe(false);
		expect(store.errorMessage).toBeNull();
	});

	it('should capture error message if loadBrandKit fails', async () => {
		vi.spyOn(apiClient, 'getBrandKit').mockRejectedValueOnce(new Error('Workspace access denied'));

		const result = await store.loadBrandKit(wsId);

		expect(result).toBeNull();
		expect(store.brandKit).toBeNull();
		expect(store.errorMessage).toBe('Workspace access denied');
		expect(store.isLoading).toBe(false);
	});

	it('should save and persist brand kit settings', async () => {
		const savedDTO: BrandKitDTO = {
			id: 'bk-1',
			workspaceId: wsId,
			isConfigured: true,
			brandName: 'Acme Studio',
			industry: 'SaaS',
			colors: { primary: '#2563eb', secondary: '#1e293b', accent: '#f97316' },
			logoUrl: '/uploads/workspaces/ws-1/brand-kit/logo.png',
			brandVoice: 'Bold',
			fonts: { heading: 'Outfit', body: 'Inter' },
			updatedAt: '2026-12-03T12:00:00Z'
		};

		const upsertSpy = vi.spyOn(apiClient, 'upsertBrandKit').mockResolvedValueOnce(savedDTO);

		const result = await store.saveBrandKit(wsId, {
			brandName: '  Acme Studio  ',
			industry: '  SaaS ',
			colors: { primary: '#2563eb', secondary: '#1e293b', accent: '#f97316' },
			logoUrl: '/uploads/workspaces/ws-1/brand-kit/logo.png',
			brandVoice: 'Bold',
			fonts: { heading: 'Outfit', body: 'Inter' }
		});

		expect(upsertSpy).toHaveBeenCalledWith(wsId, {
			brandName: 'Acme Studio',
			industry: 'SaaS',
			colors: { primary: '#2563eb', secondary: '#1e293b', accent: '#f97316' },
			logoUrl: '/uploads/workspaces/ws-1/brand-kit/logo.png',
			brandVoice: 'Bold',
			fonts: { heading: 'Outfit', body: 'Inter' }
		});
		expect(result).toEqual(savedDTO);
		expect(store.brandKit).toEqual(savedDTO);
		expect(store.isConfigured).toBe(true);
		expect(store.successMessage).toBe('Brand kit saved.');
		expect(store.isSaving).toBe(false);
	});

	it('should capture error message if saveBrandKit fails', async () => {
		vi.spyOn(apiClient, 'upsertBrandKit').mockRejectedValueOnce(
			new Error('brand colors must be valid 6-digit hex codes')
		);

		const result = await store.saveBrandKit(wsId, {
			brandName: 'Acme',
			colors: { primary: 'bad', secondary: '#0f172a', accent: '#f59e0b' }
		});

		expect(result).toBeNull();
		expect(store.errorMessage).toBe('brand colors must be valid 6-digit hex codes');
		expect(store.isSaving).toBe(false);
	});

	it('should upload logo and sync logoUrl onto loaded brand kit', async () => {
		store.brandKit = {
			workspaceId: wsId,
			isConfigured: false,
			brandName: 'Acme',
			industry: 'General',
			colors: { ...DEFAULT_BRAND_COLORS },
			brandVoice: 'Professional',
			fonts: { ...DEFAULT_BRAND_FONTS }
		};

		const uploadedUrl = `/uploads/workspaces/${wsId}/brand-kit/logo-123.png`;
		const uploadSpy = vi
			.spyOn(apiClient, 'uploadBrandKitLogo')
			.mockResolvedValueOnce({ logoUrl: uploadedUrl });

		const file = new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], 'logo.png', {
			type: 'image/png'
		});

		const logoUrl = await store.uploadLogo(wsId, file);

		expect(uploadSpy).toHaveBeenCalledWith(wsId, file);
		expect(logoUrl).toBe(uploadedUrl);
		expect(store.brandKit?.logoUrl).toBe(uploadedUrl);
		expect(store.successMessage).toBe('Logo uploaded.');
		expect(store.isUploadingLogo).toBe(false);
	});

	it('should clear state and messages cleanly', () => {
		store.brandKit = {
			workspaceId: wsId,
			isConfigured: true,
			brandName: 'Acme',
			industry: 'General',
			colors: { ...DEFAULT_BRAND_COLORS },
			brandVoice: 'Professional',
			fonts: { ...DEFAULT_BRAND_FONTS }
		};
		store.errorMessage = 'Some error';
		store.successMessage = 'Some success';

		store.clearMessages();
		expect(store.errorMessage).toBeNull();
		expect(store.successMessage).toBeNull();
		expect(store.brandKit).not.toBeNull();

		store.clear();
		expect(store.brandKit).toBeNull();
		expect(store.isConfigured).toBe(false);
	});
});
