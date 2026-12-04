<script lang="ts">
	import type { CreativeDTO, CopyVariantDTO } from '$lib/api/client';
	import Button from '$lib/components/ui/Button.svelte';
	import {
		AlertCircle,
		Check,
		Copy,
		Download,
		Film,
		Loader2,
		Trash2
	} from 'lucide-svelte';

	interface Props {
		creative: CreativeDTO;
		canDelete?: boolean;
		isDeleting?: boolean;
		onDelete?: (creativeId: string) => Promise<void> | void;
	}

	let { creative, canDelete = false, isDeleting = false, onDelete }: Props = $props();

	let copiedIndex = $state<number | null>(null);

	function isSafeAssetURL(raw?: string): string {
		if (!raw) return '';
		const trimmed = raw.trim();
		if (trimmed.startsWith('/uploads/') || trimmed.startsWith('blob:')) return trimmed;
		try {
			const parsed = new URL(trimmed);
			return parsed.protocol === 'https:' || parsed.protocol === 'http:' ? trimmed : '';
		} catch {
			return '';
		}
	}

	let safeImageUrl = $derived(isSafeAssetURL(creative.imageUrl || creative.thumbnailUrl));
	let safeThumbUrl = $derived(isSafeAssetURL(creative.thumbnailUrl || creative.imageUrl));
	let safeVideoUrl = $derived(isSafeAssetURL(creative.videoUrl));

	let aspectClass = $derived.by(() => {
		switch (creative.aspectRatio) {
			case '4:5':
				return 'aspect-[4/5] max-w-sm';
			case '9:16':
				return 'aspect-[9/16] max-w-[300px]';
			case '16:9':
				return 'aspect-video w-full';
			default:
				return 'aspect-square max-w-md';
		}
	});

	async function copyVariantText(variant: CopyVariantDTO, idx: number) {
		const content = `${variant.headline}\n\n${variant.caption}\n\nCTA: ${variant.cta}\n${variant.hashtags.join(' ')}`;
		try {
			await navigator.clipboard.writeText(content);
			copiedIndex = idx;
			setTimeout(() => {
				if (copiedIndex === idx) {
					copiedIndex = null;
				}
			}, 2000);
		} catch {
			// Clipboard API may be unavailable in restricted contexts
		}
	}
</script>

