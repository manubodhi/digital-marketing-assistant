<script lang="ts">
	import { authStore } from '$lib/stores/auth.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import Input from '$lib/components/ui/Input.svelte';

	interface Props {
		token: string;
		onSuccess?: () => void;
	}

	let { token, onSuccess }: Props = $props();

	let newPassword = $state('');
	let confirmPassword = $state('');
	let localError = $state<string | null>(null);

	let activeError = $derived(localError ?? authStore.errorMessage);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		localError = null;

		if (newPassword !== confirmPassword) {
			localError = 'Passwords do not match';
			return;
		}
		if (newPassword.length < 8) {
			localError = 'Password must be at least 8 characters long';
			return;
		}

		const ok = await authStore.resetPassword(token, newPassword);
		if (ok && onSuccess) {
			onSuccess();
		}
	}
</script>

<form onsubmit={handleSubmit} class="space-y-4 w-full">
	{#if activeError}
		<div
			role="alert"
			class="p-3 text-xs rounded-lg bg-destructive/10 text-destructive border border-destructive/20"
		>
			{activeError}
		</div>
	{/if}

	{#if authStore.successMessage}
		<div
			role="status"
			class="p-3 text-xs rounded-lg bg-emerald-500/10 text-emerald-500 border border-emerald-500/20"
		>
			{authStore.successMessage}
		</div>
	{/if}

	<Input
		type="password"
		label="New Password (min. 8 characters)"
		placeholder="••••••••"
		bind:value={newPassword}
		required
	/>

	<Input
		type="password"
		label="Confirm New Password"
		placeholder="••••••••"
		bind:value={confirmPassword}
		required
	/>

	<Button type="submit" variant="primary" size="lg" loading={authStore.isLoading} disabled={authStore.isLoading}>
		<span>Reset Password</span>
	</Button>
</form>
