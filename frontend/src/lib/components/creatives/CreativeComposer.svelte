<script lang="ts">
	import type { BrandKitDTO, GenerateCreativeRequest } from '$lib/api/client';
	import {
		CREATIVE_ASPECT_RATIOS,
		CREATIVE_PRESETS,
		type CreativeAspectRatio,
		type CreativeMediaType,
		type CreativePresetId
	} from '$lib/stores/creatives.svelte';
	import Button from '$lib/components/ui/Button.svelte';
	import HelpTip from '$lib/components/ui/HelpTip.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import { Film, ImageIcon, Palette, Sparkles } from 'lucide-svelte';

	interface Props {
		workspaceId: string;
		brandKit?: BrandKitDTO | null;
		isGenerating?: boolean;
		onGenerate: (payload: GenerateCreativeRequest) => Promise<void> | void;
	}

	let { workspaceId, brandKit = null, isGenerating = false, onGenerate }: Props = $props();

	let mediaType = $state<CreativeMediaType>('poster');
	let preset = $state<CreativePresetId>('diwali');
	let aspectRatio = $state<CreativeAspectRatio>('1:1');
	let prompt = $state(CREATIVE_PRESETS[0].defaultPrompt);
	let offerBadge = $state('');
	let hasCustomPrompt = $state(false);
	let localError = $state<string | null>(null);

	function selectMediaType(next: CreativeMediaType) {
		mediaType = next;
		if (next === 'reel') {
			aspectRatio = '9:16';
		} else if (aspectRatio === '9:16') {
			aspectRatio = '1:1';
		}
	}

	function selectPreset(id: CreativePresetId) {
		preset = id;
		const opt = CREATIVE_PRESETS.find((p) => p.id === id);
		if (opt && !hasCustomPrompt) {
			prompt = opt.defaultPrompt;
		}
	}

	function handlePromptInput() {
		hasCustomPrompt = true;
		localError = null;
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		localError = null;
		const trimmed = prompt.trim();
		if (!trimmed) {
			localError = 'Describe what campaign creative or offer you want to generate.';
			return;
		}
		await onGenerate({
			prompt: trimmed,
			aspectRatio,
			mediaType,
			preset,
			offerBadge: offerBadge.trim() || undefined
		});
	}
</script>

<form
	onsubmit={handleSubmit}
	class="rounded-2xl border border-border bg-card p-6 space-y-5 shadow-xs"
