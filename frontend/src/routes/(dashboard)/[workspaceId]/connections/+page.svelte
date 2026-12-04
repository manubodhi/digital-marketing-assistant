<script lang="ts">
	import { page } from '$app/stores';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import {
		connectionsStore,
		SOCIAL_PLATFORMS,
		type SocialPlatform
	} from '$lib/stores/connections.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import {
		AlertCircle,
		AlertTriangle,
		CheckCircle2,
		Link2,
		RefreshCw,
		Trash2
	} from 'lucide-svelte';

	let workspaceId = $derived($page.params.workspaceId ?? '');
	let activeWorkspace = $derived(workspaceStore.workspaces.find((w) => w.id === workspaceId));
	let currentUserRole = $derived<'owner' | 'admin' | 'member'>(activeWorkspace?.role ?? 'member');
	let canManage = $derived(currentUserRole === 'owner' || currentUserRole === 'admin');

	let activeFormPlatform = $state<SocialPlatform | null>(null);
	let refreshingConnectionId = $state<string | null>(null);
	let accountId = $state('');
	let accountName = $state('');
	let accessToken = $state('');
	let expiresInDays = $state('60');
	let refreshTokenInput = $state('');
	let refreshDaysInput = $state('60');
	let localError = $state<string | null>(null);

	let lastLoadedWorkspaceId = '';

	$effect(() => {
		const targetWsId = workspaceId;
		if (!targetWsId || !authStore.isAuthenticated || targetWsId === lastLoadedWorkspaceId) {
			return;
		}
		lastLoadedWorkspaceId = targetWsId;
		connectionsStore.clearMessages();
		void connectionsStore.loadConnections(targetWsId);
	});

	function openConnectForm(platform: SocialPlatform) {
		if (!canManage) return;
		activeFormPlatform = activeFormPlatform === platform ? null : platform;
		refreshingConnectionId = null;
		accountId = '';
		accountName = '';
		accessToken = '';
		expiresInDays = '60';
		localError = null;
	}

	function openRefreshForm(connectionId: string) {
		if (!canManage) return;
		refreshingConnectionId = refreshingConnectionId === connectionId ? null : connectionId;
		activeFormPlatform = null;
		refreshTokenInput = '';
		refreshDaysInput = '60';
		localError = null;
	}

	async function handleConnectSubmit(e: SubmitEvent, platform: SocialPlatform) {
		e.preventDefault();
		if (!workspaceId || !canManage) return;
		localError = null;

		if (!accountId.trim() || !accountName.trim()) {
			localError = 'Account ID and display name are required.';
			return;
		}
		if (accessToken.trim().length < 8) {
			localError = 'Access token must be at least 8 characters.';
			return;
		}

		const parsedDays = Number.parseInt(expiresInDays, 10);
		const created = await connectionsStore.connect(workspaceId, {
			platform,
			accountId: accountId.trim(),
			accountName: accountName.trim(),
			accessToken: accessToken.trim(),
			expiresInDays: Number.isFinite(parsedDays) ? parsedDays : 60
		});
		if (created) {
			activeFormPlatform = null;
			accessToken = '';
		}
	}

	async function handleRefreshSubmit(e: SubmitEvent, connectionId: string) {
		e.preventDefault();
		if (!workspaceId || !canManage) return;
		localError = null;

		if (refreshTokenInput.trim().length < 8) {
			localError = 'New access token must be at least 8 characters.';
			return;
		}

		const parsedDays = Number.parseInt(refreshDaysInput, 10);
		const updated = await connectionsStore.refresh(workspaceId, connectionId, {
			accessToken: refreshTokenInput.trim(),
			expiresInDays: Number.isFinite(parsedDays) ? parsedDays : 60
		});
		if (updated) {
			refreshingConnectionId = null;
			refreshTokenInput = '';
		}
	}

	async function handleDisconnect(connectionId: string) {
		if (!workspaceId || !canManage) return;
		await connectionsStore.disconnect(workspaceId, connectionId);
	}

	function healthBadgeClass(status: string): string {
		switch (status) {
			case 'healthy':
				return 'border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400';
			case 'expiring_soon':
				return 'border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400';
			default:
				return 'border-destructive/30 bg-destructive/10 text-destructive';
		}
	}

	function healthLabel(status: string): string {
		switch (status) {
			case 'healthy':
				return 'Healthy';
			case 'expiring_soon':
				return 'Expiring Soon';
			default:
				return 'Expired';
		}
	}
</script>

