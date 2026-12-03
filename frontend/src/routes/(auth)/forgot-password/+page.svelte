<script lang="ts">
	import { onMount } from 'svelte';
	import ForgotPasswordForm from '$lib/components/auth/ForgotPasswordForm.svelte';
	import { authStore } from '$lib/stores/auth.svelte';
	import { Sparkles } from 'lucide-svelte';

	onMount(() => {
		authStore.clearMessages();
	});
</script>

<div class="min-h-screen flex items-center justify-center p-6 bg-background">
	<div class="w-full max-w-sm space-y-6">
		<div class="text-center space-y-2">
			<div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted border border-border text-muted-foreground">
				<Sparkles class="w-3.5 h-3.5 text-foreground" />
				<span>Account Recovery</span>
			</div>
			<h1 class="text-2xl font-semibold tracking-tight text-foreground">Forgot Password</h1>
			<p class="text-xs text-muted-foreground">
				Enter your email and we will send a single-use reset link
			</p>
		</div>

		<div class="p-6 rounded-2xl border border-border bg-card shadow-xs">
			<ForgotPasswordForm />
		</div>

		<p class="text-center text-xs text-muted-foreground">
			Remembered your password?{' '}
			<a href="/login" class="text-foreground font-medium underline underline-offset-4 hover:text-primary">
				Back to Sign In
			</a>
		</p>
	</div>
</div>
