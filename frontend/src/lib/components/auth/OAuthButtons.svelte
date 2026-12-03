<script lang="ts">
	import { onMount } from 'svelte';
	import { authStore } from '$lib/stores/auth.svelte';
	import { isSafeOAuthAuthorizeURL } from '$lib/utils/redirect';
	import Button from '$lib/components/ui/Button.svelte';

	interface Props {
		redirectTo?: string | null;
	}

	let { redirectTo = null }: Props = $props();

	let activeProvider = $state<string | null>(null);

	onMount(async () => {
		if (authStore.oauthProviders.length === 0) {
			await authStore.loadOAuthProviders();
		}
	});

	async function handleOAuth(provider: 'google' | 'facebook') {
		activeProvider = provider;
		try {
			const res = await authStore.startOAuth(provider, 'login', redirectTo ?? undefined);
			if (isSafeOAuthAuthorizeURL(res?.authUrl)) {
				window.location.assign(res!.authUrl);
			}
		} finally {
			activeProvider = null;
		}
	}
</script>

{#if authStore.oauthProviders.length > 0}
	<div class="pt-4 mt-4 border-t border-border space-y-3">
		<div class="relative flex items-center justify-center">
			<span class="px-2 bg-card text-[11px] uppercase tracking-wider text-muted-foreground">
				Or continue with
			</span>
		</div>

		<div class="grid grid-cols-1 gap-2">
			{#each authStore.oauthProviders as p (p.provider)}
				{#if p.provider === 'google' || p.provider === 'facebook'}
					<Button
						type="button"
						variant="outline"
						size="md"
						loading={activeProvider === p.provider && authStore.isOAuthLoading}
						disabled={authStore.isLoading || authStore.isOAuthLoading}
						onclick={() => handleOAuth(p.provider as 'google' | 'facebook')}
					>
						<span class="flex items-center gap-2">
							{#if p.provider === 'google'}
								<svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24" aria-hidden="true">
									<path
										fill="currentColor"
										d="M21.35 11.1h-9.17v2.98h5.27c-.23 1.5-1.74 4.39-5.27 4.39-3.17 0-5.76-2.63-5.76-5.87s2.59-5.87 5.76-5.87c1.81 0 3.02.77 3.71 1.43l2.53-2.44C16.8 4.2 14.7 3.3 12.18 3.3 7.21 3.3 3.2 7.31 3.2 12.28s4.01 8.98 8.98 8.98c5.18 0 8.62-3.64 8.62-8.77 0-.59-.06-1.04-.15-1.39z"
									/>
								</svg>
							{:else}
								<svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24" aria-hidden="true">
									<path
										fill="currentColor"
										d="M13.5 21v-8.2h2.75l.41-3.2H13.5V7.55c0-.93.26-1.56 1.59-1.56h1.7V3.13c-.3-.04-1.31-.13-2.49-.13-2.46 0-4.15 1.5-4.15 4.27v2.33H7.37v3.2h2.78V21h3.35z"
									/>
								</svg>
							{/if}
							<span>Continue with {p.displayName}</span>
						</span>
					</Button>
				{/if}
			{/each}
		</div>
	</div>
{/if}
