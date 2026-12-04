<script lang="ts">
	import { page } from '$app/stores';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import { creativesStore } from '$lib/stores/creatives.svelte';
	import { connectionsStore } from '$lib/stores/connections.svelte';
	import { calendarStore } from '$lib/stores/calendar.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import Select from '$lib/components/ui/Select.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import {
		AlertCircle,
		CalendarDays,
		CheckCircle2,
		Clock,
		Send,
		Trash2
	} from 'lucide-svelte';

	type PublishPlatform = 'meta' | 'instagram' | 'whatsapp';

	let workspaceId = $derived($page.params.workspaceId ?? '');
	let activeWorkspace = $derived(workspaceStore.workspaces.find((w) => w.id === workspaceId));
	let currentUserRole = $derived<'owner' | 'admin' | 'member'>(activeWorkspace?.role ?? 'member');
	let canDelete = $derived(currentUserRole === 'owner' || currentUserRole === 'admin');

	let readyCreatives = $derived(creativesStore.creatives.filter((c) => c.status === 'ready'));
	let creativeOptions = $derived(
		readyCreatives.map((c) => ({
			value: c.id,
			label: `${c.mediaType.toUpperCase()} (${c.aspectRatio}) — ${c.prompt.slice(0, 48)}`
		}))
	);

	let selectedCreativeId = $state('');
	let selectedPlatforms = $state<PublishPlatform[]>(['instagram']);
	let scheduledDateTime = $state(defaultLocalDateTime());
	let captionOverride = $state('');
	let localError = $state<string | null>(null);

	let lastLoadedWorkspaceId = '';

	function defaultLocalDateTime(): string {
		const dt = new Date(Date.now() + 2 * 60 * 60 * 1000);
		dt.setMinutes(0, 0, 0);
		return dt.toISOString().slice(0, 16);
	}

	function togglePlatform(p: PublishPlatform) {
		if (selectedPlatforms.includes(p)) {
			if (selectedPlatforms.length > 1) {
				selectedPlatforms = selectedPlatforms.filter((item) => item !== p);
			}
		} else {
			selectedPlatforms = [...selectedPlatforms, p];
		}
	}

	$effect(() => {
		if (!selectedCreativeId && readyCreatives.length > 0) {
			selectedCreativeId = readyCreatives[0].id;
		}
	});

	$effect(() => {
		const targetWsId = workspaceId;
		if (!targetWsId || !authStore.isAuthenticated || targetWsId === lastLoadedWorkspaceId) {
			return;
		}
		lastLoadedWorkspaceId = targetWsId;
		calendarStore.clearMessages();
		void Promise.all([
			creativesStore.loadCreatives(targetWsId),
			connectionsStore.loadConnections(targetWsId),
			calendarStore.loadPosts(targetWsId)
		]);
	});

	async function handleScheduleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!workspaceId) return;
		localError = null;

		if (!selectedCreativeId) {
			localError = 'Select a ready creative from Creative Studio first.';
			return;
		}
		const dt = new Date(scheduledDateTime);
		if (Number.isNaN(dt.getTime())) {
			localError = 'Choose a valid scheduled date and time.';
			return;
		}

		const matchingConn = connectionsStore.accounts.find((a) =>
			selectedPlatforms.includes(a.platform as PublishPlatform)
		);

		const created = await calendarStore.schedulePost(workspaceId, {
			creativeId: selectedCreativeId,
			socialAccountId: matchingConn?.id,
			platforms: selectedPlatforms,
			scheduledFor: dt.toISOString(),
			captionOverride: captionOverride.trim() || undefined
		});
		if (created) {
			captionOverride = '';
		}
	}

	function findCreative(id: string) {
		return creativesStore.creatives.find((c) => c.id === id);
	}

	function safeThumb(url?: string): string {
		const raw = (url ?? '').trim();
		if (!raw) return '';
		if (raw.startsWith('/uploads/') || raw.startsWith('blob:')) return raw;
		try {
			const parsed = new URL(raw);
			return parsed.protocol === 'https:' || parsed.protocol === 'http:' ? raw : '';
		} catch {
			return '';
		}
	}

	function statusPillClass(status: string): string {
		switch (status) {
			case 'published':
				return 'border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400';
			case 'failed':
				return 'border-destructive/30 bg-destructive/10 text-destructive';
			case 'publishing':
				return 'border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400';
			default:
				return 'border-border bg-muted text-foreground';
		}
	}
