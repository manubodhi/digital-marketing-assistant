<script lang="ts">
	import { page } from '$app/stores';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import { creativesStore } from '$lib/stores/creatives.svelte';
	import {
		AD_CHANNEL_OPTIONS,
		campaignsStore,
		type AdChannel
	} from '$lib/stores/campaigns.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import Select from '$lib/components/ui/Select.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import {
		AlertCircle,
		CheckCircle2,
		Lock,
		Megaphone,
		Pause,
		Play,
		Rocket,
		Trash2
	} from 'lucide-svelte';

	let workspaceId = $derived($page.params.workspaceId ?? '');
	let activeWorkspace = $derived(workspaceStore.workspaces.find((w) => w.id === workspaceId));
	let currentUserRole = $derived<'owner' | 'admin' | 'member'>(activeWorkspace?.role ?? 'member');
	let canManage = $derived(currentUserRole === 'owner' || currentUserRole === 'admin');

	let channel = $state<AdChannel>('meta');
	let objective = $state('lead_gen');
	let campaignName = $state('');
	let dailyBudget = $state('35');
	let creativeId = $state('');
	let locationsText = $state('United States, India');
	let ageMin = $state('21');
	let ageMax = $state('45');
	let keywordsText = $state('');
	let whatsappGreeting = $state('Hi! Tell us what offer you are interested in today.');
	let localError = $state<string | null>(null);

	let lastLoadedWorkspaceId = '';

	let currentChannelMeta = $derived(
		AD_CHANNEL_OPTIONS.find((c) => c.id === channel) ?? AD_CHANNEL_OPTIONS[0]
	);
	let objectiveOptions = $derived(currentChannelMeta.objectives);

	let readyCreatives = $derived(creativesStore.creatives.filter((c) => c.status === 'ready'));
	let creativeOptions = $derived([
		{ value: '', label: 'None (Text / Search only)' },
		...readyCreatives.map((c) => ({
			value: c.id,
			label: `${c.mediaType.toUpperCase()} (${c.aspectRatio}) — ${c.prompt.slice(0, 40)}`
		}))
	]);

	function selectChannel(next: AdChannel) {
		channel = next;
		const found = AD_CHANNEL_OPTIONS.find((c) => c.id === next);
		if (found && found.objectives.length > 0) {
			objective = found.objectives[0].value;
		}
	}

	$effect(() => {
		const targetWsId = workspaceId;
		if (!targetWsId || !authStore.isAuthenticated || targetWsId === lastLoadedWorkspaceId) {
			return;
		}
		lastLoadedWorkspaceId = targetWsId;
		campaignsStore.clearMessages();
		void Promise.all([
			creativesStore.loadCreatives(targetWsId),
			campaignsStore.loadCampaigns(targetWsId)
		]);
	});

	async function submitCampaign(launchNow: boolean) {
		if (!workspaceId || !canManage) return;
		localError = null;

		if (!campaignName.trim()) {
			localError = 'Campaign name is required.';
			return;
		}
		const budgetNum = Number.parseFloat(dailyBudget);
		if (!Number.isFinite(budgetNum) || budgetNum <= 0) {
			localError = 'Enter a valid daily budget greater than 0.';
			return;
		}

		const locations = locationsText
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);
		const keywords = keywordsText
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);

		const created = await campaignsStore.createCampaign(workspaceId, {
			channel,
			objective,
			campaignName: campaignName.trim(),
			dailyBudget: budgetNum,
			creativeId: creativeId || undefined,
			targeting: {
				locations,
				ageMin: Number.parseInt(ageMin, 10) || 18,
				ageMax: Number.parseInt(ageMax, 10) || 65,
				keywords: keywords.length > 0 ? keywords : undefined,
				whatsappGreeting: channel === 'whatsapp' ? whatsappGreeting.trim() : undefined
			},
			launchNow
		});
		if (created) {
			campaignName = '';
		}
	}

	function statusBadgeClass(status: string): string {
		switch (status) {
			case 'active':
				return 'border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400';
			case 'paused':
				return 'border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400';
			default:
				return 'border-border bg-muted text-muted-foreground';
		}
	}
</script>

