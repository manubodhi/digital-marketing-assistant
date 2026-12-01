<script lang="ts">
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import { CalendarDays } from 'lucide-svelte';
</script>

<div class="space-y-6">
	<div>
		<h1 class="text-2xl font-semibold tracking-tight text-foreground">Social Content Calendar</h1>
		<p class="text-xs text-muted-foreground mt-1">Schedule festival posters, daily posts, and Reels across connected accounts.</p>
	</div>

	<EmptyState
		title="Social Scheduler is scheduled for Milestone 6"
		description="Auto-publish scheduled creatives directly to Instagram Business and Facebook Pages."
	>
		{#snippet icon()}
			<CalendarDays class="w-5 h-5" />
		{/snippet}
	</EmptyState>
</div>
