<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		title: string;
		description: string;
		icon?: Snippet;
		action?: Snippet;
	}

	let { title, description, icon, action }: Props = $props();
</script>

<div class="flex flex-col items-center justify-center text-center p-10 rounded-xl border border-dashed border-border bg-card space-y-4">
	{#if icon}
		<div class="w-10 h-10 rounded-full bg-muted flex items-center justify-center text-muted-foreground">
			{@render icon()}
		</div>
	{/if}

	<div class="space-y-1 max-w-md">
		<h3 class="text-sm font-semibold text-foreground">{title}</h3>
		<p class="text-xs text-muted-foreground">{description}</p>
	</div>

	{#if action}
		<div class="pt-1">
			{@render action()}
		</div>
	{/if}
</div>
