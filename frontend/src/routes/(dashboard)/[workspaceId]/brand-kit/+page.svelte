<script lang="ts">
	import { page } from '$app/stores';
	import { authStore } from '$lib/stores/auth.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import {
		brandKitStore,
		DEFAULT_BRAND_COLORS,
		DEFAULT_BRAND_FONTS
	} from '$lib/stores/brand-kit.svelte';
	import type { BrandKitColors, BrandKitFonts } from '$lib/api/client';
	import Input from '$lib/components/ui/Input.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import LogoUploader from '$lib/components/brand-kit/LogoUploader.svelte';
	import PaletteEditor from '$lib/components/brand-kit/PaletteEditor.svelte';
	import VoiceSelector from '$lib/components/brand-kit/VoiceSelector.svelte';
	import { AlertCircle, CheckCircle2, Lock, Palette, Sparkles } from 'lucide-svelte';

	const HEX_COLOR_RE = /^#[0-9a-fA-F]{6}$/;

	let workspaceId = $derived($page.params.workspaceId ?? '');
	let activeWorkspace = $derived(workspaceStore.workspaces.find((w) => w.id === workspaceId));
	let currentUserRole = $derived<'owner' | 'admin' | 'member'>(activeWorkspace?.role ?? 'member');
	let canEdit = $derived(currentUserRole === 'owner' || currentUserRole === 'admin');

	let brandName = $state('');
	let industry = $state('General');
	let colors = $state<BrandKitColors>({ ...DEFAULT_BRAND_COLORS });
	let logoUrl = $state('');
	let brandVoice = $state('Professional');
	let fonts = $state<BrandKitFonts>({ ...DEFAULT_BRAND_FONTS });
	let validationError = $state<string | null>(null);

	let lastLoadedWorkspaceId = '';

	function safeHex(val: string, fallback: string): string {
		return HEX_COLOR_RE.test(val) ? val : fallback;
	}

	function isSafeLogoSrc(raw: string): boolean {
		const trimmed = raw.trim();
		if (!trimmed) return false;
		if (trimmed.startsWith('/uploads/') || trimmed.startsWith('blob:')) return true;
		try {
			const parsed = new URL(trimmed);
			return parsed.protocol === 'https:' || parsed.protocol === 'http:';
		} catch {
			return false;
		}
	}

	let previewLogoSrc = $derived(isSafeLogoSrc(logoUrl) ? logoUrl.trim() : '');

	$effect(() => {
		const targetWorkspaceId = workspaceId;
		if (!targetWorkspaceId || !authStore.isAuthenticated || targetWorkspaceId === lastLoadedWorkspaceId) {
			return;
		}
		lastLoadedWorkspaceId = targetWorkspaceId;
		validationError = null;
		brandKitStore.clearMessages();
		void brandKitStore.loadBrandKit(targetWorkspaceId).then((loaded) => {
			if (!loaded || loaded.workspaceId !== workspaceId) return;
			brandName = loaded.brandName || (!loaded.isConfigured ? activeWorkspace?.name ?? '' : '');
			industry = loaded.industry || 'General';
			colors = { ...(loaded.colors ?? DEFAULT_BRAND_COLORS) };
			logoUrl = loaded.logoUrl ?? '';
			brandVoice = loaded.brandVoice || 'Professional';
			fonts = { ...(loaded.fonts ?? DEFAULT_BRAND_FONTS) };
		});
	});

	async function handleLogoUpload(file: File): Promise<void> {
		if (!workspaceId || !canEdit) return;
		validationError = null;
		const uploadedUrl = await brandKitStore.uploadLogo(workspaceId, file);
		if (uploadedUrl) {
			logoUrl = uploadedUrl;
		}
	}

	async function handleSave(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!workspaceId || !canEdit) return;

		validationError = null;
		brandKitStore.clearMessages();

		if (!brandName.trim()) {
			validationError = 'Brand name is required.';
			return;
		}

		if (
			!HEX_COLOR_RE.test(colors.primary) ||
			!HEX_COLOR_RE.test(colors.secondary) ||
			!HEX_COLOR_RE.test(colors.accent)
		) {
			validationError = 'All brand colors must be valid 6-digit hex codes (e.g. #6366f1).';
			return;
		}

		const saved = await brandKitStore.saveBrandKit(workspaceId, {
			brandName: brandName.trim(),
			industry: industry.trim() || 'General',
			colors: {
				primary: colors.primary.toLowerCase(),
				secondary: colors.secondary.toLowerCase(),
				accent: colors.accent.toLowerCase()
			},
			logoUrl: logoUrl.trim() || undefined,
			brandVoice,
			fonts
		});

		if (saved) {
			brandName = saved.brandName;
			industry = saved.industry;
			colors = { ...saved.colors };
			logoUrl = saved.logoUrl ?? '';
			brandVoice = saved.brandVoice;
			fonts = { ...saved.fonts };
		}
	}
