<script lang="ts">
	import type { CreativeDTO } from '$lib/api/client';
	import { Film, ImageIcon, Loader2 } from 'lucide-svelte';

	interface Props {
		creatives: CreativeDTO[];
		selectedId?: string | null;
		onSelect: (id: string) => void;
	}

	let { creatives, selectedId = null, onSelect }: Props = $props();

	function safeThumb(c: CreativeDTO): string {
		const raw = (c.thumbnailUrl || c.imageUrl || '').trim();
		if (!raw) return '';
		if (raw.startsWith('/uploads/') || raw.startsWith('blob:')) return raw;
		try {
			const parsed = new URL(raw);
			return parsed.protocol === 'https:' || parsed.protocol === 'http:' ? raw : '';
		} catch {
			return '';
		}
	}
</script>

<section class="space-y-3" aria-labelledby="creative-library-heading">
	<div class="flex items-center justify-between">
		<h2 id="creative-library-heading" class="text-base font-semibold text-foreground">
			Workspace Creative Library
		</h2>
		<span class="text-xs text-muted-foreground">{creatives.length} assets</span>
	</div>

	<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-4">
		{#each creatives as item (item.id)}
			{@const thumb = safeThumb(item)}
			{@const isSelected = selectedId === item.id}
			<button
				type="button"
				onclick={() => onSelect(item.id)}
				aria-current={isSelected ? 'true' : undefined}
				class="group text-left rounded-xl border bg-card overflow-hidden transition-all cursor-pointer focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring {isSelected
					? 'border-primary ring-2 ring-primary/30'
					: 'border-border hover:border-foreground/30'}"
			>
				<div class="aspect-square bg-muted/50 flex items-center justify-center overflow-hidden relative">
					{#if item.status === 'generating'}
						<div class="flex flex-col items-center gap-1.5 text-muted-foreground text-xs">
							<Loader2 class="w-5 h-5 animate-spin text-primary" />
							<span>Rendering...</span>
						</div>
					{:else if thumb}
						<img src={thumb} alt={item.prompt} class="w-full h-full object-cover" />
					{:else if item.mediaType === 'reel'}
						<Film class="w-6 h-6 text-muted-foreground opacity-60" />
					{:else}
						<ImageIcon class="w-6 h-6 text-muted-foreground opacity-60" />
					{/if}

					<span
						class="absolute top-2 left-2 px-2 py-0.5 rounded-full text-[10px] font-medium bg-background/85 text-foreground border border-border backdrop-blur-xs uppercase"
					>
						{item.mediaType} • {item.aspectRatio}
					</span>
				</div>

				<div class="p-3 space-y-1">
					<p class="text-xs font-medium text-foreground line-clamp-1">{item.prompt}</p>
					<div class="flex items-center justify-between text-[11px] text-muted-foreground">
						<span class="capitalize">{item.preset.replace('_', ' ')}</span>
						<span class="capitalize">{item.status}</span>
					</div>
				</div>
			</button>
		{/each}
	</div>
</section>
