<script lang="ts">
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import { Building2, ChevronDown, Plus, Check } from 'lucide-svelte';

	interface Props {
		onSwitch?: (workspaceId: string) => void;
	}

	let { onSwitch }: Props = $props();

	let isOpen = $state(false);
	let isCreating = $state(false);
	let newWorkspaceName = $state('');
	let containerEl: HTMLDivElement | undefined = $state();

	function toggleDropdown() {
		isOpen = !isOpen;
		if (!isOpen) {
			isCreating = false;
		}
	}

	function closeDropdown() {
		isOpen = false;
		isCreating = false;
	}

	function handleSelect(id: string) {
		workspaceStore.selectWorkspace(id);
		closeDropdown();
		onSwitch?.(id);
	}

	async function handleCreate(e: SubmitEvent) {
		e.preventDefault();
		if (!newWorkspaceName.trim()) return;
		const created = await workspaceStore.createWorkspace(newWorkspaceName);
		if (created) {
			newWorkspaceName = '';
			closeDropdown();
			onSwitch?.(created.id);
		}
	}

	function handleWindowClick(e: MouseEvent) {
		if (isOpen && containerEl && !e.composedPath().includes(containerEl)) {
			closeDropdown();
		}
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (isOpen && e.key === 'Escape') {
			closeDropdown();
		}
	}
</script>

<svelte:window onclick={handleWindowClick} onkeydown={handleWindowKeydown} />

<div bind:this={containerEl} class="relative inline-block text-left">
	<button
		type="button"
		onclick={toggleDropdown}
		aria-haspopup="listbox"
		aria-expanded={isOpen}
		class="inline-flex items-center gap-2 px-3 py-1.5 text-xs font-medium rounded-lg border border-border bg-card hover:bg-muted text-foreground transition-colors cursor-pointer"
	>
		<Building2 class="w-3.5 h-3.5 text-muted-foreground" />
		<span class="max-w-[140px] truncate">
			{workspaceStore.currentWorkspace?.name ?? 'Select Workspace'}
		</span>
		<ChevronDown class="w-3.5 h-3.5 text-muted-foreground transition-transform {isOpen ? 'rotate-180' : ''}" />
	</button>

	{#if isOpen}
		<div
			data-testid="workspace-popover"
			class="absolute left-0 mt-1.5 w-64 rounded-xl border border-border bg-popover text-popover-foreground shadow-xl z-50 p-1.5 space-y-1"
		>
			<div class="px-2 py-1 text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
				Workspaces
			</div>

			{#if workspaceStore.workspaces.length === 0}
				<div class="px-2.5 py-2 text-xs text-muted-foreground">
					No workspaces found
				</div>
			{:else}
				<div role="listbox" aria-label="Workspaces" class="max-h-48 overflow-y-auto space-y-0.5">
					{#each workspaceStore.workspaces as ws (ws.id)}
						<button
							type="button"
							role="option"
							aria-selected={ws.id === workspaceStore.currentWorkspace?.id}
							onclick={() => handleSelect(ws.id)}
							class="w-full flex items-center justify-between px-2.5 py-1.5 text-xs rounded-md text-left transition-colors hover:bg-muted cursor-pointer {ws.id ===
							workspaceStore.currentWorkspace?.id
								? 'bg-muted font-medium text-foreground'
								: 'text-muted-foreground hover:text-foreground'}"
						>
							<span class="truncate">{ws.name}</span>
							{#if ws.id === workspaceStore.currentWorkspace?.id}
								<Check class="w-3.5 h-3.5 text-primary shrink-0" />
							{/if}
						</button>
					{/each}
				</div>
			{/if}

			<div class="border-t border-border pt-1">
				{#if !isCreating}
					<button
						type="button"
						onclick={(e) => {
							e.stopPropagation();
							isCreating = true;
						}}
						class="w-full flex items-center gap-2 px-2.5 py-1.5 text-xs rounded-md text-muted-foreground hover:text-foreground hover:bg-muted transition-colors cursor-pointer"
					>
						<Plus class="w-3.5 h-3.5" />
						<span>New Workspace</span>
					</button>
				{:else}
					<form onsubmit={handleCreate} class="p-1 space-y-2">
						<input
							type="text"
							aria-label="New workspace name"
							placeholder="Workspace name"
							bind:value={newWorkspaceName}
							class="w-full px-2 py-1.5 text-xs bg-background text-foreground border border-input rounded-md focus-visible:outline-hidden focus-visible:ring-1 focus-visible:ring-ring"
							required
						/>
						<div class="flex items-center justify-end gap-1.5">
							<button
								type="button"
								onclick={(e) => {
									e.stopPropagation();
									isCreating = false;
								}}
								class="px-2 py-1 text-[10px] rounded hover:bg-muted text-muted-foreground cursor-pointer"
							>
								Cancel
							</button>
							<button
								type="submit"
								class="px-2.5 py-1 text-[10px] bg-primary text-primary-foreground rounded hover:bg-primary/90 cursor-pointer font-medium"
							>
								Create
							</button>
						</div>
					</form>
				{/if}
			</div>
		</div>
	{/if}
</div>