>
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h2 class="text-base font-semibold text-foreground">Generate Campaign Asset</h2>
			<p class="text-xs text-muted-foreground mt-0.5">
				Pick a format and campaign preset — your workspace Brand Kit is automatically applied.
			</p>
		</div>

		<div
			class="inline-flex rounded-lg border border-border bg-muted/40 p-1 self-start sm:self-auto"
			role="group"
			aria-label="Creative output media type"
		>
			<button
				type="button"
				onclick={() => selectMediaType('poster')}
				aria-pressed={mediaType === 'poster'}
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-medium transition-colors whitespace-nowrap cursor-pointer {mediaType ===
				'poster'
					? 'bg-card text-foreground shadow-xs border border-border'
					: 'text-muted-foreground hover:text-foreground border border-transparent'}"
			>
				<ImageIcon class="w-3.5 h-3.5" />
				<span>Poster Image</span>
			</button>
			<button
				type="button"
				onclick={() => selectMediaType('reel')}
				aria-pressed={mediaType === 'reel'}
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-medium transition-colors whitespace-nowrap cursor-pointer {mediaType ===
				'reel'
					? 'bg-card text-foreground shadow-xs border border-border'
					: 'text-muted-foreground hover:text-foreground border border-transparent'}"
			>
				<Film class="w-3.5 h-3.5" />
				<span>Instagram Reel</span>
			</button>
		</div>
	</div>

	<!-- Festival & Campaign Presets -->
	<div class="space-y-2">
		<span class="text-xs font-medium text-foreground block">Festival & Daily Presets</span>
		<div class="flex flex-wrap gap-2">
			{#each CREATIVE_PRESETS as item (item.id)}
				<button
					type="button"
					onclick={() => selectPreset(item.id)}
					aria-pressed={preset === item.id}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-medium border transition-colors cursor-pointer {preset ===
					item.id
						? 'bg-primary text-primary-foreground border-primary'
						: 'bg-background text-foreground border-border hover:bg-muted/60'}"
				>
					<span>{item.label}</span>
					<span
						class="text-[10px] px-1.5 py-0.5 rounded-full {preset === item.id
							? 'bg-primary-foreground/20 text-primary-foreground'
							: 'bg-muted text-muted-foreground'}"
					>
						{item.badge}
					</span>
				</button>
			{/each}
		</div>
	</div>

	<!-- Prompt & Optional Badge -->
	<div class="space-y-4">
		<div class="space-y-1.5">
			<div class="flex items-center justify-between">
				<label for="creative-prompt-input" class="text-xs font-medium text-foreground">
					Creative Brief / Prompt <span class="text-destructive">*</span>
				</label>
				<span class="text-[11px] text-muted-foreground">{prompt.length}/2000</span>
			</div>
			<textarea
				id="creative-prompt-input"
				rows={3}
				maxlength={2000}
				bind:value={prompt}
				oninput={handlePromptInput}
				placeholder="Describe the offer, visual mood, and target audience..."
				disabled={isGenerating}
				class="w-full px-3 py-2 text-sm bg-card text-foreground border border-input hover:border-border rounded-lg transition-colors focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50 resize-y"
			></textarea>
			{#if localError}
				<p role="alert" class="text-xs text-destructive">{localError}</p>
			{/if}
		</div>

		<div class="grid grid-cols-1 md:grid-cols-[1fr_auto] gap-4 items-end">
			<Input
				id="creative-offer-badge"
				label="Offer / Badge Overlay (optional)"
				helpText="Short promotional text stamped as a high-contrast badge on your poster (e.g., 25% OFF or LIMITED TIME)."
				placeholder="e.g. 25% OFF FESTIVE DROP"
				bind:value={offerBadge}
				disabled={isGenerating}
			/>

			<div class="space-y-1.5">
				<span class="inline-flex items-center gap-1.5 text-xs font-medium text-foreground">
					<span>Aspect Ratio</span>
					<HelpTip label="Help for Aspect Ratio" align="end" text="1:1 is square for feeds, 4:5 is tall Instagram portrait, 9:16 is full-screen Reels/Stories, and 16:9 is wide landscape/YouTube." />
				</span>
				<div class="flex flex-wrap gap-1.5" role="group" aria-label="Creative aspect ratio">
					{#each CREATIVE_ASPECT_RATIOS as ratio (ratio.value)}
						<button
							type="button"
							title={ratio.hint}
							onclick={() => (aspectRatio = ratio.value)}
							aria-pressed={aspectRatio === ratio.value}
							disabled={isGenerating}
							class="px-2.5 h-[38px] rounded-lg text-xs font-medium border transition-colors whitespace-nowrap cursor-pointer disabled:opacity-50 {aspectRatio ===
							ratio.value
								? 'bg-primary text-primary-foreground border-primary'
								: 'bg-background text-foreground border-input hover:bg-muted/50'}"
						>
							{ratio.value}
						</button>
					{/each}
				</div>
			</div>
		</div>
	</div>

	<!-- Active Brand Context Footer -->
	<div
		class="pt-4 border-t border-border flex flex-col sm:flex-row sm:items-center justify-between gap-3"
	>
		<div class="flex items-center gap-2.5 text-xs text-muted-foreground min-w-0">
			<Palette class="w-3.5 h-3.5 shrink-0 text-primary" />
			{#if brandKit?.isConfigured}
				<span class="truncate">
					Using <strong class="text-foreground font-medium">{brandKit.brandName}</strong> ({brandKit.brandVoice} voice)
				</span>
				<div class="flex items-center gap-1 shrink-0" aria-hidden="true">
					<span
						class="w-3 h-3 rounded-full border border-border"
						style="background-color: {brandKit.colors.primary};"
					></span>
					<span
						class="w-3 h-3 rounded-full border border-border"
						style="background-color: {brandKit.colors.secondary};"
					></span>
					<span
						class="w-3 h-3 rounded-full border border-border"
						style="background-color: {brandKit.colors.accent};"
					></span>
				</div>
			{:else}
				<span>
					Using default brand styling —
					<a href="/{workspaceId}/brand-kit" class="text-foreground underline underline-offset-2">
						customize Brand Kit
					</a>
				</span>
			{/if}
		</div>

		<Button type="submit" variant="primary" size="md" loading={isGenerating}>
			{#if !isGenerating}
				<Sparkles class="w-3.5 h-3.5 mr-1.5" />
			{/if}
			<span>{mediaType === 'reel' ? 'Generate Reel' : 'Generate Poster'}</span>
		</Button>
	</div>
</form>
