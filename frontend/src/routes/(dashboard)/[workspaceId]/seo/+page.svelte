<script lang="ts">
	import { page } from '$app/stores';
	import Button from '$lib/components/ui/Button.svelte';
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import HelpTip from '$lib/components/ui/HelpTip.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { seoStore } from '$lib/stores/seo.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import {
		AlertCircle,
		CheckCircle2,
		FileText,
		Search,
		SearchCheck,
		Sparkles,
		Trash2,
		XCircle
	} from 'lucide-svelte';

	let workspaceId = $derived($page.params.workspaceId ?? workspaceStore.currentWorkspace?.id ?? '');
	let lastLoadedWs = $state('');

	let seedTopic = $state('');
	let targetKeyword = $state('');
	let articleTopic = $state('');

	// Editor state synced from selectedArticle
	let editTitle = $state('');
	let editSlug = $state('');
	let editMeta = $state('');
	let editMarkdown = $state('');
	let editStatus = $state<'draft' | 'ready' | 'published'>('draft');
	let lastSyncedArticleId = $state('');

	$effect(() => {
		const targetWsId = workspaceId;
		if (!targetWsId || targetWsId === lastLoadedWs) return;
		lastLoadedWs = targetWsId;
		seoStore.clearMessages();
		seoStore.loadAll(targetWsId);
	});

	$effect(() => {
		const art = seoStore.selectedArticle;
		if (!art || art.id === lastSyncedArticleId) return;
		lastSyncedArticleId = art.id;
		editTitle = art.title;
		editSlug = art.slug;
		editMeta = art.metaDescription;
		editMarkdown = art.contentMarkdown;
		editStatus = art.status;
	});

	async function handleScout(e: SubmitEvent) {
		e.preventDefault();
		if (!seedTopic.trim()) return;
		await seoStore.scoutKeywords(workspaceId, seedTopic.trim());
		seedTopic = '';
	}

	async function handleGenerateArticle(e: SubmitEvent) {
		e.preventDefault();
		if (!targetKeyword.trim()) return;
		const created = await seoStore.generateArticle(workspaceId, {
			targetKeyword: targetKeyword.trim(),
			topic: articleTopic.trim() || undefined
		});
		if (created) {
			lastSyncedArticleId = '';
		}
	}

	async function handleSaveArticle(e: SubmitEvent) {
		e.preventDefault();
		const art = seoStore.selectedArticle;
		if (!art) return;
		const updated = await seoStore.saveArticle(workspaceId, art.id, {
			targetKeyword: art.targetKeyword,
			title: editTitle.trim(),
			slug: editSlug.trim(),
			metaDescription: editMeta.trim(),
			contentMarkdown: editMarkdown,
			status: editStatus
		});
		if (updated) {
			lastSyncedArticleId = '';
		}
	}

	function scoreColorClass(score: number): string {
		if (score >= 80) return 'text-emerald-600 dark:text-emerald-400';
		if (score >= 50) return 'text-amber-600 dark:text-amber-400';
		return 'text-destructive';
	}
</script>

