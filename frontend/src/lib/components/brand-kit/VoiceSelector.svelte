<script lang="ts">
	import type { BrandKitFonts } from '$lib/api/client';
	import Select from '$lib/components/ui/Select.svelte';
	import { BRAND_FONT_OPTIONS, BRAND_VOICE_OPTIONS } from '$lib/stores/brand-kit.svelte';

	interface Props {
		brandVoice?: string;
		fonts?: BrandKitFonts;
		canEdit?: boolean;
	}

	let {
		brandVoice = $bindable('Professional'),
		fonts = $bindable({ heading: 'Inter', body: 'Inter' }),
		canEdit = true
	}: Props = $props();

	const voiceOptions = BRAND_VOICE_OPTIONS.map((o) => ({ value: o.value, label: o.label }));
	const fontOptions = BRAND_FONT_OPTIONS.map((o) => ({ value: o.value, label: o.label }));

	function handleHeadingFontChange(nextHeading: string) {
		fonts = { ...fonts, heading: nextHeading };
	}

	function handleBodyFontChange(nextBody: string) {
		fonts = { ...fonts, body: nextBody };
	}
</script>

<section
	class="rounded-2xl border border-border bg-card p-6 space-y-5"
	aria-labelledby="voice-typography-heading"
>
	<div>
		<h2 id="voice-typography-heading" class="text-base font-semibold text-foreground">
			Brand Voice & Typography
		</h2>
		<p class="text-xs text-muted-foreground mt-0.5">
			Guide AI copywriting tone and poster font pairings across campaigns.
		</p>
	</div>

	<div class="space-y-4">
		<Select
			id="brand-voice-select"
			label="Brand Voice Tone"
			bind:value={brandVoice}
			options={voiceOptions}
			disabled={!canEdit}
		/>

		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
			<Select
				id="brand-heading-font-select"
				label="Heading Font"
				value={fonts.heading}
				options={fontOptions}
				disabled={!canEdit}
				onchange={handleHeadingFontChange}
			/>

			<Select
				id="brand-body-font-select"
				label="Body Copy Font"
				value={fonts.body}
				options={fontOptions}
				disabled={!canEdit}
				onchange={handleBodyFontChange}
			/>
		</div>
	</div>
</section>
