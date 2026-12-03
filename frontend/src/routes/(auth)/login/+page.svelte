<script lang="ts">
	import { onMount } from 'svelte';
	import LoginForm from '$lib/components/auth/LoginForm.svelte';
	import OAuthButtons from '$lib/components/auth/OAuthButtons.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import { getSafeRedirect } from '$lib/utils/redirect';
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';
	import { Sparkles } from 'lucide-svelte';

	let isCheckingRedirect = $state(false);
	let noWorkspaceFallback = $state(false);
	let safeRedirect = $derived(getSafeRedirect($page.url.searchParams.get('redirect'), $page.url.origin));

	async function redirectIfAuthenticated() {
		if (!authStore.hasInitialized || !authStore.isAuthenticated) return;
		if (authStore.isLoading || workspaceStore.isLoading || isCheckingRedirect) return;

		isCheckingRedirect = true;
		try {
			if (safeRedirect) {
				await goto(safeRedirect);
				return;
			}

			if (workspaceStore.workspaces.length === 0) {
				await workspaceStore.loadWorkspaces();
			}
			if (workspaceStore.currentWorkspace) {
				await goto(`/${workspaceStore.currentWorkspace.id}/overview`);
			} else {
				noWorkspaceFallback = true;
			}
		} finally {
			isCheckingRedirect = false;
		}
	}

	onMount(async () => {
		await authStore.initializeSession();
		await redirectIfAuthenticated();
	});

	$effect(() => {
		if (
			authStore.hasInitialized &&
			authStore.isAuthenticated &&
			!authStore.isLoading &&
			!workspaceStore.isLoading &&
			!noWorkspaceFallback
		) {
			redirectIfAuthenticated();
		}
		if (!authStore.isAuthenticated) {
			noWorkspaceFallback = false;
		}
	});

	function handleSuccess() {
		if (safeRedirect) {
			goto(safeRedirect);
			return;
		}
		if (workspaceStore.currentWorkspace) {
			goto(`/${workspaceStore.currentWorkspace.id}/overview`);
		} else {
			noWorkspaceFallback = true;
		}
	}
</script>

<div class="min-h-screen flex items-center justify-center p-6 bg-background">
	<div class="w-full max-w-sm space-y-6">
		<div class="text-center space-y-2">
			<div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted border border-border text-muted-foreground">
				<Sparkles class="w-3.5 h-3.5 text-foreground" />
				<span>Marketing Co-Pilot</span>
			</div>
			<h1 class="text-2xl font-semibold tracking-tight text-foreground">Welcome Back</h1>
			<p class="text-xs text-muted-foreground">Sign in to your digital marketing assistant console</p>
		</div>

		{#if !authStore.hasInitialized || isCheckingRedirect || (authStore.isAuthenticated && !noWorkspaceFallback && !authStore.isLoading && !workspaceStore.isLoading)}
			<div class="p-6 rounded-2xl border border-border bg-card shadow-xs space-y-4">
				<div class="space-y-2">
					<Skeleton class="h-3.5 w-20" />
					<Skeleton class="h-9 w-full rounded-lg" />
				</div>
				<div class="space-y-2">
					<Skeleton class="h-3.5 w-20" />
					<Skeleton class="h-9 w-full rounded-lg" />
				</div>
				<Skeleton class="h-11 w-full rounded-lg" />
			</div>
		{:else if noWorkspaceFallback}
			<div class="p-6 rounded-2xl border border-border bg-card shadow-xs space-y-4 text-center">
				<p class="text-sm font-medium text-foreground">
					Signed in as {authStore.user?.email ?? 'your account'}
				</p>
				<p class="text-xs text-muted-foreground">
					No workspaces were found for this account yet.
				</p>
				<div class="flex flex-col gap-2 pt-1">
					<a href="/">
						<Button variant="primary" size="md">
							<span>Back to Home</span>
						</Button>
					</a>
					<Button variant="ghost" size="sm" onclick={() => authStore.logout()}>
						<span>Sign Out</span>
					</Button>
				</div>
			</div>
		{:else}
			<div class="p-6 rounded-2xl border border-border bg-card shadow-xs">
				<LoginForm onSuccess={handleSuccess} />
				{#if !authStore.hasPendingMfaChallenge}
					<OAuthButtons redirectTo={safeRedirect} />
				{/if}
			</div>

			<p class="text-center text-xs text-muted-foreground">
				Don't have an account?{' '}
				<a href="/register" class="text-foreground font-medium underline underline-offset-4 hover:text-primary">
					Sign Up
				</a>
			</p>
		{/if}
	</div>
</div>