<div class="max-w-5xl mx-auto space-y-6">
	<div class="space-y-1">
		<h1 class="text-2xl font-semibold tracking-tight text-foreground">Account Connection Hub</h1>
		<p class="text-sm text-muted-foreground">
			Connect Meta Pages, Instagram Business, Google Ads, and WhatsApp Cloud API accounts with encrypted token monitoring.
		</p>
	</div>

	{#if connectionsStore.expiringAlertCount > 0}
		<div
			role="alert"
			class="px-4 py-3 rounded-xl border border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300 text-xs flex items-center gap-2"
		>
			<AlertTriangle class="w-4 h-4 shrink-0" />
			<span>
				{connectionsStore.expiringAlertCount} connected account token(s) are expiring soon or expired. Refresh them to avoid scheduled post failures.
			</span>
		</div>
	{/if}

	{#if localError || connectionsStore.errorMessage}
		<div
			role="alert"
			class="px-4 py-3 rounded-xl border border-destructive/30 bg-destructive/10 text-destructive text-xs flex items-center gap-2"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{localError ?? connectionsStore.errorMessage}</span>
		</div>
	{/if}

	{#if connectionsStore.successMessage}
		<div
			role="status"
			class="px-4 py-3 rounded-xl border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 text-xs flex items-center gap-2"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{connectionsStore.successMessage}</span>
		</div>
	{/if}

	{#if connectionsStore.isLoading}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			<Skeleton class="h-44 w-full rounded-2xl" />
			<Skeleton class="h-44 w-full rounded-2xl" />
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-5">
			{#each SOCIAL_PLATFORMS as platform (platform.id)}
				{@const linked = connectionsStore.accounts.filter((a) => a.platform === platform.id)}
				<section class="rounded-2xl border border-border bg-card p-5 space-y-4 shadow-xs">
					<div class="flex items-start justify-between gap-3">
						<div class="space-y-1">
							<h2 class="text-sm font-semibold text-foreground flex items-center gap-2">
								<Link2 class="w-4 h-4 text-primary" />
								<span>{platform.name}</span>
							</h2>
							<p class="text-xs text-muted-foreground">{platform.description}</p>
						</div>

						{#if canManage}
							<Button
								type="button"
								variant="outline"
								size="sm"
								onclick={() => openConnectForm(platform.id)}
							>
								<span>{linked.length > 0 ? 'Add / Update' : 'Connect'}</span>
							</Button>
						{/if}
					</div>

					{#if linked.length > 0}
						<div class="space-y-2.5">
							{#each linked as acc (acc.id)}
								<div class="rounded-xl border border-border bg-background/60 p-3.5 space-y-2.5">
									<div class="flex items-start justify-between gap-2">
										<div class="min-w-0">
											<p class="text-xs font-semibold text-foreground truncate">{acc.accountName}</p>
											<p class="text-[11px] font-mono text-muted-foreground truncate">
												ID: {acc.accountId}
											</p>
										</div>

										<span
											class="px-2 py-0.5 rounded-full text-[11px] font-medium border shrink-0 {healthBadgeClass(acc.healthStatus)}"
										>
											{healthLabel(acc.healthStatus)}
											{#if acc.daysUntilExpiry !== undefined}
												({acc.daysUntilExpiry}d)
											{/if}
										</span>
									</div>

									{#if canManage}
										<div class="flex items-center justify-end gap-2">
											<Button
												type="button"
												variant="outline"
												size="sm"
												onclick={() => openRefreshForm(acc.id)}
											>
												<RefreshCw class="w-3 h-3 mr-1" />
												<span>Refresh Token</span>
											</Button>
											<Button
												type="button"
												variant="outline"
												size="sm"
												loading={connectionsStore.isMutating}
												onclick={() => handleDisconnect(acc.id)}
											>
												<Trash2 class="w-3 h-3 mr-1 text-destructive" />
												<span>Disconnect</span>
											</Button>
										</div>
									{/if}

									{#if refreshingConnectionId === acc.id && canManage}
										<form
											onsubmit={(e) => handleRefreshSubmit(e, acc.id)}
											class="pt-3 border-t border-border space-y-3"
										>
											<Input
												id={`refresh-token-${acc.id}`}
												type="password"
												label="New Access Token"
												placeholder="Paste refreshed OAuth token"
												bind:value={refreshTokenInput}
												required
											/>
											<div class="grid grid-cols-[1fr_auto] gap-3 items-end">
												<Input
													id={`refresh-days-${acc.id}`}
													type="number"
													label="Expires In (days)"
													bind:value={refreshDaysInput}
												/>
												<Button type="submit" variant="primary" size="md" loading={connectionsStore.isMutating}>
													<span>Save Token</span>
												</Button>
											</div>
										</form>
									{/if}
								</div>
							{/each}
						</div>
					{:else}
						<p class="text-xs text-muted-foreground italic">No account connected yet.</p>
					{/if}

					{#if activeFormPlatform === platform.id && canManage}
						<form
							onsubmit={(e) => handleConnectSubmit(e, platform.id)}
							class="pt-4 border-t border-border space-y-3"
						>
							<Input
								id={`connect-id-${platform.id}`}
								label={platform.accountIdLabel}
								helpText="Find this in your platform's Business Settings (e.g., Meta Page ID, IG Business ID, Google Ads 10-digit Customer ID, or WhatsApp Phone Number ID)."
								placeholder={platform.placeholderId}
								bind:value={accountId}
								required
							/>
							<Input
								id={`connect-name-${platform.id}`}
								label="Account / Page Display Name"
								helpText="A friendly label to identify this account in Campaigns and Calendar."
								placeholder="e.g. Acme Studio Official"
								bind:value={accountName}
								required
							/>
							<Input
								id={`connect-token-${platform.id}`}
								type="password"
								label="Access Token (encrypted at rest)"
								helpText="Your API access token from Meta/Google Developer Portal. Encrypted with AES-256-GCM before saving."
								placeholder="Paste long-lived platform token"
								bind:value={accessToken}
								required
							/>
							<div class="grid grid-cols-[1fr_auto] gap-3 items-end">
								<Input
									id={`connect-expiry-${platform.id}`}
									type="number"
									label="Token Validity (days)"
									helpText="How many days until this token expires (Meta user tokens typically last 60 days; system user tokens last longer)."
									bind:value={expiresInDays}
								/>
								<Button type="submit" variant="primary" size="md" loading={connectionsStore.isMutating}>
									<span>Save Connection</span>
								</Button>
							</div>
						</form>
					{/if}
				</section>
			{/each}
		</div>
	{/if}
</div>
