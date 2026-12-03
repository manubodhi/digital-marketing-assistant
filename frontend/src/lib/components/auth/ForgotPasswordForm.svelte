<script lang="ts">
	import { authStore } from '$lib/stores/auth.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import Input from '$lib/components/ui/Input.svelte';

	let email = $state('');

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		await authStore.forgotPassword(email);
	}
</script>

<form onsubmit={handleSubmit} class="space-y-4 w-full">
	{#if authStore.errorMessage}
		<div
			role="alert"
			class="p-3 text-xs rounded-lg bg-destructive/10 text-destructive border border-destructive/20"
		>
			{authStore.errorMessage}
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
		type="email"
		label="Work Email"
		placeholder="name@agency.com"
		bind:value={email}
		required
	/>

	<Button type="submit" variant="primary" size="lg" loading={authStore.isLoading} disabled={authStore.isLoading}>
		<span>Send Reset Link</span>
	</Button>
</form>
