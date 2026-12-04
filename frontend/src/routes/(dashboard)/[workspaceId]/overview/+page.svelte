<script lang="ts">
	import { page } from '$app/stores';
	import Button from '$lib/components/ui/Button.svelte';
	import HelpTip from '$lib/components/ui/HelpTip.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { analyticsStore } from '$lib/stores/analytics.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import {
		AlertCircle,
		Bot,
		CheckCircle2,
		Download,
		RefreshCw,
		Sparkles,
		TrendingUp,
		X
	} from 'lucide-svelte';

	let workspaceId = $derived($page.params.workspaceId ?? workspaceStore.currentWorkspace?.id ?? '');
	let lastLoadedWs = $state('');

	$effect(() => {
		const targetWsId = workspaceId;
		if (!targetWsId || targetWsId === lastLoadedWs) return;
		lastLoadedWs = targetWsId;
		analyticsStore.clearMessages();
		analyticsStore.loadOverview(targetWsId);
	});

	function severityClass(severity: string): string {
		switch (severity) {
			case 'high':
				return 'bg-destructive/10 text-destructive border-destructive/20';
			case 'medium':
				return 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20';
			default:
				return 'bg-blue-500/10 text-blue-600 dark:text-blue-400 border-blue-500/20';
		}
	}

	async function handleFilterChange() {
		if (!workspaceId) return;
		await analyticsStore.loadOverview(workspaceId);
	}
</script>

