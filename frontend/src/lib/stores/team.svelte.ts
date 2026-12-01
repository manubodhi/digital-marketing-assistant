import {
	apiClient,
	type WorkspaceInvitationDTO,
	type WorkspaceMemberDTO,
	type WorkspaceSummary
} from '$lib/api/client';
import { workspaceStore } from './workspace.svelte';

export class TeamStore {
	members = $state<WorkspaceMemberDTO[]>([]);
	invitations = $state<WorkspaceInvitationDTO[]>([]);
	isLoading = $state<boolean>(false);
	isMutating = $state<boolean>(false);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	memberCount = $derived<number>(this.members.length);
	pendingInvitationCount = $derived<number>(this.invitations.length);

	clear(): void {
		this.members = [];
		this.invitations = [];
		this.isLoading = false;
		this.isMutating = false;
		this.errorMessage = null;
		this.successMessage = null;
	}

	clearMessages(): void {
		this.errorMessage = null;
		this.successMessage = null;
	}

	async loadTeam(workspaceId: string, canManageInvites = false): Promise<void> {
		this.isLoading = true;
		this.errorMessage = null;

		try {
			if (canManageInvites) {
				const [members, invitations] = await Promise.all([
					apiClient.listMembers(workspaceId),
					apiClient.listInvitations(workspaceId)
				]);
				this.members = members;
				this.invitations = invitations;
			} else {
				this.members = await apiClient.listMembers(workspaceId);
				this.invitations = [];
			}
		} catch (err) {
			this.errorMessage = (err as Error).message;
		} finally {
			this.isLoading = false;
		}
	}

	async inviteMember(
		workspaceId: string,
		email: string,
		role: 'admin' | 'member'
	): Promise<WorkspaceInvitationDTO | null> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const normalizedEmail = email.trim().toLowerCase();
			const invitation = await apiClient.createInvitation(workspaceId, normalizedEmail, role);
			this.invitations = [
				invitation,
				...this.invitations.filter(
					(item) => item.email.toLowerCase() !== invitation.email.toLowerCase()
				)
			];
			this.successMessage = `Invitation sent to ${invitation.email}.`;
			return invitation;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async updateMemberRole(
		workspaceId: string,
		memberId: string,
		role: 'admin' | 'member'
	): Promise<WorkspaceMemberDTO | null> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const updated = await apiClient.updateMemberRole(workspaceId, memberId, role);
			this.members = this.members.map((m) => (m.userId === memberId ? updated : m));
			this.successMessage = `Updated role for ${updated.fullName || updated.email} to ${updated.role}.`;
			return updated;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async removeMember(workspaceId: string, memberId: string): Promise<boolean> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			await apiClient.removeMember(workspaceId, memberId);
			this.members = this.members.filter((m) => m.userId !== memberId);
			this.successMessage = 'Member removed from workspace.';
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isMutating = false;
		}
	}

	async revokeInvitation(workspaceId: string, invitationId: string): Promise<boolean> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			await apiClient.revokeInvitation(workspaceId, invitationId);
			this.invitations = this.invitations.filter((inv) => inv.id !== invitationId);
			this.successMessage = 'Invitation revoked.';
			return true;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return false;
		} finally {
			this.isMutating = false;
		}
	}

	async acceptInvitation(token: string): Promise<WorkspaceSummary | null> {
		this.isMutating = true;
		this.errorMessage = null;
		this.successMessage = null;

		try {
			const joined = await apiClient.acceptInvitation(token);
			await workspaceStore.loadWorkspaces();
			workspaceStore.selectWorkspace(joined.id);
			this.successMessage = `Joined workspace "${joined.name}".`;
			return joined;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isMutating = false;
		}
	}
}

export const teamStore = new TeamStore();
