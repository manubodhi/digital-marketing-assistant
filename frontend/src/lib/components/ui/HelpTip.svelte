<script lang="ts">
	import type { Snippet } from 'svelte';
	import { HelpCircle } from 'lucide-svelte';

	interface Props {
		id?: string;
		label?: string;
		title?: string;
		text?: string;
		children?: Snippet;
		side?: 'top' | 'bottom' | 'left' | 'right';
		align?: 'start' | 'center' | 'end';
	}

	let {
		id,
		label = 'More information',
		title,
		text,
		children,
		side = 'top',
		align = 'center'
	}: Props = $props();

	const fallbackId = $props.id();
	let popoverId = $derived(id ?? `helptip-${fallbackId}`);

	let isOpen = $state(false);
	let isPinned = $state(false);
	let containerEl = $state<HTMLSpanElement | null>(null);
	let triggerEl = $state<HTMLButtonElement | null>(null);
	let hoverTimer: ReturnType<typeof setTimeout> | null = null;

	function clearHoverTimer() {
		if (hoverTimer !== null) {
			clearTimeout(hoverTimer);
			hoverTimer = null;
		}
	}

	function openPopover() {
		clearHoverTimer();
		isOpen = true;
	}

	function scheduleClose() {
		if (isPinned) return;
		clearHoverTimer();
		hoverTimer = setTimeout(() => {
			isOpen = false;
		}, 100);
	}

	function toggleClick(e: MouseEvent) {
		e.stopPropagation();
		clearHoverTimer();
		if (isOpen && isPinned) {
			isOpen = false;
			isPinned = false;
		} else {
			isOpen = true;
			isPinned = true;
		}
	}

	function closePopover(restoreFocus = false) {
		clearHoverTimer();
		isOpen = false;
		isPinned = false;
		if (restoreFocus) {
			triggerEl?.focus();
		}
	}

	function handleWindowClick(e: MouseEvent) {
		if (!isOpen || !containerEl) return;
		if (!e.composedPath().includes(containerEl)) {
			closePopover(false);
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && isOpen) {
			e.preventDefault();
			e.stopPropagation();
			closePopover(true);
		}
	}

	function handleFocusOut(e: FocusEvent) {
		if (!containerEl) return;
		const next = e.relatedTarget as Node | null;
		if (!next || !containerEl.contains(next)) {
			closePopover(false);
		}
	}

	let positionClasses = $derived.by(() => {
		const sideClass =
			side === 'bottom'
				? 'top-full mt-2'
				: side === 'left'
					? 'right-full mr-2 top-1/2 -translate-y-1/2'
					: side === 'right'
						? 'left-full ml-2 top-1/2 -translate-y-1/2'
						: 'bottom-full mb-2';

		if (side === 'left' || side === 'right') {
			return sideClass;
		}

		const alignClass =
			align === 'start'
				? 'left-0'
				: align === 'end'
					? 'right-0'
					: 'left-1/2 -translate-x-1/2';

		return `${sideClass} ${alignClass}`;
	});
</script>

<svelte:window onclick={handleWindowClick} />

<span
	bind:this={containerEl}
	role="presentation"
	class="relative inline-flex items-center align-middle"
	onmouseenter={openPopover}
	onmouseleave={scheduleClose}
	onfocusin={openPopover}
	onfocusout={handleFocusOut}
	onkeydown={handleKeydown}
>
	<button
		bind:this={triggerEl}
		type="button"
		aria-expanded={isOpen}
		aria-controls={popoverId}
		aria-label={label}
		onclick={toggleClick}
		class="inline-flex h-4 w-4 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring"
	>
		<HelpCircle class="h-3.5 w-3.5" aria-hidden="true" />
	</button>

	{#if isOpen}
		<div
			id={popoverId}
			role="tooltip"
			tabindex="-1"
			class="absolute z-50 w-64 rounded-xl border border-border bg-popover p-3 text-left text-xs font-normal leading-relaxed text-popover-foreground shadow-xl {positionClasses}"
		>
			{#if title}
				<p class="mb-1 font-semibold text-foreground">{title}</p>
			{/if}
			{#if text}
				<p class="text-muted-foreground">{text}</p>
			{/if}
			{#if children}
				{@render children()}
			{/if}
		</div>
	{/if}
</span>