<div class="space-y-8 max-w-6xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4 border-b border-border pb-4">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-foreground">
				Unified Analytics & AI Optimizer
			</h1>
			<p class="text-xs text-muted-foreground mt-1">
				Workspace: <span class="font-medium text-foreground">{workspaceStore.currentWorkspace?.name ?? 'Active Tenant'}</span>
				• Cross-channel spend, CTR, CPL, ROAS, and autonomous optimization rules.
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<select
				aria-label="Date range"
				bind:value={analyticsStore.days}
				onchange={handleFilterChange}
				class="rounded-lg border border-border bg-background px-3 py-1.5 text-xs text-foreground"
			>
				<option value={7}>Last 7 days</option>
				<option value={30}>Last 30 days</option>
				<option value={90}>Last 90 days</option>
			</select>

			<select
				aria-label="Channel filter"
				bind:value={analyticsStore.channelFilter}
				onchange={handleFilterChange}
				class="rounded-lg border border-border bg-background px-3 py-1.5 text-xs text-foreground"
			>
				<option value="">All Channels</option>
				<option value="meta">Meta Ads</option>
				<option value="google">Google Ads</option>
				<option value="whatsapp">WhatsApp</option>
				<option value="organic">Organic Social</option>
				<option value="leads">Leads CRM</option>
			</select>

			<Button
				variant="outline"
				size="sm"
				loading={analyticsStore.isSyncing}
				onclick={() => analyticsStore.syncNow(workspaceId)}
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5" />
				<span>Sync Metrics</span>
			</Button>

			<Button variant="outline" size="sm" onclick={() => analyticsStore.exportCsv(workspaceId)}>
				<Download class="w-3.5 h-3.5 mr-1.5" />
				<span>Export Report</span>
			</Button>

			<a href="/{workspaceId}/creatives">
				<Button variant="primary" size="sm">
					<Sparkles class="w-3.5 h-3.5 mr-1.5" />
					<span>Create Poster</span>
				</Button>
			</a>
		</div>
	</div>

	{#if analyticsStore.errorMessage}
		<div
			role="alert"
			class="flex items-center gap-2.5 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{analyticsStore.errorMessage}</span>
		</div>
	{/if}

	{#if analyticsStore.successMessage}
		<div
			role="status"
			class="flex items-center gap-2.5 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-700 dark:text-emerald-400"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{analyticsStore.successMessage}</span>
		</div>
	{/if}

	{#if analyticsStore.isLoading && !analyticsStore.overview}
		<div class="grid grid-cols-1 md:grid-cols-4 gap-4">
			<Skeleton class="h-24 w-full" />
			<Skeleton class="h-24 w-full" />
			<Skeleton class="h-24 w-full" />
			<Skeleton class="h-24 w-full" />
		</div>
	{:else if analyticsStore.overview}
		{@const kpis = analyticsStore.overview.kpis}
		<!-- Primary KPI Grid -->
		<section class="grid grid-cols-2 lg:grid-cols-5 gap-4" aria-label="Key Performance Indicators">
			<div class="p-4 rounded-xl border border-border bg-card">
				<span class="inline-flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
					Total Ad Spend
					<HelpTip label="Help for Total Ad Spend" text="Combined paid advertising spend across Meta, Google, and WhatsApp during the selected date range." />
				</span>
				<p class="text-2xl font-bold text-foreground mt-1">${kpis.totalSpend.toFixed(2)}</p>
				<p class="text-xs text-muted-foreground mt-1">
					{kpis.activeCampaigns} active campaigns
				</p>
			</div>

			<div class="p-4 rounded-xl border border-border bg-card">
				<span class="inline-flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
					Blended CTR
					<HelpTip label="Help for Blended CTR" text="Click-Through Rate: percentage of ad viewers who clicked your ad. Healthy campaigns typically see 1% or higher." />
				</span>
				<p class="text-2xl font-bold text-foreground mt-1">{kpis.ctr.toFixed(2)}%</p>
				<p class="text-xs text-muted-foreground mt-1">
					{kpis.clicks.toLocaleString()} / {kpis.impressions.toLocaleString()} impr.
				</p>
			</div>

			<div class="p-4 rounded-xl border border-border bg-card">
				<span class="inline-flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
					Cost Per Lead (CPL)
					<HelpTip label="Help for Cost Per Lead" text="Average ad spend divided by total leads captured. Lower CPL means more efficient lead generation." />
				</span>
				<p class="text-2xl font-bold text-foreground mt-1">${kpis.cpl.toFixed(2)}</p>
				<p class="text-xs text-muted-foreground mt-1">
					{kpis.totalCrmLeads} CRM leads captured
				</p>
			</div>

			<div class="p-4 rounded-xl border border-border bg-card">
				<span class="inline-flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
					Blended ROAS
					<HelpTip label="Help for Blended ROAS" text="Return On Ad Spend: revenue earned for every $1 spent (e.g., 2.5x means $2.50 back per $1 spent)." />
				</span>
				<p class="text-2xl font-bold text-emerald-600 dark:text-emerald-400 mt-1">
					{kpis.roas.toFixed(2)}x
				</p>
				<p class="text-xs text-muted-foreground mt-1">
					${kpis.revenue.toFixed(2)} attributed rev.
				</p>
			</div>

			<div class="p-4 rounded-xl border border-border bg-card">
				<span class="inline-flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
					Organic Engagement
					<HelpTip label="Help for Organic Engagement" align="end" text="Likes, comments, shares, and interactions from your scheduled organic social posts." />
				</span>
				<p class="text-2xl font-bold text-foreground mt-1">
					{kpis.engagement.toLocaleString()}
				</p>
				<p class="text-xs text-muted-foreground mt-1">
					{kpis.scheduledPosts} scheduled/published
				</p>
			</div>
		</section>

		<!-- Channel Performance Breakdown -->
		<section class="rounded-xl border border-border bg-card p-5 space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-base font-semibold text-foreground flex items-center gap-2">
					<TrendingUp class="w-4 h-4 text-primary" />
					<span>Channel Performance Breakdown ({analyticsStore.days}d)</span>
				</h2>
			</div>

			{#if analyticsStore.overview.channelSummary.length === 0}
				<p class="text-xs text-muted-foreground">
					No channel metrics recorded for this period yet. Click <strong>Sync Metrics</strong> to aggregate live campaign, organic, and CRM lead data.
				</p>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-left border-collapse text-sm">
						<thead>
							<tr class="border-b border-border text-xs font-medium text-muted-foreground">
								<th class="py-2.5 pr-4">Channel</th>
								<th class="py-2.5 pr-4">Spend</th>
								<th class="py-2.5 pr-4">Impressions</th>
								<th class="py-2.5 pr-4">CTR</th>
								<th class="py-2.5 pr-4">Leads</th>
								<th class="py-2.5 pr-4">CPL</th>
								<th class="py-2.5">ROAS</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-border">
							{#each analyticsStore.overview.channelSummary as ch (ch.channel)}
								<tr>
									<td class="py-2.5 pr-4 font-medium uppercase text-xs text-foreground">
										{ch.channel}
									</td>
									<td class="py-2.5 pr-4">${ch.spend.toFixed(2)}</td>
									<td class="py-2.5 pr-4">{ch.impressions.toLocaleString()}</td>
									<td class="py-2.5 pr-4">{ch.ctr.toFixed(2)}%</td>
									<td class="py-2.5 pr-4">{ch.leadsCount}</td>
									<td class="py-2.5 pr-4">${ch.cpl.toFixed(2)}</td>
									<td class="py-2.5 font-medium">{ch.roas.toFixed(2)}x</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</section>

		<!-- Autonomous AI Optimizer -->
		<section class="rounded-xl border border-border bg-card p-5 space-y-4">
			<div class="flex items-center justify-between">
				<div>
					<h2 class="text-base font-semibold text-foreground flex items-center gap-2">
						<Bot class="w-4 h-4 text-primary" />
						<span>Autonomous AI Optimizer</span>
						<HelpTip label="Help for Autonomous AI Optimizer" text="Automatically scans your campaigns for ad fatigue (CTR under 1%), wasted spend with zero leads, and high-ROAS channels ready to scale. Approving marks an alert reviewed." />
					</h2>
					<p class="text-xs text-muted-foreground mt-0.5">
						Detects ad fatigue, CPL anomalies, and budget scaling opportunities across all channels.
					</p>
				</div>
				<span class="text-xs font-medium text-muted-foreground">
					{analyticsStore.pendingRecommendations.length} pending
				</span>
			</div>

			{#if analyticsStore.pendingRecommendations.length === 0}
				<p class="text-xs text-muted-foreground">
					All caught up! No pending optimization alerts right now.
				</p>
			{:else}
				<div class="space-y-3">
					{#each analyticsStore.pendingRecommendations as rec (rec.id)}
						<div class="rounded-lg border border-border bg-background p-4 flex flex-col md:flex-row md:items-center md:justify-between gap-4">
							<div class="space-y-1">
								<div class="flex items-center gap-2">
									<span
										class="rounded-full border px-2 py-0.5 text-[10px] font-semibold uppercase {severityClass(
											rec.severity
										)}"
									>
										{rec.severity}
									</span>
									<span class="text-[11px] font-mono text-muted-foreground">
										{rec.category}
									</span>
								</div>
								<h3 class="text-sm font-semibold text-foreground">{rec.title}</h3>
								<p class="text-xs text-muted-foreground">{rec.rationale}</p>
								<p class="text-xs text-foreground font-medium">
									Recommended: {rec.suggestedAction}
								</p>
							</div>

							<div class="flex items-center gap-2 shrink-0">
								<Button
									variant="primary"
									size="sm"
									loading={analyticsStore.actionId === rec.id}
									onclick={() => analyticsStore.approveRecommendation(workspaceId, rec.id)}
								>
									Approve
								</Button>
								<Button
									variant="outline"
									size="sm"
									loading={analyticsStore.actionId === rec.id}
									onclick={() => analyticsStore.dismissRecommendation(workspaceId, rec.id)}
								>
									<X class="w-3.5 h-3.5 mr-1" />
									Dismiss
								</Button>
							</div>
						</div>
					{/each}
				</div>
			{/if}

			{#if analyticsStore.resolvedRecommendations.length > 0}
				<div class="border-t border-border pt-3">
					<h3 class="text-xs font-semibold text-muted-foreground mb-2">
						Recently Resolved ({analyticsStore.resolvedRecommendations.length})
					</h3>
					<ul class="space-y-1.5 text-xs text-muted-foreground">
						{#each analyticsStore.resolvedRecommendations.slice(0, 5) as rec (rec.id)}
							<li class="flex items-center justify-between">
								<span>{rec.title}</span>
								<span class="uppercase font-medium text-foreground">{rec.status}</span>
							</li>
						{/each}
					</ul>
				</div>
			{/if}
		</section>
	{/if}
</div>