<div class="max-w-5xl mx-auto space-y-6">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div class="space-y-1">
			<h1 class="text-2xl font-semibold tracking-tight text-foreground">Paid Ad Campaigns</h1>
			<p class="text-sm text-muted-foreground">
				Launch and manage Meta Ads, Google Search/PMax, and Click-to-WhatsApp funnels.
			</p>
		</div>

		{#if !canManage}
			<div
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full border border-border bg-muted/50 text-xs text-muted-foreground self-start sm:self-auto"
			>
				<Lock class="w-3.5 h-3.5" />
				<span>Read-only ({currentUserRole})</span>
			</div>
		{:else}
			<div class="text-xs text-muted-foreground">
				Active: <strong class="text-foreground">{campaignsStore.activeCount}</strong> • Daily Spend Cap:
				<strong class="text-foreground">${campaignsStore.totalDailyBudget.toFixed(2)}/day</strong>
			</div>
		{/if}
	</div>

	{#if localError || campaignsStore.errorMessage}
		<div
			role="alert"
			class="px-4 py-3 rounded-xl border border-destructive/30 bg-destructive/10 text-destructive text-xs flex items-center gap-2"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{localError ?? campaignsStore.errorMessage}</span>
		</div>
	{/if}

	{#if campaignsStore.successMessage}
		<div
			role="status"
			class="px-4 py-3 rounded-xl border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 text-xs flex items-center gap-2"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{campaignsStore.successMessage}</span>
		</div>
	{/if}

	{#if canManage}
		<form
			onsubmit={(e) => {
				e.preventDefault();
				void submitCampaign(true);
			}}
			class="rounded-2xl border border-border bg-card p-6 space-y-5 shadow-xs"
		>
			<div class="space-y-2">
				<span class="text-xs font-medium text-foreground block">Select Ad Channel</span>
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
					{#each AD_CHANNEL_OPTIONS as opt (opt.id)}
						<button
							type="button"
							onclick={() => selectChannel(opt.id)}
							aria-pressed={channel === opt.id}
							class="px-3.5 py-2.5 rounded-xl border text-left text-xs font-medium transition-colors cursor-pointer {channel ===
							opt.id
								? 'bg-primary text-primary-foreground border-primary'
								: 'bg-background text-foreground border-border hover:bg-muted/60'}"
						>
							{opt.name}
						</button>
					{/each}
				</div>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
				<Input
					id="campaign-name-input"
					label="Campaign Name"
					placeholder="e.g. Diwali WhatsApp Lead Funnel"
					bind:value={campaignName}
					required
					disabled={campaignsStore.isMutating}
				/>

				<Select
					id="campaign-objective-select"
					label="Objective"
					helpText="What you want the ad to achieve: Traffic (website clicks), Lead Gen (instant forms), Search / Performance Max (Google AI across Search, YouTube & Maps), or Click-to-WhatsApp."
					bind:value={objective}
					options={objectiveOptions}
					disabled={campaignsStore.isMutating}
				/>

				<Input
					id="campaign-budget-input"
					type="number"
					label="Daily Budget (USD)"
					helpText="Maximum average amount you are willing to spend per day on this campaign."
					bind:value={dailyBudget}
					required
					disabled={campaignsStore.isMutating}
				/>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
				<Select
					id="campaign-creative-select"
					label="Ad Creative (optional)"
					helpText="Link a poster or Reel from Creative Studio to use as the visual for this ad."
					bind:value={creativeId}
					options={creativeOptions}
					disabled={campaignsStore.isMutating}
				/>

				<Input
					id="campaign-locations-input"
					label="Target Locations"
					helpText="Countries, states, or cities where your ads should appear, separated by commas."
					placeholder="United States, India"
					bind:value={locationsText}
					disabled={campaignsStore.isMutating}
				/>

				<div class="grid grid-cols-2 gap-2.5">
					<Input
						id="campaign-age-min"
						type="number"
						label="Min Age"
						helpText="Minimum age of your target audience (18+)."
						bind:value={ageMin}
						disabled={campaignsStore.isMutating}
					/>
					<Input
						id="campaign-age-max"
						type="number"
						label="Max Age"
						helpText="Maximum age of your target audience."
						bind:value={ageMax}
						disabled={campaignsStore.isMutating}
					/>
				</div>
			</div>

			{#if channel === 'google'}
				<Input
					id="campaign-keywords-input"
					label="Search Keywords (comma-separated)"
					helpText="Phrases your customers type into Google when looking for your product or service."
					placeholder="organic green tea, festive gift box"
					bind:value={keywordsText}
					disabled={campaignsStore.isMutating}
				/>
			{:else if channel === 'whatsapp'}
				<Input
					id="campaign-wa-greeting"
					label="Click-to-WhatsApp Greeting Template"
					helpText="Pre-filled message that appears in WhatsApp when someone clicks your ad to start a chat."
					bind:value={whatsappGreeting}
					disabled={campaignsStore.isMutating}
				/>
			{/if}

			<div class="flex flex-wrap items-center justify-end gap-2.5 pt-1">
				<Button
					type="button"
					variant="outline"
					size="md"
					loading={campaignsStore.isMutating}
					onclick={() => submitCampaign(false)}
				>
					<span>Save as Draft</span>
				</Button>
				<Button type="submit" variant="primary" size="md" loading={campaignsStore.isMutating}>
					<Rocket class="w-3.5 h-3.5 mr-1.5" />
					<span>Launch Campaign</span>
				</Button>
			</div>
		</form>
	{/if}

	{#if campaignsStore.isLoading}
		<div class="space-y-3">
			<Skeleton class="h-24 w-full rounded-2xl" />
			<Skeleton class="h-24 w-full rounded-2xl" />
		</div>
	{:else if campaignsStore.campaigns.length === 0}
		<EmptyState
			title="No paid campaigns yet"
			description="Configure your ad channel, daily budget, and targeting above to launch Meta, Google, or Click-to-WhatsApp ads."
		>
			{#snippet icon()}
				<Megaphone class="w-5 h-5 text-primary" />
			{/snippet}
		</EmptyState>
	{:else}
		<section class="space-y-3" aria-labelledby="campaigns-list-heading">
			<h2 id="campaigns-list-heading" class="text-base font-semibold text-foreground">
				Workspace Ad Campaigns
			</h2>

			<div class="space-y-3">
				{#each campaignsStore.campaigns as camp (camp.id)}
					<div
						class="rounded-2xl border border-border bg-card p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
					>
						<div class="space-y-1.5 min-w-0">
							<div class="flex flex-wrap items-center gap-2">
								<span
									class="px-2 py-0.5 rounded-full text-[11px] font-medium border capitalize {statusBadgeClass(
										camp.status
									)}"
								>
									{camp.status}
								</span>
								<span class="px-2 py-0.5 rounded-full text-[11px] font-medium bg-muted text-foreground uppercase">
									{camp.channel} • {camp.objective.replaceAll('_', ' ')}
								</span>
								<span class="text-xs font-semibold text-foreground">
									${camp.dailyBudget.toFixed(2)}/day
								</span>
							</div>

							<p class="text-sm font-semibold text-foreground truncate">{camp.campaignName}</p>

							<div class="flex flex-wrap items-center gap-3 text-[11px] text-muted-foreground">
								{#if camp.targeting.locations && camp.targeting.locations.length > 0}
									<span>Locations: {camp.targeting.locations.join(', ')}</span>
								{/if}
								{#if camp.externalCampaignId}
									<span class="font-mono">Ext ID: {camp.externalCampaignId}</span>
								{/if}
								<span>
									Metrics: {camp.metrics.impressions} impr · {camp.metrics.clicks} clicks · {camp.metrics.leads} leads
								</span>
							</div>
						</div>

						{#if canManage}
							<div class="flex flex-wrap items-center gap-2 shrink-0">
								{#if camp.status === 'draft'}
									<Button
										type="button"
										variant="primary"
										size="sm"
										loading={campaignsStore.actionId === camp.id}
										onclick={() => campaignsStore.launch(workspaceId, camp.id)}
									>
										<Rocket class="w-3.5 h-3.5 mr-1" />
										<span>Launch</span>
									</Button>
								{:else if camp.status === 'active'}
									<Button
										type="button"
										variant="outline"
										size="sm"
										loading={campaignsStore.actionId === camp.id}
										onclick={() => campaignsStore.pause(workspaceId, camp.id)}
									>
										<Pause class="w-3.5 h-3.5 mr-1" />
										<span>Pause</span>
									</Button>
								{:else if camp.status === 'paused'}
									<Button
										type="button"
										variant="outline"
										size="sm"
										loading={campaignsStore.actionId === camp.id}
										onclick={() => campaignsStore.resume(workspaceId, camp.id)}
									>
										<Play class="w-3.5 h-3.5 mr-1" />
										<span>Resume</span>
									</Button>
								{/if}

								<Button
									type="button"
									variant="outline"
									size="sm"
									loading={campaignsStore.actionId === camp.id}
									onclick={() => campaignsStore.deleteCampaign(workspaceId, camp.id)}
								>
									<Trash2 class="w-3.5 h-3.5 mr-1 text-destructive" />
									<span>Delete</span>
								</Button>
							</div>
						{/if}
					</div>
				{/each}
			</div>
		</section>
	{/if}
</div>
