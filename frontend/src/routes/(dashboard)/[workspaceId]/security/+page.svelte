<script lang="ts">
	import { onMount } from 'svelte';
	import { authStore } from '$lib/stores/auth.svelte';
	import TwoFactorSettings from '$lib/components/security/TwoFactorSettings.svelte';
	import { AlertCircle, CheckCircle2 } from 'lucide-svelte';

	let loadedForUser = '';

	onMount(() => {
		authStore.clearMessages();
		authStore.clearTwoFactorTransientState();
	});

	$effect(() => {
		const uid = authStore.user?.id;
		if (!uid || !authStore.isAuthenticated || loadedForUser === uid) {
			return;
		}
		loadedForUser = uid;
		authStore.loadTwoFactorStatus();
	});
</script>

<div class="max-w-4xl mx-auto space-y-6">
	<div class="space-y-1">
		<h1 class="text-2xl font-semibold tracking-tight text-foreground">Account Security</h1>
		<p class="text-sm text-muted-foreground">
			Protect your account with TOTP two-factor authentication and single-use backup recovery codes.
		</p>
	</div>

	{#if authStore.errorMessage}
		<div
			role="alert"
			class="px-4 py-3 rounded-xl border border-destructive/30 bg-destructive/10 text-destructive text-xs flex items-center gap-2"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{authStore.errorMessage}</span>
		</div>
	{/if}

	{#if authStore.successMessage}
		<div
			role="status"
			class="px-4 py-3 rounded-xl border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 text-xs flex items-center gap-2"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{authStore.successMessage}</span>
		</div>
	{/if}

	<TwoFactorSettings
		status={authStore.twoFactorStatus}
		setup={authStore.twoFactorSetup}
		backupCodes={authStore.backupCodes}
		isLoading={authStore.isTwoFactorLoading}
		onSetup={() => authStore.setupTwoFactor()}
		onEnable={(code) => authStore.enableTwoFactor(code)}
		onDisable={(password, code) => authStore.disableTwoFactor(password, code)}
		onRegenerateBackupCodes={(code) => authStore.regenerateBackupCodes(code)}
		onDismissBackupCodes={() => authStore.clearTwoFactorTransientState()}
	/>
</div>
