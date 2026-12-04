import { beforeEach, describe, expect, it, vi } from 'vitest';
import { apiClient, type SEOArticleDTO, type SEOKeywordDTO } from '$lib/api/client';
import { SEOStore } from './seo.svelte';

const sampleKeyword: SEOKeywordDTO = {
	id: 'kw-1',
	workspaceId: 'ws-1',
	seedTopic: 'whatsapp crm',
	keyword: 'best whatsapp crm tools',
	searchIntent: 'commercial',
	searchVolumeEst: 1200,
	difficultyScore: 34,
	isTracked: true,
	createdAt: '2026-12-04T10:00:00Z'
};

const sampleArticle: SEOArticleDTO = {
	id: 'art-1',
	workspaceId: 'ws-1',
	targetKeyword: 'whatsapp crm',
	title: 'WhatsApp CRM: Complete Guide for Modern Teams',
	slug: 'whatsapp-crm-complete-guide',
	metaDescription: 'Learn how to build a high-converting WhatsApp CRM workflow.',
	contentMarkdown: '# WhatsApp CRM\n\n## Why It Matters\n\nContent...',
	seoScore: 88,
	checklist: [
		{ id: 'title_length', label: 'SEO Title Length', passed: true, detail: '45 characters' }
	],
	status: 'draft',
	createdAt: '2026-12-04T10:00:00Z',
	updatedAt: '2026-12-04T10:00:00Z'
};

describe('SEOStore', () => {
	let store: SEOStore;

	beforeEach(() => {
		store = new SEOStore();
		vi.restoreAllMocks();
	});

	it('loads keywords and articles and computes average score', async () => {
		vi.spyOn(apiClient, 'listSEOKeywords').mockResolvedValue([sampleKeyword]);
		vi.spyOn(apiClient, 'listSEOArticles').mockResolvedValue([
			sampleArticle,
			{ ...sampleArticle, id: 'art-2', seoScore: 72 }
		]);

		await store.loadAll('ws-1');
		expect(store.keywords).toHaveLength(1);
		expect(store.articles).toHaveLength(2);
		expect(store.averageScore).toBe(80);
		expect(store.selectedArticle?.id).toBe('art-1');
	});

	it('scouts keywords and prepends them', async () => {
		vi.spyOn(apiClient, 'scoutSEOKeywords').mockResolvedValue([sampleKeyword]);
		const res = await store.scoutKeywords('ws-1', 'whatsapp crm');
		expect(res).toHaveLength(1);
		expect(store.keywords).toHaveLength(1);
	});

	it('generates an article and selects it', async () => {
		vi.spyOn(apiClient, 'generateSEOArticle').mockResolvedValue(sampleArticle);
		const art = await store.generateArticle('ws-1', { targetKeyword: 'whatsapp crm' });
		expect(art?.seoScore).toBe(88);
		expect(store.selectedArticle?.id).toBe('art-1');
	});

	it('saves and re-scores an article', async () => {
		store.articles = [sampleArticle];
		store.selectedArticle = sampleArticle;
		vi.spyOn(apiClient, 'updateSEOArticle').mockResolvedValue({ ...sampleArticle, seoScore: 100 });

		const updated = await store.saveArticle('ws-1', 'art-1', {
			targetKeyword: sampleArticle.targetKeyword,
			title: sampleArticle.title,
			slug: sampleArticle.slug,
			metaDescription: sampleArticle.metaDescription,
			contentMarkdown: sampleArticle.contentMarkdown,
			status: 'ready'
		});
		expect(updated?.seoScore).toBe(100);
		expect(store.selectedArticle?.seoScore).toBe(100);
	});
});
