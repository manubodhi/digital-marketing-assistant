import { describe, it, expect, beforeEach, vi } from 'vitest';
import { CalendarStore } from './calendar.svelte';
import { apiClient, type ScheduledPostDTO } from '$lib/api/client';

describe('CalendarStore (Svelte 5 Runes)', () => {
	let store: CalendarStore;
	const wsId = 'ws-cal-1111';

	beforeEach(() => {
		vi.restoreAllMocks();
		store = new CalendarStore();
	});

	it('should schedule, publishNow, and delete posts cleanly', async () => {
		const scheduled: ScheduledPostDTO = {
			id: 'post-1',
			workspaceId: wsId,
			creativeId: 'cr-1',
			platforms: ['instagram'],
			scheduledFor: '2026-12-10T09:00:00Z',
			retryCount: 0,
			status: 'scheduled',
			createdAt: '2026-12-04T10:00:00Z'
		};

		vi.spyOn(apiClient, 'schedulePost').mockResolvedValueOnce(scheduled);
		const created = await store.schedulePost(wsId, {
			creativeId: 'cr-1',
			platforms: ['instagram'],
			scheduledFor: '2026-12-10T09:00:00Z'
		});
		expect(created).toEqual(scheduled);
		expect(store.scheduledCount).toBe(1);
		expect(store.publishedCount).toBe(0);

		vi.spyOn(apiClient, 'publishScheduledPostNow').mockResolvedValueOnce({
			...scheduled,
			status: 'published',
			externalPostId: 'mock_instagram_1234',
			publishedAt: '2026-12-04T12:00:00Z'
		});
		await store.publishNow(wsId, 'post-1');
		expect(store.scheduledCount).toBe(0);
		expect(store.publishedCount).toBe(1);
		expect(store.successMessage).toBe('Post published successfully.');

		vi.spyOn(apiClient, 'deleteScheduledPost').mockResolvedValueOnce({ message: 'Removed' });
		const deleted = await store.deletePost(wsId, 'post-1');
		expect(deleted).toBe(true);
		expect(store.posts).toEqual([]);
	});
});
