<script lang="ts">
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import Input from '$lib/components/ui/Input.svelte';

	interface Props {
		onSuccess?: () => void;
	}

	let { onSuccess }: Props = $props();

	let fullName = $state('');
	let email = $state('');
	let password = $state('');

	let combinedError = $derived(authStore.errorMessage ?? workspaceStore.errorMessage);
	let isBusy = $derived(authStore.isLoading || workspaceStore.isLoading);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		const success = await authStore.register(email, password, fullName);
		if (!success) {
			return;
		}

		// Create default workspace for new user
		const orgName = fullName.trim() ? `${fullName.trim()}'s Workspace` : 'Primary Workspace';
		const ws = await workspaceStore.createWorkspace(orgName);
		if (ws && onSuccess) {
			onSuccess();
		}
	}
</script>

<form onsubmit={handleSubmit} class="space-y-4 w-full">
	{#if combinedError}
		<div
			role="alert"
			class="p-3 text-xs rounded-lg bg-destructive/10 text-destructive border border-destructive/20"
		>
			{combinedError}
		</div>
	{/if}

	<Input
		type="text"
		label="Full Name"
		placeholder="Jane Doe"
		bind:value={fullName}
		required
	/>

	<Input
		type="email"
		label="Work Email"
		placeholder="jane@agency.com"
		bind:value={email}
		required
	/>

	<Input
		type="password"
		label="Password (min. 8 characters)"
		placeholder="••••••••"
		bind:value={password}
		required
	/>

	<Button type="submit" variant="primary" size="lg" loading={isBusy} disabled={isBusy}>
		<span>Create Account</span>
	</Button>
</form>
