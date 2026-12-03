<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import { authStore } from '$lib/stores/auth.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import { CheckCircle2, AlertCircle, Loader2, Sparkles } from 'lucide-svelte';

	let token = $derived($page.url.searchParams.get('token') ?? '');

	onMount(async () => {
		authStore.clearMessages();
		if (token) {
			await authStore.verifyEmail(token);
		}
	});
</script>

<div class="min-h-screen flex items-center justify-center p-6 bg-background">
	<div class="w-full max-w-sm space-y-6">
		<div class="text-center space-y-2">
			<div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted border border-border text-muted-foreground">
				<Sparkles class="w-3.5 h-3.5 text-foreground" />
				<span>Email Activation</span>
			</div>
			<h1 class="text-2xl font-semibold tracking-tight text-foreground">Verify Your Email</h1>
		</div>

		<div class="p-6 rounded-2xl border border-border bg-card shadow-xs text-center space-y-4">
			{#if !token}
				<div class="flex flex-col items-center gap-2 text-destructive">
					<AlertCircle class="w-8 h-8" />
					<p class="text-xs">Missing verification token. Please use the link from your email.</p>
				</div>
			{:else if authStore.isLoading}
				<div class="flex flex-col items-center gap-2 text-muted-foreground">
					<Loader2 class="w-8 h-8 animate-spin" />
					<p class="text-xs">Verifying your email address...</p>
				</div>
			{:else if authStore.errorMessage}
				<div role="alert" class="flex flex-col items-center gap-2 text-destructive">
					<AlertCircle class="w-8 h-8" />
					<p class="text-xs">{authStore.errorMessage}</p>
				</div>
			{:else if authStore.successMessage}
				<div role="status" class="flex flex-col items-center gap-2 text-emerald-500">
					<CheckCircle2 class="w-8 h-8" />
					<p class="text-xs font-medium">{authStore.successMessage}</p>
				</div>
			{/if}

			<div class="pt-2">
				<a href="/login">
					<Button variant="primary" size="md">
						<span>Continue to Sign In</span>
					</Button>
				</a>
			</div>
		</div>
	</div>
</div>
