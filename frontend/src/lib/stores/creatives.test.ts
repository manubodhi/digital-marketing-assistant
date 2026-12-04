import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { CreativesStore } from './creatives.svelte';
import { apiClient, type CreativeDTO } from '$lib/api/client';

function makePoster(id: string, wsId: string): CreativeDTO {
	return {
		id,
		workspaceId: wsId,
		prompt: 'Diwali festive studio poster',
		aspectRatio: '1:1',
		mediaType: 'poster',
		preset: 'diwali',
		imageUrl: `http://localhost:8080/uploads/workspaces/${wsId}/creatives/${id}.png`,
		thumbnailUrl: `http://localhost:8080/uploads/workspaces/${wsId}/creatives/${id}.png`,
		copyCaption: 'Celebrate Diwali in style.',
		tags: ['#DiwaliSale', '#MarketingAI'],
		copyVariants: [
			{
				tone: 'Professional • Promotional',
				headline: 'Illuminate Diwali',
				caption: 'Celebrate Diwali in style.',
				cta: 'Shop Festive Drop',
				hashtags: ['#DiwaliSale', '#MarketingAI']
			}
		],
		status: 'ready',
		createdAt: '2026-12-03T18:00:00Z'
	};
}

describe('CreativesStore (Svelte 5 Runes)', () => {
	let store: CreativesStore;
	const wsId = 'ws-cr-1111-2222-3333-444444444444';

	beforeEach(() => {
		vi.useFakeTimers();
		vi.restoreAllMocks();
		store = new CreativesStore(500);
	});

	afterEach(() => {
		store.clear();
		vi.useRealTimers();
	});

	it('should initialize with empty creatives state', () => {
		expect(store.creatives).toEqual([]);
		expect(store.selectedCreative).toBeNull();
		expect(store.generatingCount).toBe(0);
		expect(store.isLoading).toBe(false);
		expect(store.isGenerating).toBe(false);
	});

	it('should load creatives and select the first item', async () => {
		const p1 = makePoster('cr-1', wsId);
		vi.spyOn(apiClient, 'listCreatives').mockResolvedValueOnce([p1]);

		await store.loadCreatives(wsId);

		expect(store.creatives).toEqual([p1]);
		expect(store.selectedCreative).toEqual(p1);
		expect(store.errorMessage).toBeNull();
	});

	it('should generate poster synchronously and prepend to library', async () => {
		const p1 = makePoster('cr-poster-1', wsId);
		vi.spyOn(apiClient, 'generateCreative').mockResolvedValueOnce(p1);

		const created = await store.generateCreative(wsId, {
			prompt: '  Diwali festive studio poster  ',
			aspectRatio: '1:1',
			mediaType: 'poster',
			preset: 'diwali'
		});

		expect(created).toEqual(p1);
		expect(store.creatives[0]).toEqual(p1);
		expect(store.selectedId).toBe('cr-poster-1');
		expect(store.successMessage).toBe('Creative poster & copy variants generated.');
	});

	it('should poll async reel until status transitions to ready and stop polling', async () => {
		const generatingReel: CreativeDTO = {
			id: 'cr-reel-1',
			workspaceId: wsId,
			prompt: 'New Year countdown reel',
			aspectRatio: '9:16',
			mediaType: 'reel',
			preset: 'new_year',
			tags: [],
			copyVariants: [],
			status: 'generating',
			createdAt: '2026-12-03T18:05:00Z'
		};
		const readyReel: CreativeDTO = {
			...generatingReel,
			imageUrl: `http://localhost:8080/uploads/workspaces/${wsId}/creatives/cr-reel-1-thumb.png`,
			thumbnailUrl: `http://localhost:8080/uploads/workspaces/${wsId}/creatives/cr-reel-1-thumb.png`,
			videoUrl: `http://localhost:8080/uploads/workspaces/${wsId}/creatives/cr-reel-1.mp4`,
			copyCaption: 'Ring in the new year!',
			tags: ['#NewYear2027'],
			copyVariants: [
				{
					tone: 'Bold • Promotional',
					headline: 'New Year Drop',
					caption: 'Ring in the new year!',
					cta: 'Start Your Year',
					hashtags: ['#NewYear2027']
				}
			],
			status: 'ready'
		};

		vi.spyOn(apiClient, 'generateCreative').mockResolvedValueOnce(generatingReel);
		const getSpy = vi.spyOn(apiClient, 'getCreative').mockResolvedValueOnce(readyReel);

		await store.generateCreative(wsId, {
			prompt: 'New Year countdown reel',
			mediaType: 'reel',
			aspectRatio: '9:16',
			preset: 'new_year'
		});

		expect(store.generatingCount).toBe(1);
		await vi.advanceTimersByTimeAsync(550);

		expect(getSpy).toHaveBeenCalledTimes(1);
		expect(store.creatives[0].status).toBe('ready');
		expect(store.creatives[0].videoUrl).toBe(readyReel.videoUrl);
		expect(store.generatingCount).toBe(0);
		expect(store.successMessage).toBe('Reel video is ready to preview.');

		// Further timer ticks must not keep polling once terminal state is reached
		await vi.advanceTimersByTimeAsync(1500);
		expect(getSpy).toHaveBeenCalledTimes(1);
	});

	it('should delete creative cleanly and capture conflict errors', async () => {
		const p1 = makePoster('cr-1', wsId);
		const p2 = makePoster('cr-2', wsId);
		store.creatives = [p1, p2];
		store.selectedId = p1.id;

		vi.spyOn(apiClient, 'deleteCreative').mockResolvedValueOnce({ message: 'Creative deleted' });

		const ok = await store.deleteCreative(wsId, p1.id);
		expect(ok).toBe(true);
		expect(store.creatives).toEqual([p2]);
		expect(store.selectedId).toBe(p2.id);

		vi.spyOn(apiClient, 'deleteCreative').mockRejectedValueOnce(
			new Error('creative is referenced by a scheduled post and cannot be deleted')
		);
		const conflict = await store.deleteCreative(wsId, p2.id);
		expect(conflict).toBe(false);
		expect(store.errorMessage).toContain('scheduled post');
	});

	it('should load, save, and remove BYOK workspace AI config', async () => {
		vi.spyOn(apiClient, 'getWorkspaceAIConfig').mockResolvedValueOnce({
			workspaceId: wsId,
			mode: 'platform',
			provider: 'mock',
			hasApiKey: false
		});

		await store.loadAIConfig(wsId);
		expect(store.aiConfig?.mode).toBe('platform');

		vi.spyOn(apiClient, 'upsertWorkspaceAIConfig').mockResolvedValueOnce({
			workspaceId: wsId,
			mode: 'byok',
			provider: 'gemini',
			hasApiKey: true,
			maskedKeyHint: '••••wxyz'
		});
		const saved = await store.saveAIConfig(wsId, {
			provider: 'gemini',
			apiKey: 'AIzaSy-test-wxyz'
		});
		expect(saved?.mode).toBe('byok');
		expect(store.aiConfig?.maskedKeyHint).toBe('••••wxyz');
		expect(store.successMessage).toBe('Workspace BYOK key saved (gemini).');

		vi.spyOn(apiClient, 'deleteWorkspaceAIConfig').mockResolvedValueOnce({
			message: 'Removed'
		});
		vi.spyOn(apiClient, 'getWorkspaceAIConfig').mockResolvedValueOnce({
			workspaceId: wsId,
			mode: 'platform',
			provider: 'mock',
			hasApiKey: false
		});
		const removed = await store.removeAIConfig(wsId);
		expect(removed).toBe(true);
		expect(store.aiConfig?.hasApiKey).toBe(false);
	});
});
