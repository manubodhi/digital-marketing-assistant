<script lang="ts">
	import type { BrandKitColors } from '$lib/api/client';
	import HelpTip from '$lib/components/ui/HelpTip.svelte';

	interface Props {
		colors?: BrandKitColors;
		canEdit?: boolean;
	}

	let {
		colors = $bindable({
			primary: '#6366f1',
			secondary: '#0f172a',
			accent: '#f59e0b'
		}),
		canEdit = true
	}: Props = $props();

	const HEX_COLOR_RE = /^#[0-9a-fA-F]{6}$/;

	type ColorKey = keyof BrandKitColors;

	const swatches: { key: ColorKey; label: string; hint: string }[] = [
		{ key: 'primary', label: 'Primary Color', hint: 'Main CTAs and headline highlights' },
		{ key: 'secondary', label: 'Secondary Color', hint: 'Backgrounds, footers & contrast blocks' },
		{ key: 'accent', label: 'Accent Color', hint: 'Badges, offers & visual emphasis' }
	];

	function safePickerColor(value: string, fallback: string): string {
		return HEX_COLOR_RE.test(value) ? value : fallback;
	}

	function handlePickerInput(key: ColorKey, event: Event) {
		const target = event.currentTarget as HTMLInputElement;
		colors = { ...colors, [key]: target.value.toLowerCase() };
	}

	function handleHexInput(key: ColorKey, event: Event) {
		const target = event.currentTarget as HTMLInputElement;
		colors = { ...colors, [key]: target.value.trim() };
	}
</script>

<section
	class="rounded-2xl border border-border bg-card p-6 space-y-5"
	aria-labelledby="palette-editor-heading"
>
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
		<div>
			<h2 id="palette-editor-heading" class="text-base font-semibold text-foreground inline-flex items-center gap-1.5">
				<span>Color Palette</span>
				<HelpTip label="Help for Color Palette" text="Pick colors with the square swatches or paste a 6-digit web color code (like #6366f1). AI posters and Reels automatically use these 3 brand colors." />
			</h2>
			<p class="text-xs text-muted-foreground mt-0.5">
				Define the 3 core brand hex colors used across AI-generated templates.
			</p>
		</div>

		<div
			class="flex items-center rounded-lg overflow-hidden border border-border h-7 w-28 shrink-0"
			aria-label="Live color palette swatch preview"
		>
			<div
				class="h-full flex-1"
				style="background-color: {safePickerColor(colors.primary, '#6366f1')}"
				title="Primary: {colors.primary}"
			></div>
			<div
				class="h-full flex-1"
				style="background-color: {safePickerColor(colors.secondary, '#0f172a')}"
				title="Secondary: {colors.secondary}"
			></div>
			<div
				class="h-full flex-1"
				style="background-color: {safePickerColor(colors.accent, '#f59e0b')}"
				title="Accent: {colors.accent}"
			></div>
		</div>
	</div>

	<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
		{#each swatches as swatch (swatch.key)}
			{@const rawVal = colors[swatch.key]}
			{@const isValidHex = HEX_COLOR_RE.test(rawVal)}
			<div class="rounded-xl border border-border/80 bg-background/60 p-3.5 space-y-2.5">
				<div class="flex items-center justify-between gap-2">
					<label
						for={`brand-color-hex-${swatch.key}`}
						class="text-xs font-medium text-foreground"
					>
						{swatch.label}
					</label>
					<input
						id={`brand-color-picker-${swatch.key}`}
						aria-label={`${swatch.label} color picker`}
						type="color"
						value={safePickerColor(rawVal, '#6366f1')}
						disabled={!canEdit}
						oninput={(e) => handlePickerInput(swatch.key, e)}
						class="w-7 h-7 rounded-md border border-border bg-transparent cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed p-0"
					/>
				</div>

				<input
					id={`brand-color-hex-${swatch.key}`}
					data-testid={`brand-color-${swatch.key}`}
					type="text"
					maxlength={7}
					spellcheck="false"
					value={rawVal}
					disabled={!canEdit}
					oninput={(e) => handleHexInput(swatch.key, e)}
					placeholder="#6366f1"
					class="w-full px-2.5 py-1.5 rounded-lg border text-xs font-mono bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-primary/50 disabled:opacity-60 disabled:cursor-not-allowed {isValidHex
						? 'border-input'
						: 'border-destructive'}"
				/>

				{#if !isValidHex}
					<p class="text-[11px] text-destructive">Enter a 6-digit hex (e.g. #6366f1).</p>
				{:else}
					<p class="text-[11px] text-muted-foreground">{swatch.hint}</p>
				{/if}
			</div>
		{/each}
	</div>
</section>
