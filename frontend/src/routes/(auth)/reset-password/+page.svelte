<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import ResetPasswordForm from '$lib/components/auth/ResetPasswordForm.svelte';
	import { authStore } from '$lib/stores/auth.svelte';
	import { Sparkles } from 'lucide-svelte';

	let token = $derived($page.url.searchParams.get('token') ?? '');

	onMount(() => {
		authStore.clearMessages();
	});

	function handleSuccess() {
		setTimeout(() => {
			goto('/login');
		}, 1200);
	}
</script>

<div class="min-h-screen flex items-center justify-center p-6 bg-background">
	<div class="w-full max-w-sm space-y-6">
		<div class="text-center space-y-2">
			<div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted border border-border text-muted-foreground">
				<Sparkles class="w-3.5 h-3.5 text-foreground" />
				<span>Account Recovery</span>
			</div>
			<h1 class="text-2xl font-semibold tracking-tight text-foreground">Reset Password</h1>
			<p class="text-xs text-muted-foreground">Choose a strong new password for your account</p>
		</div>

		<div class="p-6 rounded-2xl border border-border bg-card shadow-xs">
			{#if !token}
				<div role="alert" class="p-3 text-xs rounded-lg bg-destructive/10 text-destructive border border-destructive/20">
					Missing reset token. Please request a new password reset link.
				</div>
			{:else}
				<ResetPasswordForm {token} onSuccess={handleSuccess} />
			{/if}
		</div>

		<p class="text-center text-xs text-muted-foreground">
			<a href="/login" class="text-foreground font-medium underline underline-offset-4 hover:text-primary">
				Back to Sign In
			</a>
		</p>
	</div>
</div>