</script>

<div class="max-w-5xl mx-auto space-y-6">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div class="space-y-1">
			<h1 class="text-2xl font-semibold tracking-tight text-foreground">Social Content Calendar</h1>
			<p class="text-sm text-muted-foreground">
				Schedule festival posters, daily posts, and Reels across connected accounts with automatic retries if a network is temporarily unavailable.
			</p>
		</div>

		<a
			href="/{workspaceId}/connections"
			class="text-xs font-medium text-primary hover:underline underline-offset-2 self-start sm:self-auto"
		>
			Manage Connected Accounts ({connectionsStore.accounts.length})
		</a>
	</div>

	{#if localError || calendarStore.errorMessage}
		<div
			role="alert"
			class="px-4 py-3 rounded-xl border border-destructive/30 bg-destructive/10 text-destructive text-xs flex items-center gap-2"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{localError ?? calendarStore.errorMessage}</span>
		</div>
	{/if}

	{#if calendarStore.successMessage}
		<div
			role="status"
			class="px-4 py-3 rounded-xl border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 text-xs flex items-center gap-2"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{calendarStore.successMessage}</span>
		</div>
	{/if}

	<!-- Schedule Post Composer -->
	<form
		onsubmit={handleScheduleSubmit}
		class="rounded-2xl border border-border bg-card p-6 space-y-4 shadow-xs"
	>
		<div class="flex items-center justify-between">
			<h2 class="text-base font-semibold text-foreground">Schedule New Post</h2>
			<span class="text-xs text-muted-foreground">
				{calendarStore.scheduledCount} queued • {calendarStore.publishedCount} published
			</span>
		</div>

		{#if creativeOptions.length === 0 && !creativesStore.isLoading}
			<p class="text-xs text-muted-foreground">
				No ready creatives found.
				<a href="/{workspaceId}/creatives" class="text-primary underline underline-offset-2">
					Generate a poster or Reel in Creative Studio
				</a>
				first.
			</p>
		{:else}
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<Select
					id="schedule-creative-select"
					label="Creative Asset"
					helpText="Pick a finished poster or Reel from Creative Studio to publish."
					bind:value={selectedCreativeId}
					options={creativeOptions}
					disabled={calendarStore.isMutating}
				/>

				<Input
					id="schedule-datetime-input"
					type="datetime-local"
					label="Publish Date & Time"
					helpText="Date and local time when the post should automatically publish."
					bind:value={scheduledDateTime}
					required
					disabled={calendarStore.isMutating}
				/>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-[1fr_auto] gap-4 items-end">
				<Input
					id="schedule-caption-input"
					label="Caption Override (optional)"
					helpText="Customize the post caption for this schedule without changing the original creative."
					placeholder="Leave blank to use generated Creative Studio caption"
					bind:value={captionOverride}
					disabled={calendarStore.isMutating}
				/>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-foreground block">Target Channels</span>
					<div class="flex items-center gap-1.5">
						{#each ['instagram', 'meta', 'whatsapp'] as const as ch (ch)}
							<button
								type="button"
								onclick={() => togglePlatform(ch)}
								aria-pressed={selectedPlatforms.includes(ch)}
								class="px-3 h-[38px] rounded-lg text-xs font-medium border capitalize transition-colors cursor-pointer {selectedPlatforms.includes(
									ch
								)
									? 'bg-primary text-primary-foreground border-primary'
									: 'bg-background text-foreground border-input hover:bg-muted/50'}"
							>
								{ch}
							</button>
						{/each}
					</div>
				</div>
			</div>

			<div class="flex justify-end pt-1">
				<Button type="submit" variant="primary" size="md" loading={calendarStore.isMutating}>
					<CalendarDays class="w-3.5 h-3.5 mr-1.5" />
					<span>Schedule Post</span>
				</Button>
			</div>
		{/if}
	</form>

	<!-- Scheduled Posts Timeline -->
	{#if calendarStore.isLoading}
		<div class="space-y-3">
			<Skeleton class="h-24 w-full rounded-2xl" />
			<Skeleton class="h-24 w-full rounded-2xl" />
		</div>
	{:else if calendarStore.posts.length === 0}
		<EmptyState
			title="Your content calendar is empty"
			description="Schedule your generated Creative Studio posters or Reels above to automate publishing to Meta, Instagram, and WhatsApp."
		>
			{#snippet icon()}
				<CalendarDays class="w-5 h-5 text-primary" />
			{/snippet}
		</EmptyState>
	{:else}
		<section class="space-y-3" aria-labelledby="scheduled-posts-heading">
			<h2 id="scheduled-posts-heading" class="text-base font-semibold text-foreground">
				Publishing Queue & History
			</h2>

			<div class="space-y-3">
				{#each calendarStore.posts as post (post.id)}
					{@const asset = findCreative(post.creativeId)}
					{@const thumb = safeThumb(asset?.thumbnailUrl || asset?.imageUrl)}
					<div
						class="rounded-2xl border border-border bg-card p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
					>
						<div class="flex items-center gap-4 min-w-0">
							<div
								class="w-16 h-16 rounded-xl border border-border bg-muted/50 overflow-hidden shrink-0 flex items-center justify-center"
							>
								{#if thumb}
									<img src={thumb} alt="" class="w-full h-full object-cover" />
								{:else}
									<CalendarDays class="w-5 h-5 text-muted-foreground" />
								{/if}
							</div>

							<div class="space-y-1 min-w-0">
								<div class="flex flex-wrap items-center gap-2">
									<span
										class="px-2 py-0.5 rounded-full text-[11px] font-medium border capitalize {statusPillClass(
											post.status
										)}"
									>
										{post.status}
									</span>
									{#each post.platforms as ch (ch)}
										<span
											class="px-2 py-0.5 rounded-full text-[11px] font-medium bg-muted text-muted-foreground capitalize"
										>
											{ch}
										</span>
									{/each}
								</div>

								<p class="text-xs font-medium text-foreground truncate">
									{post.captionOverride || asset?.copyCaption || asset?.prompt || 'Scheduled creative'}
								</p>

								<p class="text-[11px] text-muted-foreground flex items-center gap-1.5">
									<Clock class="w-3 h-3" />
									<span>{new Date(post.scheduledFor).toLocaleString()}</span>
									{#if post.externalPostId}
										<span class="font-mono">• ID: {post.externalPostId}</span>
									{/if}
								</p>
							</div>
						</div>

						<div class="flex items-center gap-2 shrink-0">
							{#if post.status === 'scheduled'}
								<Button
									type="button"
									variant="outline"
									size="sm"
									loading={calendarStore.publishingId === post.id}
									onclick={() => calendarStore.publishNow(workspaceId, post.id)}
								>
									<Send class="w-3.5 h-3.5 mr-1" />
									<span>Publish Now</span>
								</Button>
							{/if}

							{#if canDelete}
								<Button
									type="button"
									variant="outline"
									size="sm"
									loading={calendarStore.isMutating}
									onclick={() => calendarStore.deletePost(workspaceId, post.id)}
								>
									<Trash2 class="w-3.5 h-3.5 mr-1 text-destructive" />
									<span>Delete</span>
								</Button>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		</section>
	{/if}
</div>
