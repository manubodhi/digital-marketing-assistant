<script lang="ts">
	import { onMount } from 'svelte';
	import WorkspaceSwitcher from '$lib/components/workspace/WorkspaceSwitcher.svelte';
	import ThemeToggle from '$lib/components/ui/ThemeToggle.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import {
		LayoutDashboard,
		Palette,
		Wand2,
		Megaphone,
		CalendarDays,
		Link2,
		MessageSquare,
		SearchCheck,
		Users,
		ShieldCheck,
		LogOut,
		Sparkles,
		MailWarning
	} from 'lucide-svelte';

	let { children } = $props();

	let isReady = $state(false);
	let currentPath = $derived($page.url.pathname);
	let wsId = $derived(workspaceStore.currentWorkspace?.id || $page.params.workspaceId);

	onMount(async () => {
		const authenticated = await authStore.initializeSession();
		if (!authenticated) {
			workspaceStore.clear();
			goto('/login');
			return;
		}

		if (workspaceStore.workspaces.length === 0) {
			await workspaceStore.loadWorkspaces();
		}

		const paramId = $page.params.workspaceId;
		if (paramId && !workspaceStore.selectWorkspace(paramId)) {
			if (workspaceStore.currentWorkspace) {
				goto(`/${workspaceStore.currentWorkspace.id}/overview`);
				return;
			}
			goto('/');
			return;
		}

		isReady = true;
	});

	$effect(() => {
		if (!isReady) return;
		if (!authStore.isAuthenticated) {
			workspaceStore.clear();
			goto('/login');
			return;
		}
		const paramId = $page.params.workspaceId;
		if (paramId && workspaceStore.currentWorkspace?.id !== paramId) {
			if (!workspaceStore.selectWorkspace(paramId) && workspaceStore.currentWorkspace) {
				goto(`/${workspaceStore.currentWorkspace.id}/overview`);
			}
		}
	});

	function handleWorkspaceSwitch(workspaceId: string) {
		goto(`/${workspaceId}/overview`);
	}

	async function handleLogout() {
		await authStore.logout();
		workspaceStore.clear();
		goto('/login');
	}
</script>