</script>

<div class="max-w-5xl mx-auto space-y-6">
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
		<div class="space-y-1">
			<h1 class="text-2xl font-semibold tracking-tight text-foreground">Brand Kit Studio</h1>
			<p class="text-sm text-muted-foreground">
				Configure your workspace visual identity, logo assets, typography, and AI copywriting voice.
			</p>
		</div>

		{#if !canEdit}
			<div
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full border border-border bg-muted/50 text-xs text-muted-foreground self-start sm:self-auto"
			>
				<Lock class="w-3.5 h-3.5" />
				<span>Read-only ({currentUserRole})</span>
			</div>
		{/if}
	</div>

	{#if validationError || brandKitStore.errorMessage}
		<div
			role="alert"
			class="px-4 py-3 rounded-xl border border-destructive/30 bg-destructive/10 text-destructive text-xs flex items-center gap-2"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{validationError ?? brandKitStore.errorMessage}</span>
		</div>
	{/if}

	{#if brandKitStore.successMessage}
		<div
			role="status"
			class="px-4 py-3 rounded-xl border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 text-xs flex items-center gap-2"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{brandKitStore.successMessage}</span>
		</div>
	{/if}

	{#if brandKitStore.isLoading}
		<div class="grid grid-cols-1 lg:grid-cols-[1fr_320px] gap-6">
			<div class="space-y-4">
				<Skeleton class="h-44 w-full rounded-2xl" />
				<Skeleton class="h-40 w-full rounded-2xl" />
				<Skeleton class="h-52 w-full rounded-2xl" />
			</div>
			<Skeleton class="h-80 w-full rounded-2xl" />
		</div>
	{:else}
		{#if brandKitStore.brandKit && !brandKitStore.brandKit.isConfigured}
			<div
				class="rounded-2xl border border-primary/25 bg-primary/5 px-5 py-4 flex items-start gap-3"
				role="note"
			>
				<Sparkles class="w-4 h-4 text-primary shrink-0 mt-0.5" />
				<div class="text-xs space-y-0.5">
					<p class="font-medium text-foreground">Set up your workspace Brand Kit</p>
					<p class="text-muted-foreground">
						No saved brand kit was found for this workspace yet. Customize the defaults below and
						click Save Brand Kit so generated creatives automatically match your brand.
					</p>
				</div>
			</div>
		{/if}

		<div class="grid grid-cols-1 lg:grid-cols-[1fr_320px] gap-6 items-start">
			<form onsubmit={handleSave} class="space-y-6">
				<section
					class="rounded-2xl border border-border bg-card p-6 space-y-4"
					aria-labelledby="brand-identity-heading"
				>
					<div>
						<h2 id="brand-identity-heading" class="text-base font-semibold text-foreground">
							Brand Identity
						</h2>
						<p class="text-xs text-muted-foreground mt-0.5">
							Core brand name and industry context used in campaign copy generation.
						</p>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<Input
							id="brand-name-input"
							label="Brand Name"
							placeholder="e.g. Acme Studio"
							bind:value={brandName}
							disabled={!canEdit}
							required
						/>

						<Input
							id="brand-industry-input"
							label="Industry"
							placeholder="e.g. SaaS, Fitness, Skincare"
							bind:value={industry}
							disabled={!canEdit}
						/>
					</div>
				</section>

				<LogoUploader
					{logoUrl}
					{brandName}
					{canEdit}
					isUploading={brandKitStore.isUploadingLogo}
					onUpload={handleLogoUpload}
				/>

				<PaletteEditor bind:colors {canEdit} />

				<VoiceSelector bind:brandVoice bind:fonts {canEdit} />

				{#if canEdit}
					<div class="flex items-center justify-end gap-3 pt-1">
						<Button
							type="submit"
							variant="primary"
							size="md"
							loading={brandKitStore.isSaving}
							disabled={brandKitStore.isSaving || brandKitStore.isUploadingLogo}
						>
							{brandKitStore.isSaving ? 'Saving...' : 'Save Brand Kit'}
						</Button>
					</div>
				{/if}
			</form>

			<aside class="lg:sticky lg:top-6 space-y-4" aria-label="Live Brand Preview">
				<div class="rounded-2xl border border-border bg-card p-5 space-y-4">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2">
							<Palette class="w-4 h-4 text-muted-foreground" />
							<h2 class="text-sm font-semibold text-foreground">Live Ad Preview</h2>
						</div>
						<span class="text-[11px] font-medium px-2 py-0.5 rounded-full bg-muted text-muted-foreground">
							{brandVoice}
						</span>
					</div>

					<div
						class="rounded-xl p-5 space-y-4 border border-border/60 text-white shadow-sm overflow-hidden"
						style="background-color: {safeHex(colors.secondary, '#0f172a')}; font-family: '{fonts.body}', sans-serif;"
					>
						<div class="flex items-center justify-between gap-2">
							<div class="flex items-center gap-2.5 min-w-0">
								{#if previewLogoSrc}
									<img
										src={previewLogoSrc}
										alt=""
										class="w-8 h-8 rounded-lg object-contain bg-white/95 p-0.5 shrink-0"
									/>
								{:else}
									<div
										class="w-8 h-8 rounded-lg flex items-center justify-center text-xs font-bold text-white shrink-0"
										style="background-color: {safeHex(colors.primary, '#6366f1')};"
									>
										{(brandName.trim() || 'B').charAt(0).toUpperCase()}
									</div>
								{/if}
								<span class="text-xs font-medium truncate text-white/90">
									{brandName.trim() || 'Your Brand'}
								</span>
							</div>

							<span
								class="text-[10px] font-semibold uppercase tracking-wider px-2 py-0.5 rounded-full text-slate-950 shrink-0"
								style="background-color: {safeHex(colors.accent, '#f59e0b')};"
							>
								{industry.trim() || 'General'}
							</span>
						</div>

						<div class="space-y-1.5">
							<p
								class="text-lg font-bold leading-snug text-white"
								style="font-family: '{fonts.heading}', sans-serif;"
							>
								Launch campaigns that sound distinctly yours.
							</p>
							<p class="text-xs text-white/75 leading-relaxed">
								Generated in a {brandVoice.toLowerCase()} voice using {fonts.heading} + {fonts.body}.
							</p>
						</div>

						<div class="pt-1">
							<span
								class="inline-flex items-center justify-center px-3.5 py-1.5 rounded-lg text-xs font-semibold text-white"
								style="background-color: {safeHex(colors.primary, '#6366f1')};"
							>
								Explore Offer
							</span>
						</div>
					</div>

					<div class="text-[11px] text-muted-foreground space-y-1 pt-1 border-t border-border">
						<div class="flex items-center justify-between">
							<span>Typography</span>
							<span class="font-medium text-foreground">{fonts.heading} / {fonts.body}</span>
						</div>
						<div class="flex items-center justify-between">
							<span>Palette</span>
							<span class="font-mono text-foreground">
								{colors.primary} · {colors.secondary} · {colors.accent}
							</span>
						</div>
					</div>
				</div>
			</aside>
		</div>
	{/if}
</div>
