import { describe, it, expect, beforeEach, vi } from 'vitest';
import { TeamStore } from './team.svelte';
import { workspaceStore } from './workspace.svelte';
import {
	apiClient,
	type WorkspaceInvitationDTO,
	type WorkspaceMemberDTO,
	type WorkspaceSummary
} from '$lib/api/client';

describe('TeamStore (Svelte 5 Runes)', () => {
	let store: TeamStore;
	const wsId = 'ws-1111-2222-3333-444444444444';

	beforeEach(() => {
		vi.restoreAllMocks();
		workspaceStore.clear();
		store = new TeamStore();
	});

	it('should initialize with empty team state', () => {
		expect(store.members).toEqual([]);
		expect(store.invitations).toEqual([]);
		expect(store.memberCount).toBe(0);
		expect(store.pendingInvitationCount).toBe(0);
		expect(store.isLoading).toBe(false);
		expect(store.isMutating).toBe(false);
		expect(store.errorMessage).toBeNull();
		expect(store.successMessage).toBeNull();
	});

	it('should load members and pending invitations when canManageInvites is true', async () => {
		const mockMembers: WorkspaceMemberDTO[] = [
			{
				userId: 'u-1',
				email: 'owner@acme.com',
				fullName: 'Alice Owner',
				role: 'owner',
				joinedAt: '2026-12-01T10:00:00Z'
			}
		];
		const mockInvites: WorkspaceInvitationDTO[] = [
			{
				id: 'inv-1',
				workspaceId: wsId,
				email: 'new@acme.com',
				role: 'member',
				expiresAt: '2026-12-08T10:00:00Z',
				createdAt: '2026-12-01T10:05:00Z'
			}
		];

		vi.spyOn(apiClient, 'listMembers').mockResolvedValueOnce(mockMembers);
		vi.spyOn(apiClient, 'listInvitations').mockResolvedValueOnce(mockInvites);

		await store.loadTeam(wsId, true);

		expect(store.members).toEqual(mockMembers);
		expect(store.invitations).toEqual(mockInvites);
		expect(store.memberCount).toBe(1);
		expect(store.pendingInvitationCount).toBe(1);
		expect(store.errorMessage).toBeNull();
	});

	it('should only load members when canManageInvites is false', async () => {
		const listInvSpy = vi.spyOn(apiClient, 'listInvitations');
		vi.spyOn(apiClient, 'listMembers').mockResolvedValueOnce([
			{
				userId: 'u-2',
				email: 'member@acme.com',
				fullName: 'Bob Member',
				role: 'member',
				joinedAt: '2026-12-01T10:00:00Z'
			}
		]);

		await store.loadTeam(wsId, false);

		expect(listInvSpy).not.toHaveBeenCalled();
		expect(store.members).toHaveLength(1);
		expect(store.invitations).toEqual([]);
	});

	it('should create invitation and replace any prior pending invite for same email', async () => {
		store.invitations = [
			{
				id: 'inv-old',
				workspaceId: wsId,
				email: 'teammate@acme.com',
				role: 'member',
				expiresAt: '2026-12-05T10:00:00Z',
				createdAt: '2026-11-30T10:00:00Z'
			}
		];

		const newInvite: WorkspaceInvitationDTO = {
			id: 'inv-new',
			workspaceId: wsId,
			email: 'teammate@acme.com',
			role: 'admin',
			expiresAt: '2026-12-08T10:00:00Z',
			createdAt: '2026-12-01T10:00:00Z'
		};
		vi.spyOn(apiClient, 'createInvitation').mockResolvedValueOnce(newInvite);

		const created = await store.inviteMember(wsId, '  TEAMMATE@ACME.COM ', 'admin');

		expect(apiClient.createInvitation).toHaveBeenCalledWith(wsId, 'teammate@acme.com', 'admin');
		expect(created).toEqual(newInvite);
		expect(store.invitations).toHaveLength(1);
		expect(store.invitations[0].id).toBe('inv-new');
		expect(store.successMessage).toContain('teammate@acme.com');
	});

	it('should update member role in local list', async () => {
		store.members = [
			{
				userId: 'u-2',
				email: 'bob@acme.com',
				fullName: 'Bob Marketer',
				role: 'member',
				joinedAt: '2026-12-01T10:00:00Z'
			}
		];

		vi.spyOn(apiClient, 'updateMemberRole').mockResolvedValueOnce({
			userId: 'u-2',
			email: 'bob@acme.com',
			fullName: 'Bob Marketer',
			role: 'admin',
			joinedAt: '2026-12-01T10:00:00Z'
		});

		const updated = await store.updateMemberRole(wsId, 'u-2', 'admin');

		expect(updated?.role).toBe('admin');
		expect(store.members[0].role).toBe('admin');
		expect(store.successMessage).toContain('admin');
	});

	it('should remove member and revoke invitation cleanly', async () => {
		store.members = [
			{
				userId: 'u-2',
				email: 'bob@acme.com',
				fullName: 'Bob Marketer',
				role: 'member',
				joinedAt: '2026-12-01T10:00:00Z'
			}
		];
		store.invitations = [
			{
				id: 'inv-1',
				workspaceId: wsId,
				email: 'pending@acme.com',
				role: 'member',
				expiresAt: '2026-12-08T10:00:00Z',
				createdAt: '2026-12-01T10:00:00Z'
			}
		];

		vi.spyOn(apiClient, 'removeMember').mockResolvedValueOnce({ message: 'removed' });
		vi.spyOn(apiClient, 'revokeInvitation').mockResolvedValueOnce({ message: 'revoked' });

		const removed = await store.removeMember(wsId, 'u-2');
		const revoked = await store.revokeInvitation(wsId, 'inv-1');

		expect(removed).toBe(true);
		expect(revoked).toBe(true);
		expect(store.members).toEqual([]);
		expect(store.invitations).toEqual([]);
	});

	it('should accept invitation, reload workspaces, and select joined workspace', async () => {
		const joinedWs: WorkspaceSummary = {
			id: wsId,
			name: 'Acme Agency',
			slug: 'acme-agency',
			role: 'admin',
			createdAt: '2026-12-01T10:00:00Z'
		};

		vi.spyOn(apiClient, 'acceptInvitation').mockResolvedValueOnce(joinedWs);
		const loadSpy = vi.spyOn(workspaceStore, 'loadWorkspaces').mockImplementationOnce(async () => {
			workspaceStore.workspaces = [joinedWs];
		});
		const selectSpy = vi.spyOn(workspaceStore, 'selectWorkspace');

		const res = await store.acceptInvitation('opaque-invite-token');

		expect(res).toEqual(joinedWs);
		expect(loadSpy).toHaveBeenCalledTimes(1);
		expect(selectSpy).toHaveBeenCalledWith(wsId);
		expect(store.successMessage).toContain('Acme Agency');
	});

	it('should capture API error message when an operation fails', async () => {
		vi.spyOn(apiClient, 'createInvitation').mockRejectedValueOnce(
			new Error('User is already a member of this workspace')
		);

		const res = await store.inviteMember(wsId, 'existing@acme.com', 'member');

		expect(res).toBeNull();
		expect(store.errorMessage).toBe('User is already a member of this workspace');
		expect(store.isMutating).toBe(false);
	});
});
