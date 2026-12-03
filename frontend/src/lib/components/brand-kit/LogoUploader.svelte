<script lang="ts">
	import Button from '$lib/components/ui/Button.svelte';
	import { AlertCircle, ImagePlus, Upload } from 'lucide-svelte';

	const MAX_LOGO_BYTES = 5 * 1024 * 1024;
	const ALLOWED_MIME_TYPES = new Set(['image/png', 'image/jpeg', 'image/webp']);

	interface Props {
		logoUrl?: string;
		brandName?: string;
		canEdit?: boolean;
		isUploading?: boolean;
		onUpload: (file: File) => Promise<void> | void;
	}

	let {
		logoUrl = '',
		brandName = '',
		canEdit = true,
		isUploading = false,
		onUpload
	}: Props = $props();

	let fileInputEl: HTMLInputElement | undefined = $state();
	let localError = $state<string | null>(null);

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

	let displayLogoUrl = $derived(isSafeLogoSrc(logoUrl) ? logoUrl.trim() : '');

	function triggerFilePicker() {
		if (!canEdit || isUploading) return;
		localError = null;
		fileInputEl?.click();
	}

	async function handleFileChange(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		localError = null;

		if (!ALLOWED_MIME_TYPES.has(file.type)) {
			localError = 'Please select a PNG, JPEG, or WebP image (SVG is disabled for security).';
			input.value = '';
			return;
		}

		if (file.size === 0 || file.size > MAX_LOGO_BYTES) {
			localError = 'Logo file size must be between 1 byte and 5 MB.';
			input.value = '';
			return;
		}

		try {
			await onUpload(file);
		} finally {
			input.value = '';
		}
	}
</script>

<section
	class="rounded-2xl border border-border bg-card p-6 space-y-4"
	aria-labelledby="logo-uploader-heading"
>
	<div class="flex items-start justify-between gap-4">
		<div>
			<h2 id="logo-uploader-heading" class="text-base font-semibold text-foreground">
				Brand Logo
			</h2>
			<p class="text-xs text-muted-foreground mt-0.5">
				Used across generated social posters, reel watermarks, and campaign previews.
			</p>
		</div>
	</div>

	<div class="flex flex-col sm:flex-row sm:items-center gap-5">
		<div
			class="w-24 h-24 rounded-xl border border-dashed border-border bg-muted/40 flex items-center justify-center overflow-hidden shrink-0"
		>
			{#if displayLogoUrl}
				<img
					src={displayLogoUrl}
					alt={brandName ? `${brandName} brand logo` : 'Workspace brand logo'}
					class="w-full h-full object-contain p-1.5"
				/>
			{:else}
				<div class="flex flex-col items-center gap-1 text-muted-foreground text-[11px]">
					<ImagePlus class="w-6 h-6 opacity-60" />
					<span>No logo</span>
				</div>
			{/if}
		</div>

		<div class="space-y-2.5 flex-1">
			<input
				bind:this={fileInputEl}
				id="brand-logo-input"
				data-testid="brand-logo-input"
				type="file"
				accept="image/png,image/jpeg,image/webp"
				disabled={!canEdit || isUploading}
				onchange={handleFileChange}
				class="sr-only"
			/>

			<div class="flex flex-wrap items-center gap-2.5">
				<Button
					type="button"
					variant="outline"
					size="sm"
					disabled={!canEdit || isUploading}
					loading={isUploading}
					onclick={triggerFilePicker}
				>
					{#if !isUploading}
						<Upload class="w-3.5 h-3.5" />
					{/if}
					<span>{displayLogoUrl ? 'Replace Logo' : 'Upload Logo'}</span>
				</Button>

				{#if !canEdit}
					<span class="text-xs text-muted-foreground">
						Only workspace owners and admins can upload a logo.
					</span>
				{/if}
			</div>

			<p class="text-xs text-muted-foreground">
				Accepted formats: PNG, JPEG, or WebP up to 5 MB.
			</p>

			{#if localError}
				<div
					role="alert"
					class="px-3 py-2 rounded-lg border border-destructive/30 bg-destructive/10 text-destructive text-xs flex items-center gap-1.5"
				>
					<AlertCircle class="w-3.5 h-3.5 shrink-0" />
					<span>{localError}</span>
				</div>
			{/if}
		</div>
	</div>
</section>
