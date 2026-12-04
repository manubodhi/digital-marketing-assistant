<script lang="ts">
	import HelpTip from './HelpTip.svelte';

	interface Props {
		id?: string;
		type?: string;
		label?: string;
		helpText?: string;
		placeholder?: string;
		value?: string;
		error?: string;
		required?: boolean;
		disabled?: boolean;
		oninput?: (event: Event) => void;
	}

	let {
		id,
		type = 'text',
		label,
		helpText,
		placeholder,
		value = $bindable(''),
		error,
		required = false,
		disabled = false,
		oninput
	}: Props = $props();

	const fallbackId = $props.id();
	const inputId = $derived(id ?? fallbackId);
</script>

<div class="flex flex-col space-y-1.5 w-full text-left">
	{#if label}
		<div class="flex items-center gap-1.5">
			<label for={inputId} class="text-xs font-medium text-foreground">
				{label}
				{#if required}<span class="text-destructive">*</span>{/if}
			</label>
			{#if helpText}
				<HelpTip label={`Help for ${label}`} text={helpText} />
			{/if}
		</div>
	{/if}

	<input
		id={inputId}
		{type}
		{placeholder}
		bind:value
		{required}
		{disabled}
		{oninput}
		class="w-full px-3 py-2 text-sm bg-card text-foreground border rounded-lg transition-colors focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50 disabled:cursor-not-allowed {error
			? 'border-destructive focus-visible:ring-destructive'
			: 'border-input hover:border-border'}"
	/>

	{#if error}
		<span class="text-xs text-destructive">{error}</span>
	{/if}
</div>
