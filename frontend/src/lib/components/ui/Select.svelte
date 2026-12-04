<script lang="ts">
	import { Check, ChevronDown } from 'lucide-svelte';
	import HelpTip from './HelpTip.svelte';

	export interface SelectOption {
		value: string;
		label: string;
	}

	interface Props {
		id?: string;
		label?: string;
		helpText?: string;
		ariaLabel?: string;
		value?: string;
		options: SelectOption[];
		size?: 'sm' | 'md';
		align?: 'left' | 'right';
		disabled?: boolean;
		error?: string;
		onchange?: (value: string) => void;
	}

	let {
		id,
		label,
		helpText,
		ariaLabel,
		value = $bindable(''),
		options,
		size = 'md',
		align = 'left',
		disabled = false,
		error,
		onchange
	}: Props = $props();

	const fallbackId = $props.id();
	const triggerId = $derived(id ?? fallbackId);
	const listboxId = $derived(`${triggerId}-listbox`);

	let isOpen = $state(false);
	let highlightedIndex = $state(0);
	let containerEl: HTMLDivElement | undefined = $state();
	let triggerEl: HTMLButtonElement | undefined = $state();

	let selectedOption = $derived(options.find((opt) => opt.value === value) ?? options[0]);

	function syncHighlightToValue() {
		const idx = options.findIndex((opt) => opt.value === value);
		highlightedIndex = idx >= 0 ? idx : 0;
	}

	function toggleDropdown() {
		if (disabled) return;
		if (!isOpen) {
			syncHighlightToValue();
		}
		isOpen = !isOpen;
	}

	function closeDropdown(restoreFocus = false) {
		isOpen = false;
		if (restoreFocus) {
			triggerEl?.focus();
		}
	}

	function selectOption(opt: SelectOption) {
		if (disabled) return;
		const changed = value !== opt.value;
		value = opt.value;
		closeDropdown(true);
		if (changed) {
			onchange?.(opt.value);
		}
	}

	function handleWindowClick(e: MouseEvent) {
		if (isOpen && containerEl && !e.composedPath().includes(containerEl)) {
			closeDropdown(false);
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (disabled || options.length === 0) return;

		if (e.key === 'Escape') {
			if (isOpen) {
				e.preventDefault();
				closeDropdown(true);
			}
			return;
		}

		if (e.key === 'Tab' && isOpen) {
			closeDropdown(false);
			return;
		}

		if (e.key === 'ArrowDown') {
			e.preventDefault();
			if (!isOpen) {
				syncHighlightToValue();
				isOpen = true;
			} else {
				highlightedIndex = (highlightedIndex + 1) % options.length;
			}
			return;
		}

		if (e.key === 'ArrowUp') {
			e.preventDefault();
			if (!isOpen) {
				syncHighlightToValue();
				isOpen = true;
			} else {
				highlightedIndex = (highlightedIndex - 1 + options.length) % options.length;
			}
			return;
		}

		if ((e.key === 'Enter' || e.key === ' ') && isOpen) {
			e.preventDefault();
			const target = options[highlightedIndex];
			if (target) {
				selectOption(target);
			}
		}
	}

	const sizeClasses = {
		sm: 'h-8 px-3 text-xs rounded-md bg-background text-foreground min-w-[104px]',
		md: 'w-full h-[38px] px-3 text-sm rounded-lg bg-card text-foreground'
	};
</script>

<svelte:window onclick={handleWindowClick} />

<div class="flex flex-col space-y-1.5 {size === 'md' ? 'w-full' : ''} text-left">
	{#if label}
		<div class="flex items-center gap-1.5">
			<label for={triggerId} class="text-xs font-medium text-foreground">
				{label}
			</label>
			{#if helpText}
				<HelpTip label={`Help for ${label}`} text={helpText} />
			{/if}
		</div>
	{/if}

	<div bind:this={containerEl} class="relative {size === 'md' ? 'w-full' : 'inline-block'}">
		<button
			bind:this={triggerEl}
			id={triggerId}
			type="button"
			{disabled}
			aria-haspopup="listbox"
			aria-expanded={isOpen}
			aria-controls={listboxId}
			aria-label={label ? undefined : ariaLabel}
			onclick={toggleDropdown}
			onkeydown={handleKeydown}
			class="inline-flex items-center justify-between gap-2 border transition-colors focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50 disabled:pointer-events-none cursor-pointer {sizeClasses[
				size
			]} {error
				? 'border-destructive focus-visible:ring-destructive'
				: 'border-input hover:border-border hover:bg-muted/50'}"
		>
			<span class="truncate">{selectedOption?.label ?? ''}</span>
			<ChevronDown
				class="w-3.5 h-3.5 text-muted-foreground shrink-0 transition-transform {isOpen ? 'rotate-180' : ''}"
			/>
		</button>

		{#if isOpen}
			<div
				id={listboxId}
				role="listbox"
				aria-label={label ?? ariaLabel}
				onkeydown={handleKeydown}
				tabindex="-1"
				class="absolute mt-1.5 z-50 {align === 'right'
					? 'right-0'
					: 'left-0'} {size === 'md'
					? 'w-full'
					: 'min-w-[140px] w-max'} max-h-48 overflow-y-auto rounded-xl border border-border bg-popover text-popover-foreground shadow-xl p-1.5 space-y-0.5"
			>
				{#each options as opt, index (opt.value)}
					<button
						type="button"
						role="option"
						aria-selected={opt.value === value}
						onclick={() => selectOption(opt)}
						class="w-full flex items-center justify-between gap-3 px-2.5 py-1.5 text-xs rounded-md text-left transition-colors hover:bg-muted cursor-pointer {opt.value ===
						value
							? 'bg-muted font-medium text-foreground'
							: highlightedIndex === index
								? 'bg-muted/60 text-foreground'
								: 'text-muted-foreground hover:text-foreground'}"
					>
						<span>{opt.label}</span>
						{#if opt.value === value}
							<Check class="w-3.5 h-3.5 text-primary shrink-0" />
						{/if}
					</button>
				{/each}
			</div>
		{/if}
	</div>

	{#if error}
		<span class="text-xs text-destructive">{error}</span>
	{/if}
</div>
