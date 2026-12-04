import {
	apiClient,
	type GenerateSEOArticleRequest,
	type SEOArticleDTO,
	type SEOKeywordDTO,
	type UpdateSEOArticleRequest
} from '$lib/api/client';

export class SEOStore {
	keywords = $state<SEOKeywordDTO[]>([]);
	articles = $state<SEOArticleDTO[]>([]);
	selectedArticle = $state<SEOArticleDTO | null>(null);

	isLoading = $state(false);
	isScouting = $state(false);
	isGenerating = $state(false);
	isSaving = $state(false);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	averageScore = $derived(
		this.articles.length === 0
			? 0
			: Math.round(
					this.articles.reduce((sum, a) => sum + a.seoScore, 0) / this.articles.length
				)
	);

	clearMessages() {
		this.errorMessage = null;
		this.successMessage = null;
	}

	async loadAll(workspaceId: string): Promise<void> {
		this.isLoading = true;
		this.errorMessage = null;
		try {
			const [kws, arts] = await Promise.all([
				apiClient.listSEOKeywords(workspaceId),
				apiClient.listSEOArticles(workspaceId)
			]);
			this.keywords = kws;
			this.articles = arts;
			if (!this.selectedArticle && arts.length > 0) {
				this.selectedArticle = arts[0];
			}
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to load SEO workspace.';
		} finally {
			this.isLoading = false;
		}
	}

	async scoutKeywords(workspaceId: string, seedTopic: string): Promise<SEOKeywordDTO[]> {
		this.isScouting = true;
		this.clearMessages();
		try {
			const scouted = await apiClient.scoutSEOKeywords(workspaceId, { seedTopic });
			const existingIds = new Set(scouted.map((k) => k.id));
			this.keywords = [...scouted, ...this.keywords.filter((k) => !existingIds.has(k.id))];
			this.successMessage = `Scouted ${scouted.length} keywords for "${seedTopic}".`;
			return scouted;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to scout keywords.';
			return [];
		} finally {
			this.isScouting = false;
		}
	}

	async deleteKeyword(workspaceId: string, keywordId: string): Promise<boolean> {
		this.clearMessages();
		try {
			await apiClient.deleteSEOKeyword(workspaceId, keywordId);
			this.keywords = this.keywords.filter((k) => k.id !== keywordId);
			return true;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to delete keyword.';
			return false;
		}
	}

	async generateArticle(
		workspaceId: string,
		input: GenerateSEOArticleRequest
	): Promise<SEOArticleDTO | null> {
		this.isGenerating = true;
		this.clearMessages();
		try {
			const article = await apiClient.generateSEOArticle(workspaceId, input);
			this.articles = [article, ...this.articles];
			this.selectedArticle = article;
			this.successMessage = `Generated SEO article (score: ${article.seoScore}/100).`;
			return article;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to generate article.';
			return null;
		} finally {
			this.isGenerating = false;
		}
	}

	selectArticle(article: SEOArticleDTO) {
		this.selectedArticle = article;
	}

	async saveArticle(
		workspaceId: string,
		articleId: string,
		input: UpdateSEOArticleRequest
	): Promise<SEOArticleDTO | null> {
		this.isSaving = true;
		this.clearMessages();
		try {
			const updated = await apiClient.updateSEOArticle(workspaceId, articleId, input);
			this.articles = this.articles.map((a) => (a.id === articleId ? updated : a));
			if (this.selectedArticle?.id === articleId) {
				this.selectedArticle = updated;
			}
			this.successMessage = `Saved & re-scored (${updated.seoScore}/100).`;
			return updated;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to update article.';
			return null;
		} finally {
			this.isSaving = false;
		}
	}

	async deleteArticle(workspaceId: string, articleId: string): Promise<boolean> {
		this.clearMessages();
		try {
			await apiClient.deleteSEOArticle(workspaceId, articleId);
			this.articles = this.articles.filter((a) => a.id !== articleId);
			if (this.selectedArticle?.id === articleId) {
				this.selectedArticle = this.articles[0] ?? null;
			}
			this.successMessage = 'Article deleted.';
			return true;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to delete article.';
			return false;
		}
	}
}

export const seoStore = new SEOStore();
