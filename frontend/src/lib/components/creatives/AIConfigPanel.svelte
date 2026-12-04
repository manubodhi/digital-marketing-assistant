<script lang="ts">
	import type { UpsertWorkspaceAIConfigRequest, WorkspaceAIConfigDTO } from '$lib/api/client';
	import Button from '$lib/components/ui/Button.svelte';
	import HelpTip from '$lib/components/ui/HelpTip.svelte';
	import Input from '$lib/components/ui/Input.svelte';
	import Select from '$lib/components/ui/Select.svelte';
	import { ChevronDown, KeyRound, ShieldCheck, Trash2 } from 'lucide-svelte';

	interface Props {
		config?: WorkspaceAIConfigDTO | null;
		canEdit?: boolean;
		isSaving?: boolean;
		onSave: (payload: UpsertWorkspaceAIConfigRequest) => Promise<boolean>;
		onRemove: () => Promise<boolean>;
	}

	let { config = null, canEdit = false, isSaving = false, onSave, onRemove }: Props = $props();

	let isExpanded = $state(false);
	let provider = $state<'gemini' | 'ideogram'>('gemini');
	let apiKey = $state('');
	let copyModel = $state('');
	let imageModel = $state('');
	let localError = $state<string | null>(null);

	const providerOptions = [
		{ value: 'gemini', label: 'Google Gemini + Imagen 3' },
		{ value: 'ideogram', label: 'Ideogram Visual Studio' }
	];

	function togglePanel() {
		if (!canEdit) return;
		if (!isExpanded && config) {
			if (config.provider === 'gemini' || config.provider === 'ideogram') {
				provider = config.provider;
			}
			copyModel = config.copyModel ?? '';
			imageModel = config.imageModel ?? '';
		}
		localError = null;
		isExpanded = !isExpanded;
	}

	async function handleSave(e: SubmitEvent) {
		e.preventDefault();
		localError = null;
		const trimmedKey = apiKey.trim();
		if (trimmedKey.length < 8) {
			localError = 'API key must be at least 8 characters.';
			return;
		}
		const ok = await onSave({
			provider,
			apiKey: trimmedKey,
			copyModel: copyModel.trim() || undefined,
			imageModel: imageModel.trim() || undefined
		});
		if (ok) {
			apiKey = '';
			isExpanded = false;
		}
	}

	async function handleRemove() {
		localError = null;
		const ok = await onRemove();
		if (ok) {
			apiKey = '';
			isExpanded = false;
		}
	}
</script>

<section class="rounded-2xl border border-border bg-card px-5 py-4 space-y-4">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div class="flex items-center gap-2.5 min-w-0">
			<KeyRound class="w-4 h-4 text-primary shrink-0" />
			<div class="min-w-0">
				<div class="flex flex-wrap items-center gap-2">
					<span class="inline-flex items-center gap-1.5 text-xs font-semibold text-foreground">
						<span>AI Engine Configuration</span>
						<HelpTip label="Help for AI Engine Configuration" text="Bring Your Own Key (BYOK): connect your own Google Gemini or Ideogram API key so this workspace uses your provider quota directly. Leave model fields blank for defaults." />
					</span>
					{#if config?.mode === 'byok'}
						<span
							class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-medium border border-emerald-500/30 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
						>
							<ShieldCheck class="w-3 h-3" />
							<span>BYOK: {config.provider} ({config.maskedKeyHint})</span>
						</span>
					{:else if config?.mode === 'platform'}
						<span
							class="px-2 py-0.5 rounded-full text-[11px] font-medium border border-border bg-muted text-muted-foreground"
						>
							Platform Managed ({config.provider || 'mock'})
						</span>
					{:else}
						<span
							class="px-2 py-0.5 rounded-full text-[11px] font-medium border border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400"
						>
							Not configured — add BYOK key
						</span>
					{/if}
				</div>
				<p class="text-[11px] text-muted-foreground mt-0.5">
					Keys are encrypted with AES-256-GCM at rest and never exposed after saving.
				</p>
			</div>
		</div>

		{#if canEdit}
			<Button type="button" variant="outline" size="sm" onclick={togglePanel}>
				<span>{config?.hasApiKey ? 'Manage BYOK Key' : 'Connect Own API Key'}</span>
				<ChevronDown
					class="w-3.5 h-3.5 ml-1.5 transition-transform {isExpanded ? 'rotate-180' : ''}"
				/>
			</Button>
		{/if}
	</div>

	{#if isExpanded && canEdit}
		<form onsubmit={handleSave} class="pt-4 border-t border-border space-y-4">
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<Select
					id="byok-provider-select"
					label="AI Provider"
					bind:value={provider}
					options={providerOptions}
					disabled={isSaving}
				/>

				<Input
					id="byok-api-key-input"
					type="password"
					label="Provider API Key"
					placeholder={config?.hasApiKey ? `Current: ${config.maskedKeyHint}` : 'AIzaSy... or Ideogram key'}
					bind:value={apiKey}
					required
					disabled={isSaving}
				/>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<Input
					id="byok-copy-model-input"
					type="text"
					label="Copy Model (optional)"
					placeholder="gemini-2.5-flash"
					bind:value={copyModel}
					disabled={isSaving}
				/>

				<Input
					id="byok-image-model-input"
					type="text"
					label="Image Model (optional)"
					placeholder={provider === 'gemini' ? 'imagen-3.0-generate-002' : 'V_2'}
					bind:value={imageModel}
					disabled={isSaving}
				/>
			</div>

			{#if localError}
				<p role="alert" class="text-xs text-destructive">{localError}</p>
			{/if}

			<div class="flex flex-wrap items-center justify-end gap-2">
				{#if config?.hasApiKey}
					<Button
						type="button"
						variant="outline"
						size="sm"
						loading={isSaving}
						onclick={handleRemove}
					>
						<Trash2 class="w-3.5 h-3.5 mr-1 text-destructive" />
						<span>Remove BYOK Key</span>
					</Button>
				{/if}

				<Button type="submit" variant="primary" size="sm" loading={isSaving}>
					<span>Save Encrypted Key</span>
				</Button>
			</div>
		</form>
	{/if}
</section>
