<script lang="ts">
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import { Palette } from 'lucide-svelte';
</script>

<div class="space-y-6">
	<div>
		<h1 class="text-2xl font-semibold tracking-tight text-foreground">Brand Kit Studio</h1>
		<p class="text-xs text-muted-foreground mt-1">Manage your logo, color palette, typography, and brand voice.</p>
	</div>

	<EmptyState
		title="Brand Kit Studio is scheduled for Milestone 4"
		description="Configure primary/accent colors, transparent PNG logos, and brand tone for automated poster generation."
	>
		{#snippet icon()}
			<Palette class="w-5 h-5" />
		{/snippet}
	</EmptyState>
</div>
