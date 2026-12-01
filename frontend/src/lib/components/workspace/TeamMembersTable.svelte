<script lang="ts">
	import type { WorkspaceMemberDTO } from '$lib/api/client';
	import Button from '$lib/components/ui/Button.svelte';
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import { Shield, Trash2, Users } from 'lucide-svelte';

	interface Props {
		members: WorkspaceMemberDTO[];
		currentUserId?: string;
		currentUserRole: 'owner' | 'admin' | 'member';
		isMutating?: boolean;
		onChangeRole: (memberId: string, role: 'admin' | 'member') => Promise<void>;
		onRemoveMember: (memberId: string) => Promise<void>;
	}

	let {
		members,
		currentUserId,
		currentUserRole,
		isMutating = false,
		onChangeRole,
		onRemoveMember
	}: Props = $props();

	function canEditRole(member: WorkspaceMemberDTO): boolean {
		return currentUserRole === 'owner' && member.role !== 'owner' && member.userId !== currentUserId;
	}

	function canRemove(member: WorkspaceMemberDTO): boolean {
		if (member.role === 'owner') return false;
		if (currentUserRole === 'owner') return true;
		if (currentUserRole === 'admin') {
			return member.role === 'member' || member.userId === currentUserId;
		}
		return false;
	}

	function roleBadgeClasses(role: WorkspaceMemberDTO['role']): string {
		if (role === 'owner') {
			return 'bg-primary/10 text-primary border-primary/20';
		}
		if (role === 'admin') {
			return 'bg-secondary text-secondary-foreground border-border';
		}
		return 'bg-muted text-muted-foreground border-border';
	}

	function formatDate(iso: string): string {
		try {
			return new Date(iso).toLocaleDateString(undefined, {
				year: 'numeric',
				month: 'short',
				day: 'numeric'
			});
		} catch {
			return iso;
		}
	}
</script>

<section class="rounded-xl border border-border bg-card shadow-xs overflow-hidden">
	<div class="px-5 py-4 border-b border-border flex items-center justify-between">
		<div class="space-y-0.5">
			<h2 class="text-sm font-semibold text-foreground flex items-center gap-2">
				<Users class="w-4 h-4 text-primary" />
				<span>Workspace Members ({members.length})</span>
			</h2>
			<p class="text-xs text-muted-foreground">
				People with active access to this workspace.
			</p>
		</div>
	</div>

	{#if members.length === 0}
		<div class="p-5">
			<EmptyState
				title="No members found"
				description="Workspace members will appear here once invitations are accepted."
			/>
		</div>
	{:else}
		<div class="divide-y divide-border">
			{#each members as member (member.userId)}
				<div class="px-5 py-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="min-w-0 space-y-0.5">
						<div class="flex items-center gap-2">
							<span class="text-sm font-medium text-foreground truncate">
								{member.fullName || member.email}
							</span>
							{#if member.userId === currentUserId}
								<span class="px-1.5 py-0.5 text-[10px] font-medium rounded bg-muted text-muted-foreground">
									You
								</span>
							{/if}
							<span
								class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-medium border capitalize {roleBadgeClasses(member.role)}"
							>
								{#if member.role === 'owner'}
									<Shield class="w-3 h-3" />
								{/if}
								<span>{member.role}</span>
							</span>
						</div>
						<p class="text-xs text-muted-foreground truncate">
							{member.email} · Joined {formatDate(member.joinedAt)}
						</p>
					</div>

					<div class="flex items-center gap-2 shrink-0">
						{#if canEditRole(member)}
							<select
								aria-label={`Role for ${member.email}`}
								value={member.role}
								disabled={isMutating}
								onchange={(e) => {
									const nextRole = (e.currentTarget as HTMLSelectElement).value as 'admin' | 'member';
									onChangeRole(member.userId, nextRole);
								}}
								class="h-8 px-2.5 text-xs bg-background text-foreground border border-input rounded-md hover:border-border focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50"
							>
								<option value="member">Member</option>
								<option value="admin">Admin</option>
							</select>
						{/if}

						{#if canRemove(member)}
							<Button
								variant="outline"
								size="sm"
								disabled={isMutating}
								onclick={() => onRemoveMember(member.userId)}
							>
								<Trash2 class="w-3.5 h-3.5 mr-1.5 text-destructive" />
								<span>Remove</span>
							</Button>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}
</section>
