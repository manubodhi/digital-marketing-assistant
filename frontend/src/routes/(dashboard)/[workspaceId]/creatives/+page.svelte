<script lang="ts">
	import { onDestroy } from 'svelte';
	import { page } from '$app/stores';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import { brandKitStore } from '$lib/stores/brand-kit.svelte';
	import { creativesStore } from '$lib/stores/creatives.svelte';
	import type {
		GenerateCreativeRequest,
		UpsertWorkspaceAIConfigRequest
	} from '$lib/api/client';
	import AIConfigPanel from '$lib/components/creatives/AIConfigPanel.svelte';
	import CreativeComposer from '$lib/components/creatives/CreativeComposer.svelte';
	import CreativePreview from '$lib/components/creatives/CreativePreview.svelte';
	import CreativeLibraryGrid from '$lib/components/creatives/CreativeLibraryGrid.svelte';
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { AlertCircle, CheckCircle2, Sparkles } from 'lucide-svelte';

	let workspaceId = $derived($page.params.workspaceId ?? '');
	let activeWorkspace = $derived(workspaceStore.workspaces.find((w) => w.id === workspaceId));
	let currentUserRole = $derived<'owner' | 'admin' | 'member'>(activeWorkspace?.role ?? 'member');
	let canDelete = $derived(currentUserRole === 'owner' || currentUserRole === 'admin');

	let lastLoadedWorkspaceId = '';

	$effect(() => {
		const targetWsId = workspaceId;
		if (!targetWsId || !authStore.isAuthenticated || targetWsId === lastLoadedWorkspaceId) {
			return;
		}
		lastLoadedWorkspaceId = targetWsId;
		creativesStore.clearMessages();
		void Promise.all([
			brandKitStore.loadBrandKit(targetWsId),
			creativesStore.loadAIConfig(targetWsId),
			creativesStore.loadCreatives(targetWsId)
		]);
	});

	onDestroy(() => {
		creativesStore.stopPolling();
	});

	async function handleGenerate(payload: GenerateCreativeRequest): Promise<void> {
		if (!workspaceId) return;
		await creativesStore.generateCreative(workspaceId, payload);
	}

	async function handleDelete(creativeId: string): Promise<void> {
		if (!workspaceId || !canDelete) return;
		await creativesStore.deleteCreative(workspaceId, creativeId);
	}

	async function handleSaveAIConfig(payload: UpsertWorkspaceAIConfigRequest): Promise<boolean> {
		if (!workspaceId || !canDelete) return false;
		const saved = await creativesStore.saveAIConfig(workspaceId, payload);
		return saved !== null;
	}

	async function handleRemoveAIConfig(): Promise<boolean> {
		if (!workspaceId || !canDelete) return false;
		return creativesStore.removeAIConfig(workspaceId);
	}
</script>

<div class="max-w-5xl mx-auto space-y-6">
	<div class="space-y-1">
		<h1 class="text-2xl font-semibold tracking-tight text-foreground">AI Creative Studio</h1>
		<p class="text-sm text-muted-foreground">
			Generate brand-consistent posters, Instagram Reels, ad copy variants, and campaign hashtags.
		</p>
	</div>

	{#if creativesStore.errorMessage}
		<div
			role="alert"
			class="px-4 py-3 rounded-xl border border-destructive/30 bg-destructive/10 text-destructive text-xs flex items-center gap-2"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{creativesStore.errorMessage}</span>
		</div>
	{/if}

	{#if creativesStore.successMessage}
		<div
			role="status"
			class="px-4 py-3 rounded-xl border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 text-xs flex items-center gap-2"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{creativesStore.successMessage}</span>
		</div>
	{/if}

	<AIConfigPanel
		config={creativesStore.aiConfig}
		canEdit={canDelete}
		isSaving={creativesStore.isSavingAIConfig}
		onSave={handleSaveAIConfig}
		onRemove={handleRemoveAIConfig}
	/>

	<CreativeComposer
		{workspaceId}
		brandKit={brandKitStore.brandKit}
		isGenerating={creativesStore.isGenerating}
		onGenerate={handleGenerate}
	/>

	{#if creativesStore.isLoading}
		<div class="grid grid-cols-1 lg:grid-cols-[1.1fr_1fr] gap-6">
			<Skeleton class="h-80 w-full rounded-2xl" />
			<Skeleton class="h-80 w-full rounded-2xl" />
		</div>
	{:else if creativesStore.creatives.length === 0}
		<EmptyState
			title="No creatives generated yet"
			description="Choose a festival preset or write a campaign brief above to produce your first poster, copy variants, or vertical Reel."
		>
			{#snippet icon()}
				<Sparkles class="w-6 h-6 text-primary" />
			{/snippet}
		</EmptyState>
	{:else}
		{#if creativesStore.selectedCreative}
			<CreativePreview
				creative={creativesStore.selectedCreative}
				{canDelete}
				isDeleting={creativesStore.deletingId === creativesStore.selectedCreative.id}
				onDelete={handleDelete}
			/>
		{/if}

		<CreativeLibraryGrid
			creatives={creativesStore.creatives}
			selectedId={creativesStore.selectedCreative?.id ?? null}
			onSelect={(id) => creativesStore.selectCreative(id)}
		/>
	{/if}
</div>
