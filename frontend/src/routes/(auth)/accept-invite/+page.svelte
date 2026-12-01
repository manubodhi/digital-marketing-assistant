<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { authStore } from '$lib/stores/auth.svelte';
	import { teamStore } from '$lib/stores/team.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { AlertCircle, CheckCircle2, Sparkles, UserCheck } from 'lucide-svelte';

	let token = $derived($page.url.searchParams.get('token') ?? '');
	let isInitializing = $state(true);
	let acceptedWorkspaceId = $state<string | null>(null);
	let acceptedWorkspaceName = $state<string | null>(null);

	onMount(async () => {
		teamStore.clearMessages();
		await authStore.initializeSession();
		isInitializing = false;
	});

	async function handleAccept() {
		if (!token) return;
		const workspace = await teamStore.acceptInvitation(token);
		if (workspace) {
			acceptedWorkspaceId = workspace.id;
			acceptedWorkspaceName = workspace.name;
		}
	}

	async function handleContinue() {
		if (acceptedWorkspaceId) {
			await goto(`/${acceptedWorkspaceId}/overview`);
		}
	}
</script>

<div class="min-h-screen flex items-center justify-center p-6 bg-background">
	<div class="w-full max-w-md space-y-6">
		<div class="text-center space-y-2">
			<div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted border border-border text-muted-foreground">
				<Sparkles class="w-3.5 h-3.5 text-foreground" />
				<span>Workspace Invitation</span>
			</div>
			<h1 class="text-2xl font-semibold tracking-tight text-foreground">Join Workspace</h1>
		</div>

		<div class="p-6 rounded-2xl border border-border bg-card shadow-xs space-y-5 text-center">
			{#if isInitializing}
				<div class="space-y-3">
					<Skeleton class="h-5 w-3/4 mx-auto" />
					<Skeleton class="h-10 w-full" />
				</div>
			{:else if !token}
				<div role="alert" class="flex flex-col items-center gap-2 text-destructive">
					<AlertCircle class="w-8 h-8" />
					<p class="text-xs">
						Missing invitation token. Please open the complete invitation link sent to your email.
					</p>
				</div>
				<a href="/login">
					<Button variant="outline" size="md">
						<span>Back to Sign In</span>
					</Button>
				</a>
			{:else if !authStore.isAuthenticated}
				<div class="space-y-3">
					<p class="text-sm text-foreground font-medium">
						Sign in to accept your workspace invitation
					</p>
					<p class="text-xs text-muted-foreground">
						You must sign in or create an account with the invited email address before joining.
					</p>
				</div>
				<div class="flex flex-col sm:flex-row gap-2 justify-center pt-1">
					<a href="/login?redirect={encodeURIComponent(`/accept-invite?token=${token}`)}">
						<Button variant="primary" size="md">
							<span>Sign In to Accept</span>
						</Button>
					</a>
					<a href="/register?redirect={encodeURIComponent(`/accept-invite?token=${token}`)}">
						<Button variant="outline" size="md">
							<span>Create Account</span>
						</Button>
					</a>
				</div>
			{:else if acceptedWorkspaceId}
				<div role="status" class="flex flex-col items-center gap-2 text-emerald-500">
					<CheckCircle2 class="w-8 h-8" />
					<p class="text-sm font-semibold text-foreground">
						Welcome to {acceptedWorkspaceName}!
					</p>
					<p class="text-xs text-muted-foreground">
						Your workspace membership is now active.
					</p>
				</div>
				<Button variant="primary" size="md" onclick={handleContinue}>
					<span>Open Workspace</span>
				</Button>
			{:else}
				<div class="space-y-2">
					<div class="w-10 h-10 rounded-full bg-primary/10 text-primary flex items-center justify-center mx-auto">
						<UserCheck class="w-5 h-5" />
					</div>
					<p class="text-sm font-medium text-foreground">
						Signed in as {authStore.user?.email}
					</p>
					<p class="text-xs text-muted-foreground">
						Click below to accept your workspace invitation and join the team.
					</p>
				</div>

				{#if teamStore.errorMessage}
					<div
						role="alert"
						class="p-3 rounded-lg border border-destructive/30 bg-destructive/10 text-destructive text-xs"
					>
						{teamStore.errorMessage}
					</div>
				{/if}

				<Button
					variant="primary"
					size="md"
					loading={teamStore.isMutating}
					onclick={handleAccept}
				>
					<span>Accept Invitation</span>
				</Button>
			{/if}
		</div>
	</div>
</div>
