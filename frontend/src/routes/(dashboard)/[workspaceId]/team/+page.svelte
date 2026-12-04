<script lang="ts">
	import { page } from '$app/stores';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import { teamStore } from '$lib/stores/team.svelte';
	import InviteMemberForm from '$lib/components/workspace/InviteMemberForm.svelte';
	import TeamMembersTable from '$lib/components/workspace/TeamMembersTable.svelte';
	import PendingInvitationsList from '$lib/components/workspace/PendingInvitationsList.svelte';
	import HelpTip from '$lib/components/ui/HelpTip.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { AlertCircle, CheckCircle2 } from 'lucide-svelte';

	let workspaceId = $derived($page.params.workspaceId ?? '');
	let activeWorkspace = $derived(
		workspaceStore.workspaces.find((w) => w.id === workspaceId) ?? workspaceStore.currentWorkspace
	);
	let currentUserRole = $derived<'owner' | 'admin' | 'member'>(activeWorkspace?.role ?? 'member');
	let canManageInvites = $derived(currentUserRole === 'owner' || currentUserRole === 'admin');

	let lastLoadedKey = '';

	$effect(() => {
		const targetKey = `${workspaceId}:${canManageInvites}`;
		if (!workspaceId || !authStore.isAuthenticated || targetKey === lastLoadedKey) {
			return;
		}
		lastLoadedKey = targetKey;
		teamStore.clearMessages();
		teamStore.loadTeam(workspaceId, canManageInvites);
	});

	async function handleInvite(email: string, role: 'admin' | 'member'): Promise<boolean> {
		if (!workspaceId) return false;
		const created = await teamStore.inviteMember(workspaceId, email, role);
		return created !== null;
	}

	async function handleChangeRole(memberId: string, role: 'admin' | 'member'): Promise<void> {
		if (!workspaceId) return;
		await teamStore.updateMemberRole(workspaceId, memberId, role);
	}

	async function handleRemoveMember(memberId: string): Promise<void> {
		if (!workspaceId) return;
		const removed = await teamStore.removeMember(workspaceId, memberId);
		if (removed && memberId === authStore.user?.id) {
			await workspaceStore.loadWorkspaces();
		}
	}

	async function handleRevokeInvitation(invitationId: string): Promise<void> {
		if (!workspaceId) return;
		await teamStore.revokeInvitation(workspaceId, invitationId);
	}
</script>

<div class="max-w-4xl mx-auto space-y-6">
	<div class="space-y-1">
		<h1 class="text-2xl font-semibold tracking-tight text-foreground inline-flex items-center gap-2">
			<span>Team & Access Control</span>
			<HelpTip label="Help for Team Roles" side="bottom" text="Owners have full billing and role control. Admins can manage Brand Kit, Campaigns, Leads, and Connections. Members have read-only access to workspace assets." />
		</h1>
		<p class="text-sm text-muted-foreground">
			Manage workspace collaborators, role permissions, and pending email invitations.
		</p>
	</div>

	{#if teamStore.errorMessage}
		<div
			role="alert"
			class="px-4 py-3 rounded-xl border border-destructive/30 bg-destructive/10 text-destructive text-xs flex items-center gap-2"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{teamStore.errorMessage}</span>
		</div>
	{/if}

	{#if teamStore.successMessage}
		<div
			role="status"
			class="px-4 py-3 rounded-xl border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 text-xs flex items-center gap-2"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{teamStore.successMessage}</span>
		</div>
	{/if}

	{#if teamStore.isLoading}
		<div class="space-y-4">
			<Skeleton class="h-32 w-full rounded-xl" />
			<Skeleton class="h-56 w-full rounded-xl" />
		</div>
	{:else}
		{#if canManageInvites}
			<InviteMemberForm isSubmitting={teamStore.isMutating} onInvite={handleInvite} />
		{/if}

		<TeamMembersTable
			members={teamStore.members}
			currentUserId={authStore.user?.id}
			{currentUserRole}
			isMutating={teamStore.isMutating}
			onChangeRole={handleChangeRole}
			onRemoveMember={handleRemoveMember}
		/>

		{#if canManageInvites}
			<PendingInvitationsList
				invitations={teamStore.invitations}
				isMutating={teamStore.isMutating}
				onRevoke={handleRevokeInvitation}
			/>
		{/if}
	{/if}
</div>