<div class="min-h-screen flex bg-background text-foreground">
	<!-- Left Sidebar -->
	<aside class="w-60 border-r border-border bg-card flex flex-col shrink-0">
		<div class="h-14 px-4 flex items-center gap-2 border-b border-border">
			<div class="w-7 h-7 rounded-lg bg-primary text-primary-foreground flex items-center justify-center font-bold text-xs">
				<Sparkles class="w-4 h-4" />
			</div>
			<span class="font-semibold text-sm tracking-tight">MarketingAI</span>
		</div>

		<!-- Nav Links -->
		<nav class="flex-1 p-3 space-y-1">
			<a
				href="/{wsId}/overview"
				aria-current={currentPath.includes('/overview') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/overview')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<LayoutDashboard class="w-4 h-4" />
				<span>Overview</span>
			</a>

			<a
				href="/{wsId}/brand-kit"
				aria-current={currentPath.includes('/brand-kit') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/brand-kit')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<Palette class="w-4 h-4" />
				<span>Brand Kit</span>
			</a>

			<a
				href="/{wsId}/creatives"
				aria-current={currentPath.includes('/creatives') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/creatives')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<Wand2 class="w-4 h-4" />
				<span>Creative Studio</span>
			</a>

			<a
				href="/{wsId}/campaigns"
				aria-current={currentPath.includes('/campaigns') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/campaigns')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<Megaphone class="w-4 h-4" />
				<span>Paid Ads</span>
			</a>

			<a
				href="/{wsId}/leads"
				aria-current={currentPath.includes('/leads') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/leads')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<MessageSquare class="w-4 h-4" />
				<span>Leads CRM</span>
			</a>

			<a
				href="/{wsId}/seo"
				aria-current={currentPath.includes('/seo') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/seo')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<SearchCheck class="w-4 h-4" />
				<span>SEO Studio</span>
			</a>

			<a
				href="/{wsId}/calendar"
				aria-current={currentPath.includes('/calendar') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/calendar')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<CalendarDays class="w-4 h-4" />
				<span>Social Calendar</span>
			</a>

			<a
				href="/{wsId}/connections"
				aria-current={currentPath.includes('/connections') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/connections')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<Link2 class="w-4 h-4" />
				<span>Connections</span>
			</a>

			<a
				href="/{wsId}/team"
				aria-current={currentPath.includes('/team') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/team')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<Users class="w-4 h-4" />
				<span>Team</span>
			</a>

			<a
				href="/{wsId}/security"
				aria-current={currentPath.includes('/security') ? 'page' : undefined}
				class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition-colors {currentPath.includes('/security')
					? 'bg-muted text-foreground'
					: 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'}"
			>
				<ShieldCheck class="w-4 h-4" />
				<span>Security</span>
			</a>
		</nav>

		<!-- User Footer -->
		<div class="p-3 border-t border-border flex items-center justify-between">
			<div class="flex flex-col truncate">
				<span class="text-xs font-medium truncate">{authStore.user?.fullName ?? 'Marketer'}</span>
				<span class="text-[10px] text-muted-foreground truncate">{authStore.user?.email ?? ''}</span>
			</div>
			<button
				type="button"
				onclick={handleLogout}
				title="Sign Out"
				aria-label="Sign Out"
				class="p-1.5 rounded-md hover:bg-muted text-muted-foreground hover:text-destructive cursor-pointer transition-colors"
			>
				<LogOut class="w-4 h-4" />
			</button>
		</div>
	</aside>

	<!-- Main Stage -->
	<div class="flex-1 flex flex-col min-w-0">
		<!-- Top Bar -->
		<header class="h-14 px-6 border-b border-border bg-card flex items-center justify-between shrink-0">
			<div class="flex items-center gap-4">
				<WorkspaceSwitcher onSwitch={handleWorkspaceSwitch} />
			</div>

			<div class="flex items-center gap-3 text-xs text-muted-foreground">
				<div class="flex items-center gap-2">
					<span class="inline-block w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
					<span>Connected</span>
				</div>
				<ThemeToggle />
			</div>
		</header>

		<!-- Content View -->
		<main class="flex-1 p-8 overflow-y-auto max-w-7xl w-full mx-auto space-y-6">
			{#if isReady && authStore.user && !authStore.user.isEmailVerified}
				<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 px-4 py-3 rounded-xl border border-border bg-card text-xs">
					<div class="flex items-center gap-2.5 text-muted-foreground">
						<MailWarning class="w-4 h-4 text-primary shrink-0" />
						<span>
							Please verify <span class="font-medium text-foreground">{authStore.user.email}</span> to enable team invites and ad account connections.
						</span>
					</div>
					<div class="flex items-center gap-3 shrink-0">
						{#if authStore.errorMessage}
							<span role="alert" class="text-destructive font-medium">{authStore.errorMessage}</span>
						{:else if authStore.successMessage}
							<span role="status" class="text-emerald-500 font-medium">{authStore.successMessage}</span>
						{/if}
						<button
							type="button"
							onclick={() => authStore.resendVerification()}
							disabled={authStore.isLoading}
							class="px-3 py-1 rounded-md bg-secondary text-secondary-foreground hover:bg-secondary/80 border border-border font-medium cursor-pointer disabled:opacity-50"
						>
							{authStore.isLoading ? 'Sending...' : 'Resend Verification'}
						</button>
					</div>
				</div>
			{/if}

			{#if !isReady}
				<div class="space-y-6">
					<Skeleton class="h-8 w-56" />
					<div class="grid grid-cols-1 md:grid-cols-4 gap-4">
						<Skeleton class="h-24 w-full" />
						<Skeleton class="h-24 w-full" />
						<Skeleton class="h-24 w-full" />
						<Skeleton class="h-24 w-full" />
					</div>
				</div>
			{:else}
				{@render children()}
			{/if}
		</main>
	</div>
</div>
