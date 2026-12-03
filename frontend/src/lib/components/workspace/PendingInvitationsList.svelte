<script lang="ts">
	import type { WorkspaceInvitationDTO } from '$lib/api/client';
	import Button from '$lib/components/ui/Button.svelte';
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import { Clock, Mail, XCircle } from 'lucide-svelte';

	interface Props {
		invitations: WorkspaceInvitationDTO[];
		isMutating?: boolean;
		onRevoke: (invitationId: string) => Promise<void>;
	}

	let { invitations, isMutating = false, onRevoke }: Props = $props();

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
				<Mail class="w-4 h-4 text-primary" />
				<span>Pending Invitations ({invitations.length})</span>
			</h2>
			<p class="text-xs text-muted-foreground">
				Outstanding invitations waiting to be accepted.
			</p>
		</div>
	</div>

	{#if invitations.length === 0}
		<div class="p-5">
			<EmptyState
				title="No pending invitations"
				description="All workspace invitations have either been accepted, revoked, or expired."
			/>
		</div>
	{:else}
		<div class="divide-y divide-border">
			{#each invitations as invite (invite.id)}
				<div class="px-5 py-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="min-w-0 space-y-0.5">
						<div class="flex items-center gap-2">
							<span class="text-sm font-medium text-foreground truncate">{invite.email}</span>
							<span class="px-2 py-0.5 rounded-full text-[11px] font-medium border border-border bg-muted text-muted-foreground capitalize">
								{invite.role}
							</span>
						</div>
						<p class="text-xs text-muted-foreground flex items-center gap-1.5">
							<Clock class="w-3 h-3" />
							<span>Expires {formatDate(invite.expiresAt)}</span>
						</p>
					</div>

					<Button
						variant="outline"
						size="sm"
						disabled={isMutating}
						onclick={() => onRevoke(invite.id)}
					>
						<XCircle class="w-3.5 h-3.5 mr-1.5 text-destructive" />
						<span>Revoke</span>
					</Button>
				</div>
			{/each}
		</div>
	{/if}
</section>
