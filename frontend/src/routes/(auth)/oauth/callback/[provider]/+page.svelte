<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import { getSafeRedirect } from '$lib/utils/redirect';
	import Button from '$lib/components/ui/Button.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { AlertCircle, CheckCircle2, Sparkles } from 'lucide-svelte';

	let provider = $derived($page.params.provider ?? '');
	let code = $derived($page.url.searchParams.get('code') ?? '');
	let stateParam = $derived($page.url.searchParams.get('state') ?? '');
	let oauthError = $derived(
		$page.url.searchParams.get('error_description') ?? $page.url.searchParams.get('error') ?? ''
	);

	let statusPhase = $state<'processing' | 'mfa' | 'linked' | 'error'>('processing');
	let safeNextRedirect = $state<string | null>(null);
	let mfaCode = $state('');

	async function navigateAfterAuth(redirectTarget: string | null) {
		if (redirectTarget) {
			await goto(redirectTarget);
			return;
		}
		if (workspaceStore.workspaces.length === 0) {
			await workspaceStore.loadWorkspaces();
		}
		if (workspaceStore.currentWorkspace) {
			await goto(`/${workspaceStore.currentWorkspace.id}/overview`);
		} else {
			await goto('/');
		}
	}

	onMount(async () => {
		authStore.clearMessages();

		if (oauthError) {
			statusPhase = 'error';
			authStore.errorMessage = oauthError;
			return;
		}
		if (!code || !stateParam) {
			statusPhase = 'error';
			authStore.errorMessage = 'Missing OAuth authorization code or verification state.';
			return;
		}

		// Restore existing session cleanly first in case this callback is completing an authenticated account link
		await authStore.initializeSession();

		const outcome = await authStore.completeOAuthCallback(provider, code, stateParam);
		if (!outcome) {
			statusPhase = 'error';
			return;
		}

		safeNextRedirect = getSafeRedirect(outcome.safeRedirect, $page.url.origin);

		if (outcome.intent === 'link') {
			statusPhase = 'linked';
			setTimeout(() => {
				navigateAfterAuth(safeNextRedirect);
			}, 700);
			return;
		}

		if (outcome.mfaRequired) {
			statusPhase = 'mfa';
			return;
		}

		await navigateAfterAuth(safeNextRedirect);
	});

	async function handleMfaSubmit(e: SubmitEvent) {
		e.preventDefault();
		const ok = await authStore.verifyTwoFactorLogin(mfaCode);
		if (ok) {
			mfaCode = '';
			await navigateAfterAuth(safeNextRedirect);
		}
	}
</script>

<div class="min-h-screen flex items-center justify-center p-6 bg-background">
	<div class="w-full max-w-sm space-y-6">
		<div class="text-center space-y-2">
			<div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted border border-border text-muted-foreground">
				<Sparkles class="w-3.5 h-3.5 text-foreground" />
				<span>Single Sign-On</span>
			</div>
			<h1 class="text-2xl font-semibold tracking-tight text-foreground capitalize">
				{provider || 'OAuth'} Authentication
			</h1>
		</div>

		<div class="p-6 rounded-2xl border border-border bg-card shadow-xs space-y-4 text-center">
			{#if statusPhase === 'processing'}
				<div class="space-y-3 py-2">
					<Skeleton class="h-5 w-3/4 mx-auto" />
					<Skeleton class="h-4 w-1/2 mx-auto" />
					<p class="text-xs text-muted-foreground pt-1">
						Completing secure verification...
					</p>
				</div>
			{:else if statusPhase === 'linked'}
				<div role="status" class="flex flex-col items-center gap-2 text-emerald-500">
					<CheckCircle2 class="w-8 h-8" />
					<p class="text-sm font-medium text-foreground">
						Account connected successfully.
					</p>
					<p class="text-xs text-muted-foreground">
						Returning to Account Security...
					</p>
				</div>
			{:else if statusPhase === 'mfa'}
				<form onsubmit={handleMfaSubmit} class="space-y-4 text-left">
					<div class="space-y-1">
						<h2 class="text-sm font-semibold text-foreground">Two-Factor Verification</h2>
						<p class="text-xs text-muted-foreground">
							Enter your 6-digit authenticator code or backup code to finish signing in.
						</p>
					</div>

					{#if authStore.errorMessage}
						<div
							role="alert"
							class="p-3 text-xs rounded-lg bg-destructive/10 text-destructive border border-destructive/20"
						>
							{authStore.errorMessage}
						</div>
					{/if}

					<Input
						id="oauth-mfa-code"
						type="text"
						label="Authentication Code"
						placeholder="123456 or ABCD-EFGH"
						bind:value={mfaCode}
						required
					/>

					<Button type="submit" variant="primary" size="lg" loading={authStore.isLoading}>
						<span>Verify & Sign In</span>
					</Button>
				</form>
			{:else}
				<div role="alert" class="flex flex-col items-center gap-2 text-destructive">
					<AlertCircle class="w-8 h-8" />
					<p class="text-xs">{authStore.errorMessage || 'Authentication failed.'}</p>
				</div>
				<a href="/login">
					<Button variant="primary" size="md">
						<span>Back to Sign In</span>
					</Button>
				</a>
			{/if}
		</div>
	</div>
</div>
