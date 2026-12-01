<script lang="ts">
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import Input from '$lib/components/ui/Input.svelte';

	interface Props {
		onSuccess?: () => void;
	}

	let { onSuccess }: Props = $props();

	let email = $state('');
	let password = $state('');
	let mfaCode = $state('');

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		const success = await authStore.login(email, password);
		if (success) {
			await workspaceStore.loadWorkspaces();
			if (onSuccess) {
				onSuccess();
			}
		}
	}

	async function handleMfaSubmit(e: SubmitEvent) {
		e.preventDefault();
		const success = await authStore.verifyTwoFactorLogin(mfaCode);
		if (success) {
			mfaCode = '';
			await workspaceStore.loadWorkspaces();
			if (onSuccess) {
				onSuccess();
			}
		}
	}

	function handleCancelMfa() {
		mfaCode = '';
		authStore.clearMfaChallenge();
	}
</script>

{#if authStore.hasPendingMfaChallenge}
	<form onsubmit={handleMfaSubmit} class="space-y-4 w-full">
		<div class="space-y-1">
			<h2 class="text-sm font-semibold text-foreground">Two-Factor Verification</h2>
			<p class="text-xs text-muted-foreground">
				Enter the 6-digit code from your authenticator app or an 8-character backup recovery code.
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
			id="mfa-code"
			type="text"
			label="Authentication Code"
			placeholder="123456 or ABCD-EFGH"
			bind:value={mfaCode}
			required
		/>

		<div class="space-y-2">
			<Button type="submit" variant="primary" size="lg" loading={authStore.isLoading} disabled={authStore.isLoading}>
				<span>Verify & Sign In</span>
			</Button>
			<Button type="button" variant="ghost" size="sm" onclick={handleCancelMfa} disabled={authStore.isLoading}>
				<span>Back to Sign In</span>
			</Button>
		</div>
	</form>
{:else}
	<form onsubmit={handleSubmit} class="space-y-4 w-full">
	{#if authStore.errorMessage}
		<div
			role="alert"
			class="p-3 text-xs rounded-lg bg-destructive/10 text-destructive border border-destructive/20"
		>
			{authStore.errorMessage}
		</div>
	{/if}

	<Input
		type="email"
		label="Work Email"
		placeholder="name@agency.com"
		bind:value={email}
		required
	/>

	<div class="space-y-1.5">
		<div class="flex items-center justify-end">
			<a
				href="/forgot-password"
				class="text-xs text-muted-foreground hover:text-foreground underline underline-offset-4 transition-colors"
			>
				Forgot password?
			</a>
		</div>
		<Input
			type="password"
			label="Password"
			placeholder="••••••••"
			bind:value={password}
			required
		/>
	</div>

	<Button type="submit" variant="primary" size="lg" loading={authStore.isLoading} disabled={authStore.isLoading}>
		<span>Sign In</span>
	</Button>
</form>
{/if}