<div class="max-w-6xl mx-auto space-y-6">
	<header class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 border-b border-border pb-4">
		<div>
			<h1 class="text-2xl font-bold text-foreground tracking-tight">SEO Studio</h1>
			<p class="text-sm text-muted-foreground mt-1">
				Scout high-intent keywords, draft brand-voice articles, and optimize your on-page SEO score.
			</p>
		</div>
		<div class="flex items-center gap-4 text-xs text-muted-foreground">
			<span>
				Tracked Keywords: <strong class="text-foreground">{seoStore.keywords.length}</strong>
			</span>
			<span>
				Avg SEO Score: <strong class="text-foreground">{seoStore.averageScore}/100</strong>
			</span>
		</div>
	</header>

	{#if seoStore.errorMessage}
		<div
			role="alert"
			class="flex items-center gap-2.5 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{seoStore.errorMessage}</span>
		</div>
	{/if}

	{#if seoStore.successMessage}
		<div
			role="status"
			class="flex items-center gap-2.5 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-700 dark:text-emerald-400"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{seoStore.successMessage}</span>
		</div>
	{/if}

	<!-- Top Row: Keyword Scout + Article Generator -->
	<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
		<section class="rounded-xl border border-border bg-card p-5 space-y-4">
			<div class="flex items-center gap-2">
				<Search class="w-4 h-4 text-primary" />
				<h2 class="text-base font-semibold text-foreground">Keyword Scout</h2>
				<HelpTip label="Help for Keyword Scout" text="Enter a broad topic to discover search phrases your customers use. 'Vol' is estimated monthly searches; 'KD' (Keyword Difficulty 0-100) shows how hard it is to rank—lower is easier." />
			</div>

			<form onsubmit={handleScout} class="flex gap-2">
				<input
					type="text"
					aria-label="Seed topic"
					bind:value={seedTopic}
					placeholder="e.g. whatsapp marketing, dental clinic..."
					class="flex-1 rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
				/>
				<Button type="submit" variant="primary" size="sm" loading={seoStore.isScouting}>
					Scout
				</Button>
			</form>

			{#if seoStore.isLoading}
				<Skeleton class="h-24 w-full" />
			{:else if seoStore.keywords.length === 0}
				<p class="text-xs text-muted-foreground">
					Enter a seed topic above to discover commercial and informational keyword opportunities.
				</p>
			{:else}
				<div class="max-h-60 overflow-y-auto divide-y divide-border rounded-lg border border-border">
					{#each seoStore.keywords as kw (kw.id)}
						<div class="flex items-center justify-between gap-3 px-3 py-2.5 text-xs">
							<div class="min-w-0">
								<p class="font-medium text-foreground truncate">{kw.keyword}</p>
								<p class="text-muted-foreground">
									{kw.searchIntent} • Vol ~{kw.searchVolumeEst} • KD {kw.difficultyScore}/100
								</p>
							</div>
							<div class="flex items-center gap-1.5 shrink-0">
								<Button
									variant="outline"
									size="sm"
									onclick={() => {
										targetKeyword = kw.keyword;
									}}
								>
									Use
								</Button>
								<button
									type="button"
									class="p-1 text-muted-foreground hover:text-destructive"
									aria-label="Delete keyword"
									onclick={() => seoStore.deleteKeyword(workspaceId, kw.id)}
								>
									<Trash2 class="w-3.5 h-3.5" />
								</button>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</section>

		<section class="rounded-xl border border-border bg-card p-5 space-y-4">
			<div class="flex items-center gap-2">
				<Sparkles class="w-4 h-4 text-primary" />
				<h2 class="text-base font-semibold text-foreground">AI Brand-Voice Article Generator</h2>
			</div>

			<form onsubmit={handleGenerateArticle} class="space-y-3">
				<div>
					<label for="seo-kw" class="block text-xs font-medium text-muted-foreground mb-1">
						Target Keyword
					</label>
					<input
						id="seo-kw"
						type="text"
						bind:value={targetKeyword}
						placeholder="e.g. whatsapp marketing automation"
						required
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					/>
				</div>
				<div>
					<label for="seo-topic" class="block text-xs font-medium text-muted-foreground mb-1">
						Angle / Topic (optional)
					</label>
					<input
						id="seo-topic"
						type="text"
						bind:value={articleTopic}
						placeholder="e.g. How SMBs convert Meta ad leads in under 60 seconds"
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					/>
				</div>
				<div class="flex justify-end">
					<Button type="submit" variant="primary" size="sm" loading={seoStore.isGenerating}>
						Generate Brand-Voice Draft
					</Button>
				</div>
			</form>
		</section>
	</div>

	<!-- Bottom Row: Article List + Editor + On-Page SEO Checklist -->
	{#if seoStore.articles.length === 0 && !seoStore.isLoading}
		<EmptyState
			title="No SEO articles yet"
			description="Scout a keyword or enter a target keyword above to generate your first brand-voice SEO draft."
		>
			{#snippet icon()}
				<SearchCheck class="w-6 h-6 text-muted-foreground" />
			{/snippet}
		</EmptyState>
	{:else if seoStore.articles.length > 0}
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
			<!-- Article Selector -->
			<aside class="lg:col-span-3 space-y-2">
				<h2 class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
					Articles ({seoStore.articles.length})
				</h2>
				<div class="space-y-2">
					{#each seoStore.articles as art (art.id)}
						<div
							class="rounded-lg border p-3 text-xs transition-colors {seoStore.selectedArticle?.id ===
							art.id
								? 'border-primary bg-primary/5'
								: 'border-border bg-card hover:bg-muted/40'}"
						>
							<button
								type="button"
								class="w-full text-left"
								onclick={() => {
									lastSyncedArticleId = '';
									seoStore.selectArticle(art);
								}}
							>
								<p class="font-medium text-foreground line-clamp-2">{art.title}</p>
								<div class="flex items-center justify-between mt-1.5 text-muted-foreground">
									<span class="uppercase">{art.status}</span>
									<span class="font-semibold {scoreColorClass(art.seoScore)}">
										{art.seoScore}/100
									</span>
								</div>
							</button>
						</div>
					{/each}
				</div>
			</aside>

			<!-- Article Editor & Live Checklist -->
			{#if seoStore.selectedArticle}
				{@const active = seoStore.selectedArticle}
				<form
					onsubmit={handleSaveArticle}
					class="lg:col-span-6 rounded-xl border border-border bg-card p-5 space-y-4"
				>
					<div class="flex items-center justify-between">
						<h2 class="text-base font-semibold text-foreground flex items-center gap-2">
							<FileText class="w-4 h-4 text-primary" />
							<span>Article Editor</span>
						</h2>
						<div class="flex items-center gap-2">
							<select
								aria-label="Article status"
								bind:value={editStatus}
								class="rounded-lg border border-border bg-background px-2.5 py-1 text-xs text-foreground"
							>
								<option value="draft">Draft</option>
								<option value="ready">Ready</option>
								<option value="published">Published</option>
							</select>
							<button
								type="button"
								class="p-1.5 text-muted-foreground hover:text-destructive"
								aria-label="Delete article"
								onclick={() => seoStore.deleteArticle(workspaceId, active.id)}
							>
								<Trash2 class="w-4 h-4" />
							</button>
						</div>
					</div>

					<div>
						<label for="edit-title" class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground mb-1">
							<span>SEO Title</span>
							<HelpTip label="Help for SEO Title" text="The clickable headline shown in Google search results. Aim for 30-60 characters and include your target keyword." />
						</label>
						<input
							id="edit-title"
							type="text"
							bind:value={editTitle}
							required
							class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
						/>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div>
							<label for="edit-slug" class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground mb-1">
								<span>URL Slug</span>
								<HelpTip label="Help for URL Slug" text="The web address ending for this post (e.g. yoursite.com/blog/your-slug). Keep it short and include your target keyword." />
							</label>
							<input
								id="edit-slug"
								type="text"
								bind:value={editSlug}
								class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
							/>
						</div>
						<div>
							<label for="edit-kw" class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground mb-1">
								<span>Target Keyword</span>
								<HelpTip label="Help for Target Keyword" text="The main search phrase you want this article to rank for on Google." />
							</label>
							<input
								id="edit-kw"
								type="text"
								value={active.targetKeyword}
								disabled
								class="w-full rounded-lg border border-border bg-muted px-3 py-2 text-sm text-muted-foreground"
							/>
						</div>
					</div>

					<div>
						<label for="edit-meta" class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground mb-1">
							<span>Meta Description</span>
							<HelpTip label="Help for Meta Description" text="The 1-2 sentence summary shown below your title in Google results. Aim for 120-160 characters." />
						</label>
						<textarea
							id="edit-meta"
							rows={2}
							bind:value={editMeta}
							class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
						></textarea>
					</div>

					<div>
						<label for="edit-md" class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground mb-1">
							<span>Markdown Content</span>
							<HelpTip label="Help for Markdown Content" text="Plain-text formatting: start headings with ##, wrap **bold** in double asterisks, and aim for 300+ words." />
						</label>
						<textarea
							id="edit-md"
							rows={12}
							bind:value={editMarkdown}
							class="w-full rounded-lg border border-border bg-background px-3 py-2 text-xs font-mono text-foreground"
						></textarea>
					</div>

					<div class="flex justify-end">
						<Button type="submit" variant="primary" size="sm" loading={seoStore.isSaving}>
							Save & Re-score SEO
						</Button>
					</div>
				</form>

				<!-- On-Page SEO Checklist -->
				<section class="lg:col-span-3 rounded-xl border border-border bg-card p-5 space-y-4">
					<div class="flex items-center justify-between border-b border-border pb-3">
						<h3 class="text-sm font-semibold text-foreground">On-Page SEO</h3>
						<span class="text-xl font-bold {scoreColorClass(active.seoScore)}">
							{active.seoScore}/100
						</span>
					</div>

					<ul class="space-y-2.5">
						{#each active.checklist as item (item.id)}
							<li class="flex items-start gap-2 text-xs">
								{#if item.passed}
									<CheckCircle2 class="w-4 h-4 text-emerald-500 shrink-0 mt-0.5" />
								{:else}
									<XCircle class="w-4 h-4 text-destructive shrink-0 mt-0.5" />
								{/if}
								<div>
									<p class="font-medium text-foreground">{item.label}</p>
									<p class="text-muted-foreground">{item.detail}</p>
								</div>
							</li>
						{/each}
					</ul>
				</section>
			{/if}
		</div>
	{/if}
</div>
