import {
	apiClient,
	type AIRecommendationDTO,
	type AnalyticsOverviewDTO
} from '$lib/api/client';

export class AnalyticsStore {
	overview = $state<AnalyticsOverviewDTO | null>(null);
	days = $state<number>(30);
	channelFilter = $state<string>('');

	isLoading = $state(false);
	isSyncing = $state(false);
	actionId = $state<string | null>(null);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	pendingRecommendations = $derived<AIRecommendationDTO[]>(
		(this.overview?.recommendations ?? []).filter((r) => r.status === 'pending')
	);

	resolvedRecommendations = $derived<AIRecommendationDTO[]>(
		(this.overview?.recommendations ?? []).filter((r) => r.status !== 'pending')
	);

	clearMessages() {
		this.errorMessage = null;
		this.successMessage = null;
	}

	async loadOverview(workspaceId: string): Promise<void> {
		this.isLoading = true;
		this.errorMessage = null;
		try {
			this.overview = await apiClient.getAnalyticsOverview(
				workspaceId,
				this.days,
				this.channelFilter || undefined
			);
		} catch (err) {
			this.errorMessage =
				err instanceof Error ? err.message : 'Failed to load analytics overview.';
		} finally {
			this.isLoading = false;
		}
	}

	async syncNow(workspaceId: string): Promise<void> {
		this.isSyncing = true;
		this.clearMessages();
		try {
			const res = await apiClient.syncAnalytics(workspaceId);
			await this.loadOverview(workspaceId);
			this.successMessage =
				res.recommendationsCreated > 0
					? `Metrics synced. ${res.recommendationsCreated} new AI recommendation(s) found.`
					: 'Metrics synced across all channels.';
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to sync metrics.';
		} finally {
			this.isSyncing = false;
		}
	}

	async approveRecommendation(workspaceId: string, recId: string): Promise<boolean> {
		this.actionId = recId;
		this.clearMessages();
		try {
			const updated = await apiClient.approveRecommendation(workspaceId, recId);
			if (this.overview) {
				this.overview = {
					...this.overview,
					recommendations: this.overview.recommendations.map((r) =>
						r.id === recId ? updated : r
					)
				};
			}
			this.successMessage = 'Recommendation approved.';
			return true;
		} catch (err) {
			this.errorMessage =
				err instanceof Error ? err.message : 'Failed to approve recommendation.';
			return false;
		} finally {
			this.actionId = null;
		}
	}

	async dismissRecommendation(workspaceId: string, recId: string): Promise<boolean> {
		this.actionId = recId;
		this.clearMessages();
		try {
			const updated = await apiClient.dismissRecommendation(workspaceId, recId);
			if (this.overview) {
				this.overview = {
					...this.overview,
					recommendations: this.overview.recommendations.map((r) =>
						r.id === recId ? updated : r
					)
				};
			}
			this.successMessage = 'Recommendation dismissed.';
			return true;
		} catch (err) {
			this.errorMessage =
				err instanceof Error ? err.message : 'Failed to dismiss recommendation.';
			return false;
		} finally {
			this.actionId = null;
		}
	}

	async exportCsv(workspaceId: string): Promise<string | null> {
		this.clearMessages();
		try {
			const csv = await apiClient.exportAnalyticsCsv(
				workspaceId,
				this.days,
				this.channelFilter || undefined
			);
			if (typeof document !== 'undefined') {
				const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
				const url = URL.createObjectURL(blob);
				const a = document.createElement('a');
				a.href = url;
				a.download = `analytics-${this.days}d.csv`;
				a.click();
				URL.revokeObjectURL(url);
			}
			this.successMessage = 'Analytics report exported.';
			return csv;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to export report.';
			return null;
		}
	}
}

export const analyticsStore = new AnalyticsStore();
