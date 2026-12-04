import {
	apiClient,
	type ScheduledPostDTO,
	type SchedulePostRequest,
	type UpdateScheduleRequest
} from '$lib/api/client';

export class CalendarStore {
	posts = $state<ScheduledPostDTO[]>([]);
	isLoading = $state<boolean>(false);
	isMutating = $state<boolean>(false);
	publishingId = $state<string | null>(null);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	private loadRequestToken = 0;

	scheduledCount = $derived<number>(this.posts.filter((p) => p.status === 'scheduled').length);
	publishedCount = $derived<number>(this.posts.filter((p) => p.status === 'published').length);

	clear(): void {
		this.loadRequestToken++;
		this.posts = [];
		this.isLoading = false;
		this.isMutating = false;
		this.publishingId = null;
		this.errorMessage = null;
		this.successMessage = null;
	}

	clearMessages(): void {
		this.errorMessage = null;
		this.successMessage = null;
	}

	async loadPosts(workspaceId: string): Promise<ScheduledPostDTO[]> {
		const token = ++this.loadRequestToken;
		this.isLoading = true;
		this.errorMessage = null;

		try {
			const list = await apiClient.listScheduledPosts(workspaceId);
			if (token !== this.loadRequestToken) return [];
			this.posts = list;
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

	async schedulePost(workspaceId: string, input: SchedulePostRequest): Promise<ScheduledPostDTO | null> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const created = await apiClient.schedulePost(workspaceId, input);
			this.posts = [...this.posts, created].sort(
				(a, b) => new Date(a.scheduledFor).getTime() - new Date(b.scheduledFor).getTime()
			);
			this.successMessage = 'Post added to your content calendar.';
			return created;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async updatePost(
		workspaceId: string,
		postId: string,
		input: UpdateScheduleRequest
	): Promise<ScheduledPostDTO | null> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const updated = await apiClient.updateScheduledPost(workspaceId, postId, input);
			this.posts = this.posts.map((p) => (p.id === updated.id ? updated : p));
			this.successMessage = 'Schedule updated.';
			return updated;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async publishNow(workspaceId: string, postId: string): Promise<ScheduledPostDTO | null> {
		this.publishingId = postId;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const updated = await apiClient.publishScheduledPostNow(workspaceId, postId);
			this.posts = this.posts.map((p) => (p.id === updated.id ? updated : p));
			if (updated.status === 'published') {
				this.successMessage = 'Post published successfully.';
			} else {
				this.errorMessage = updated.errorLog || 'Publish attempt failed; scheduled for retry.';
			}
			return updated;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.publishingId = null;
		}
	}

	async deletePost(workspaceId: string, postId: string): Promise<boolean> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			await apiClient.deleteScheduledPost(workspaceId, postId);
			this.posts = this.posts.filter((p) => p.id !== postId);
			this.successMessage = 'Scheduled post removed.';
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isMutating = false;
		}
	}
}

export const calendarStore = new CalendarStore();