<div class="grid grid-cols-1 lg:grid-cols-[1.1fr_1fr] gap-6 items-start">
	<!-- Visual Canvas / Player Card -->
	<section class="rounded-2xl border border-border bg-card p-5 space-y-4">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<span
					class="px-2.5 py-0.5 rounded-full text-[11px] font-medium border border-border bg-muted text-foreground uppercase"
				>
					{creative.mediaType} • {creative.aspectRatio}
				</span>
				{#if creative.status === 'ready'}
					<span
						class="px-2 py-0.5 rounded-full text-[11px] font-medium border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
					>
						Ready
					</span>
				{:else if creative.status === 'generating'}
					<span
						class="px-2 py-0.5 rounded-full text-[11px] font-medium border border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400 inline-flex items-center gap-1"
					>
						<Loader2 class="w-3 h-3 animate-spin" />
						<span>Generating</span>
					</span>
				{:else}
					<span
						class="px-2 py-0.5 rounded-full text-[11px] font-medium border border-destructive/30 bg-destructive/10 text-destructive"
					>
						Failed
					</span>
				{/if}
			</div>

			<div class="flex items-center gap-2">
				{#if creative.status === 'ready' && (safeVideoUrl || safeImageUrl)}
					<a
						href={creative.mediaType === 'reel' ? safeVideoUrl || safeImageUrl : safeImageUrl}
						download="creative-{creative.id}.{creative.mediaType === 'reel' ? 'mp4' : 'png'}"
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1.5 h-8 px-3 rounded-md border border-border text-xs font-medium text-foreground hover:bg-muted transition-colors"
					>
						<Download class="w-3.5 h-3.5" />
						<span>Download</span>
					</a>
				{/if}

				{#if canDelete && onDelete}
					<Button
						type="button"
						variant="outline"
						size="sm"
						loading={isDeleting}
						onclick={() => onDelete(creative.id)}
					>
						{#if !isDeleting}
							<Trash2 class="w-3.5 h-3.5 mr-1 text-destructive" />
						{/if}
						<span>Delete</span>
					</Button>
				{/if}
			</div>
		</div>

		<div class="flex items-center justify-center rounded-xl bg-muted/40 border border-border/70 p-4">
			{#if creative.status === 'generating'}
				<div
					class="{aspectClass} w-full rounded-xl border border-dashed border-border bg-background/60 flex flex-col items-center justify-center gap-2.5 p-6 text-center"
				>
					<Loader2 class="w-8 h-8 animate-spin text-primary" />
					<p class="text-sm font-medium text-foreground">Rendering Reel & Brand Frame...</p>
					<p class="text-xs text-muted-foreground">
						Compositing typography, palette animations, and video stream.
					</p>
				</div>
			{:else if creative.status === 'failed'}
				<div
					role="alert"
					class="w-full rounded-xl border border-destructive/30 bg-destructive/10 p-6 flex flex-col items-center justify-center gap-2 text-center text-destructive"
				>
					<AlertCircle class="w-6 h-6" />
					<p class="text-sm font-medium">Generation failed</p>
					<p class="text-xs">{creative.errorMessage || 'Unable to produce asset.'}</p>
				</div>
			{:else if creative.mediaType === 'reel' && safeVideoUrl}
				<div class="{aspectClass} w-full rounded-xl overflow-hidden bg-black border border-border">
					<!-- svelte-ignore a11y_media_has_caption -->
					<video
						src={safeVideoUrl}
						poster={safeThumbUrl || undefined}
						controls
						playsinline
						loop
						preload="metadata"
						class="w-full h-full object-contain"
					></video>
				</div>
			{:else if safeImageUrl}
				<div class="{aspectClass} w-full rounded-xl overflow-hidden border border-border bg-background">
					<img
						src={safeImageUrl}
						alt={creative.prompt}
						class="w-full h-full object-contain"
					/>
				</div>
			{:else}
				<div class="py-16 text-xs text-muted-foreground flex flex-col items-center gap-2">
					<Film class="w-6 h-6 opacity-60" />
					<span>Preview asset unavailable</span>
				</div>
			{/if}
		</div>

		<p class="text-xs text-muted-foreground leading-relaxed">
			<span class="font-medium text-foreground">Prompt:</span>
			{creative.prompt}
		</p>
	</section>

	<!-- AI Copy Variants & Hashtags -->
	<section class="rounded-2xl border border-border bg-card p-5 space-y-4">
		<div>
			<h2 class="text-sm font-semibold text-foreground">AI Ad Copy & Hashtag Variants</h2>
			<p class="text-xs text-muted-foreground mt-0.5">
				Ready-to-publish hooks tailored to your Brand Voice. Copy any variant to your clipboard.
			</p>
		</div>

		{#if creative.status === 'generating' && creative.copyVariants.length === 0}
			<div class="py-8 text-center text-xs text-muted-foreground">
				Generating tailored ad copy variants...
			</div>
		{:else if creative.copyVariants.length === 0}
			<div class="py-6 text-xs text-muted-foreground">No copy variants generated yet.</div>
		{:else}
			<div class="space-y-3">
				{#each creative.copyVariants as variant, idx (idx)}
					<div class="rounded-xl border border-border bg-background/60 p-4 space-y-2.5">
						<div class="flex items-center justify-between gap-2">
							<span class="text-[11px] font-medium px-2 py-0.5 rounded-full bg-muted text-muted-foreground">
								{variant.tone}
							</span>

							<Button
								type="button"
								variant="outline"
								size="sm"
								onclick={() => copyVariantText(variant, idx)}
							>
								{#if copiedIndex === idx}
									<Check class="w-3.5 h-3.5 mr-1 text-emerald-500" />
									<span>Copied</span>
								{:else}
									<Copy class="w-3.5 h-3.5 mr-1" />
									<span>Copy Variant</span>
								{/if}
							</Button>
						</div>

						<div class="space-y-1">
							<p class="text-sm font-semibold text-foreground">{variant.headline}</p>
							<p class="text-xs text-muted-foreground leading-relaxed">{variant.caption}</p>
						</div>

						<div class="flex flex-wrap items-center justify-between gap-2 pt-1">
							<div class="flex flex-wrap gap-1.5">
								{#each variant.hashtags as tag (tag)}
									<span class="text-[11px] text-primary font-medium">{tag}</span>
								{/each}
							</div>
							<span class="text-[11px] font-medium text-foreground">CTA: {variant.cta}</span>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</section>
</div>
