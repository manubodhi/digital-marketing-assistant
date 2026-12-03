<script lang="ts">
	import { onMount } from 'svelte';
	import '../app.css';
	import '$lib/stores/theme.svelte';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';

	let { children } = $props();

	onMount(async () => {
		const authenticated = await authStore.initializeSession();
		if (authenticated && workspaceStore.workspaces.length === 0) {
			await workspaceStore.loadWorkspaces();
		}
	});
</script>

<div class="min-h-screen bg-background text-foreground antialiased flex flex-col">
	{@render children()}
</div>
