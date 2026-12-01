<script lang="ts">
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import { Megaphone } from 'lucide-svelte';
</script>

<div class="space-y-6">
	<div>
		<h1 class="text-2xl font-semibold tracking-tight text-foreground">Paid Ad Campaigns</h1>
		<p class="text-xs text-muted-foreground mt-1">Launch and monitor Meta Ads, Google Ads, and Click-to-WhatsApp campaigns.</p>
	</div>

	<EmptyState
		title="Paid Ad Launcher is scheduled for Milestone 7"
		description="Connect Meta, Google Ads, and WhatsApp Business accounts to launch multi-channel campaigns."
	>
		{#snippet icon()}
			<Megaphone class="w-5 h-5" />
		{/snippet}
	</EmptyState>
</div>
