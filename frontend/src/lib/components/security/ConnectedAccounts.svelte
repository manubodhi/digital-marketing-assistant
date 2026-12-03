<script lang="ts">
	import type { OAuthProviderDescriptor, UserIdentitiesData } from '$lib/api/client';
	import Button from '$lib/components/ui/Button.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { Link2, Unlink } from 'lucide-svelte';

	interface Props {
		providers: OAuthProviderDescriptor[];
		identitiesState: UserIdentitiesData | null;
		isLoading?: boolean;
		onConnect: (provider: 'google' | 'facebook') => Promise<void>;
		onUnlink: (provider: 'google' | 'facebook') => Promise<boolean>;
	}

	let { providers, identitiesState, isLoading = false, onConnect, onUnlink }: Props = $props();

	let activeProvider = $state<string | null>(null);

	let canUnlink = $derived(
		Boolean(identitiesState?.hasPassword) || (identitiesState?.identities?.length ?? 0) > 1
	);

	function findLinked(providerName: string) {
		return identitiesState?.identities.find((id) => id.provider === providerName);
	}

	async function handleConnect(provider: 'google' | 'facebook') {
		activeProvider = provider;
		try {
			await onConnect(provider);
		} finally {
			activeProvider = null;
		}
	}

	async function handleUnlink(provider: 'google' | 'facebook') {
		activeProvider = provider;
		try {
			await onUnlink(provider);
		} finally {
			activeProvider = null;
		}
	}
</script>

<section class="p-5 rounded-xl border border-border bg-card shadow-xs space-y-4">
	<div class="space-y-1">
		<h2 class="text-sm font-semibold text-foreground flex items-center gap-2">
			<Link2 class="w-4 h-4 text-primary" />
			<span>Connected Social Sign-In Accounts</span>
		</h2>
		<p class="text-xs text-muted-foreground">
			Link Google or Facebook to sign in quickly. Linking is explicitly verified against your active session.
		</p>
	</div>

	{#if isLoading && identitiesState === null}
		<div class="space-y-3">
			<Skeleton class="h-12 w-full rounded-lg" />
			<Skeleton class="h-12 w-full rounded-lg" />
		</div>
	{:else if providers.length === 0}
		<p class="text-xs text-muted-foreground">
			No social sign-in providers are currently enabled in this environment configuration.
		</p>
	{:else}
		<div class="divide-y divide-border rounded-lg border border-border">
			{#each providers as p (p.provider)}
				{#if p.provider === 'google' || p.provider === 'facebook'}
					{@const linked = findLinked(p.provider)}
					<div class="px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
						<div class="space-y-0.5">
							<div class="flex items-center gap-2">
								<span class="text-sm font-medium text-foreground">{p.displayName}</span>
								{#if linked}
									<span class="px-2 py-0.5 text-[11px] font-medium rounded-full border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400">
										Connected
									</span>
								{:else}
									<span class="px-2 py-0.5 text-[11px] font-medium rounded-full border border-border bg-muted text-muted-foreground">
										Not linked
									</span>
								{/if}
							</div>
							{#if linked}
								<p class="text-xs text-muted-foreground">{linked.providerEmail}</p>
							{:else}
								<p class="text-xs text-muted-foreground">Sign in with your {p.displayName} identity</p>
							{/if}
						</div>

						{#if linked}
							<Button
								variant="outline"
								size="sm"
								loading={activeProvider === p.provider && isLoading}
								disabled={isLoading || !canUnlink}
								onclick={() => handleUnlink(p.provider as 'google' | 'facebook')}
							>
								<Unlink class="w-3.5 h-3.5 mr-1.5 text-destructive" />
								<span>Unlink</span>
							</Button>
						{:else}
							<Button
								variant="outline"
								size="sm"
								loading={activeProvider === p.provider && isLoading}
								disabled={isLoading}
								onclick={() => handleConnect(p.provider as 'google' | 'facebook')}
							>
								<Link2 class="w-3.5 h-3.5 mr-1.5" />
								<span>Connect</span>
							</Button>
						{/if}
					</div>
				{/if}
			{/each}
		</div>

		{#if identitiesState && !canUnlink && identitiesState.identities.length === 1}
			<p class="text-[11px] text-muted-foreground">
				You cannot unlink your sole connected sign-in provider while your account has no password.
			</p>
		{/if}
	{/if}
</section>
