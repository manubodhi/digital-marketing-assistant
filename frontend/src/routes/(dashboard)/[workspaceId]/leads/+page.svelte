<script lang="ts">
	import { page } from '$app/stores';
	import Button from '$lib/components/ui/Button.svelte';
	import EmptyState from '$lib/components/ui/EmptyState.svelte';
	import HelpTip from '$lib/components/ui/HelpTip.svelte';
	import Skeleton from '$lib/components/ui/Skeleton.svelte';
	import { workspaceStore } from '$lib/stores/workspace.svelte';
	import {
		LEAD_SOURCES,
		LEAD_STATUSES,
		leadsStore,
		type LeadSource,
		type LeadStatus
	} from '$lib/stores/leads.svelte';
	import {
		AlertCircle,
		CheckCircle2,
		Download,
		MessageSquare,
		Plus,
		Search,
		Send,
		Settings2,
		Trash2,
		UserPlus,
		X
	} from 'lucide-svelte';

	let workspaceId = $derived($page.params.workspaceId ?? workspaceStore.currentWorkspace?.id ?? '');
	let lastLoadedWs = $state('');

	let showAddForm = $state(false);
	let showAutoReplyPanel = $state(false);
	let localError = $state<string | null>(null);

	// Add Lead form
	let newFullName = $state('');
	let newEmail = $state('');
	let newPhone = $state('');
	let newSource = $state<LeadSource>('manual');
	let newNotes = $state('');

	// Auto-reply form
	let arEnabled = $state(false);
	let arTrigger = $state<'all' | 'meta_lead_form' | 'whatsapp' | 'manual'>('all');
	let arTemplate = $state(
		'Hi {{name}}, thanks for reaching out! Our team will contact you shortly.'
	);
	let arNotifyPhone = $state('');

	// Detail drawer state
	let waMessage = $state('');
	let detailNotes = $state('');

	$effect(() => {
		const targetWsId = workspaceId;
		if (!targetWsId || targetWsId === lastLoadedWs) return;
		lastLoadedWs = targetWsId;
		leadsStore.clearMessages();
		Promise.all([leadsStore.loadLeads(targetWsId), leadsStore.loadAutoReply(targetWsId)]).then(
			() => {
				if (leadsStore.autoReply) {
					arEnabled = leadsStore.autoReply.isEnabled;
					arTrigger = leadsStore.autoReply.triggerSource;
					arTemplate = leadsStore.autoReply.greetingTemplate;
					arNotifyPhone = leadsStore.autoReply.notifyPhone;
				}
			}
		);
	});

	function statusBadgeClass(status: string): string {
		switch (status) {
			case 'new':
				return 'bg-blue-500/10 text-blue-600 dark:text-blue-400 border-blue-500/20';
			case 'contacted':
				return 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20';
			case 'qualified':
				return 'bg-purple-500/10 text-purple-600 dark:text-purple-400 border-purple-500/20';
			case 'converted':
				return 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20';
			case 'lost':
				return 'bg-muted text-muted-foreground border-border';
			default:
				return 'bg-muted text-muted-foreground border-border';
		}
	}

	function sourceLabel(source: string): string {
		return LEAD_SOURCES.find((s) => s.value === source)?.label ?? source;
	}

	async function handleAddLead(e: SubmitEvent) {
		e.preventDefault();
		localError = null;
		if (!newFullName.trim() && !newEmail.trim() && !newPhone.trim()) {
			localError = 'Provide at least a name, email, or phone number.';
			return;
		}
		const created = await leadsStore.createLead(workspaceId, {
			source: newSource,
			fullName: newFullName.trim(),
			email: newEmail.trim(),
			phone: newPhone.trim(),
			notes: newNotes.trim()
		});
		if (created) {
			newFullName = '';
			newEmail = '';
			newPhone = '';
			newNotes = '';
			showAddForm = false;
		}
	}

	async function handleSaveAutoReply(e: SubmitEvent) {
		e.preventDefault();
		localError = null;
		const ok = await leadsStore.saveAutoReply(workspaceId, {
			isEnabled: arEnabled,
			triggerSource: arTrigger,
			greetingTemplate: arTemplate.trim(),
			notifyPhone: arNotifyPhone.trim()
		});
		if (ok) {
			showAutoReplyPanel = false;
		}
	}

	async function openDetail(leadId: string) {
		waMessage = '';
		await leadsStore.loadDetail(workspaceId, leadId);
		detailNotes = leadsStore.selectedDetail?.lead.notes ?? '';
	}

	async function handleSendWhatsApp(e: SubmitEvent) {
		e.preventDefault();
		const leadId = leadsStore.selectedDetail?.lead.id;
		if (!leadId || !waMessage.trim()) return;
		const act = await leadsStore.sendWhatsApp(workspaceId, leadId, waMessage.trim());
		if (act) {
			waMessage = '';
		}
	}

	async function handleFilterChange() {
		if (!workspaceId) return;
		await leadsStore.loadLeads(workspaceId);
	}
</script>

<div class="max-w-6xl mx-auto space-y-6">
	<header class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 border-b border-border pb-4">
		<div>
			<h1 class="text-2xl font-bold text-foreground tracking-tight">Leads & WhatsApp CRM</h1>
			<p class="text-sm text-muted-foreground mt-1">
				Capture Meta Instant Lead Forms, manage your pipeline, and automate WhatsApp follow-ups.
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				onclick={() => (showAutoReplyPanel = !showAutoReplyPanel)}
			>
				<Settings2 class="w-4 h-4 mr-1.5" />
				WhatsApp Auto-Reply
			</Button>
			<Button variant="outline" size="sm" onclick={() => leadsStore.exportCsv(workspaceId)}>
				<Download class="w-4 h-4 mr-1.5" />
				Export CSV
			</Button>
			<Button variant="primary" size="sm" onclick={() => (showAddForm = !showAddForm)}>
				<Plus class="w-4 h-4 mr-1.5" />
				Add Lead
			</Button>
		</div>
	</header>

	{#if localError || leadsStore.errorMessage}
		<div
			role="alert"
			class="flex items-center gap-2.5 rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{localError ?? leadsStore.errorMessage}</span>
		</div>
	{/if}

	{#if leadsStore.successMessage}
		<div
			role="status"
			class="flex items-center gap-2.5 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-700 dark:text-emerald-400"
		>
			<CheckCircle2 class="w-4 h-4 shrink-0" />
			<span>{leadsStore.successMessage}</span>
		</div>
	{/if}

	<!-- Pipeline Summary Cards -->
	<section class="grid grid-cols-2 sm:grid-cols-4 gap-3" aria-label="Pipeline Summary">
		<div class="rounded-xl border border-border bg-card p-4">
			<p class="text-xs text-muted-foreground">Total Leads</p>
			<p class="text-2xl font-bold text-foreground mt-1">{leadsStore.totalCount}</p>
		</div>
		<div class="rounded-xl border border-border bg-card p-4">
			<p class="text-xs text-muted-foreground">New</p>
			<p class="text-2xl font-bold text-blue-600 dark:text-blue-400 mt-1">
				{leadsStore.newCount}
			</p>
		</div>
		<div class="rounded-xl border border-border bg-card p-4">
			<p class="text-xs text-muted-foreground">Qualified</p>
			<p class="text-2xl font-bold text-purple-600 dark:text-purple-400 mt-1">
				{leadsStore.qualifiedCount}
			</p>
		</div>
		<div class="rounded-xl border border-border bg-card p-4">
			<p class="text-xs text-muted-foreground">Converted</p>
			<p class="text-2xl font-bold text-emerald-600 dark:text-emerald-400 mt-1">
				{leadsStore.convertedCount}
			</p>
		</div>
	</section>

	{#if showAutoReplyPanel}
		<form
			onsubmit={handleSaveAutoReply}
			class="rounded-xl border border-border bg-card p-5 space-y-4 shadow-sm"
		>
			<div class="flex items-center justify-between">
				<div>
					<h2 class="text-base font-semibold text-foreground">
						WhatsApp Cloud API Auto-Reply & Notifications
					</h2>
					<p class="text-xs text-muted-foreground mt-0.5">
						Automatically greet incoming leads and notify your sales phone number.
					</p>
				</div>
				<button
					type="button"
					class="text-muted-foreground hover:text-foreground"
					onclick={() => (showAutoReplyPanel = false)}
					aria-label="Close auto-reply settings"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<label class="flex items-center gap-2.5 text-sm font-medium text-foreground">
					<input
						type="checkbox"
						bind:checked={arEnabled}
						class="h-4 w-4 rounded border-border"
					/>
					<span>Enable instant WhatsApp auto-reply</span>
				</label>

				<div>
					<label for="ar-trigger" class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground mb-1">
						<span>Trigger Source</span>
						<HelpTip label="Help for Trigger Source" text="Choose which lead sources trigger an automatic WhatsApp greeting—for example, only Meta Instant Lead Forms or all new leads." />
					</label>
					<select
						id="ar-trigger"
						bind:value={arTrigger}
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					>
						<option value="all">All Sources</option>
						<option value="meta_lead_form">Meta Lead Form</option>
						<option value="whatsapp">WhatsApp</option>
						<option value="manual">Manual</option>
					</select>
				</div>

				<div class="md:col-span-2">
					<label for="ar-template" class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground mb-1">
						<span>Greeting Template (supports <code>{'{{name}}'}</code>)</span>
						<HelpTip label="Help for Greeting Template" text="Sent automatically via WhatsApp when a new lead arrives. Use {{name}} to insert the lead's name automatically." />
					</label>
					<textarea
						id="ar-template"
						rows={2}
						bind:value={arTemplate}
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					></textarea>
				</div>

				<div class="md:col-span-2">
					<label for="ar-notify" class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground mb-1">
						<span>Sales Notification Phone (optional, E.164 format e.g. +15551234567)</span>
						<HelpTip label="Help for Sales Notification Phone" text="Your team's WhatsApp number to receive instant lead alerts. E.164 format means starting with + and your country code, with no spaces or dashes." />
					</label>
					<input
						id="ar-notify"
						type="text"
						bind:value={arNotifyPhone}
						placeholder="+15551234567"
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					/>
				</div>
			</div>

			<div class="flex justify-end gap-2">
				<Button type="submit" variant="primary" size="sm" loading={leadsStore.isMutating}>
					Save Auto-Reply Settings
				</Button>
			</div>
		</form>
	{/if}

	{#if showAddForm}
		<form
			onsubmit={handleAddLead}
			class="rounded-xl border border-border bg-card p-5 space-y-4 shadow-sm"
		>
			<div class="flex items-center justify-between">
				<h2 class="text-base font-semibold text-foreground flex items-center gap-2">
					<UserPlus class="w-4 h-4 text-primary" />
					<span>Add Manual Lead</span>
				</h2>
				<button
					type="button"
					class="text-muted-foreground hover:text-foreground"
					onclick={() => (showAddForm = false)}
					aria-label="Close add lead form"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
				<div>
					<label for="lead-name" class="block text-xs font-medium text-muted-foreground mb-1">
						Full Name
					</label>
					<input
						id="lead-name"
						type="text"
						bind:value={newFullName}
						placeholder="Jane Doe"
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					/>
				</div>
				<div>
					<label for="lead-email" class="block text-xs font-medium text-muted-foreground mb-1">
						Email
					</label>
					<input
						id="lead-email"
						type="email"
						bind:value={newEmail}
						placeholder="jane@example.com"
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					/>
				</div>
				<div>
					<label for="lead-phone" class="block text-xs font-medium text-muted-foreground mb-1">
						Phone (WhatsApp)
					</label>
					<input
						id="lead-phone"
						type="text"
						bind:value={newPhone}
						placeholder="+15551234567"
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					/>
				</div>
				<div>
					<label for="lead-source" class="block text-xs font-medium text-muted-foreground mb-1">
						Source
					</label>
					<select
						id="lead-source"
						bind:value={newSource}
						class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
					>
						{#each LEAD_SOURCES as src}
							<option value={src.value}>{src.label}</option>
						{/each}
					</select>
				</div>
			</div>

			<div>
				<label for="lead-notes" class="block text-xs font-medium text-muted-foreground mb-1">
					Notes
				</label>
				<input
					id="lead-notes"
					type="text"
					bind:value={newNotes}
					placeholder="Interested in spring promotion"
					class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
				/>
			</div>

			<div class="flex justify-end">
				<Button type="submit" variant="primary" size="sm" loading={leadsStore.isMutating}>
					Save Lead
				</Button>
			</div>
		</form>
	{/if}

	<!-- Filters Bar -->
	<section class="flex flex-col sm:flex-row gap-3 items-stretch sm:items-center justify-between">
		<div class="relative flex-1 max-w-sm">
			<Search class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2" />
			<input
				type="search"
				aria-label="Search leads"
				placeholder="Search name, email, or phone..."
				bind:value={leadsStore.searchQuery}
				onchange={handleFilterChange}
				class="w-full rounded-lg border border-border bg-background pl-9 pr-3 py-2 text-sm text-foreground"
			/>
		</div>
		<div class="flex flex-wrap gap-2">
			<select
				aria-label="Filter by status"
				bind:value={leadsStore.statusFilter}
				onchange={handleFilterChange}
				class="rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
			>
				<option value="">All Statuses</option>
				{#each LEAD_STATUSES as st}
					<option value={st.value}>{st.label}</option>
				{/each}
			</select>
			<select
				aria-label="Filter by source"
				bind:value={leadsStore.sourceFilter}
				onchange={handleFilterChange}
				class="rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
			>
				<option value="">All Sources</option>
				{#each LEAD_SOURCES as src}
					<option value={src.value}>{src.label}</option>
				{/each}
			</select>
		</div>
	</section>

	<!-- Leads Table -->
	{#if leadsStore.isLoading}
		<div class="space-y-2">
			<Skeleton class="h-12 w-full" />
			<Skeleton class="h-12 w-full" />
			<Skeleton class="h-12 w-full" />
		</div>
	{:else if leadsStore.leads.length === 0}
		<EmptyState
			title="No leads captured yet"
			description="Connect your Meta Page for Instant Lead Forms or add a lead manually to start tracking conversions."
		>
			{#snippet icon()}
				<MessageSquare class="w-6 h-6 text-muted-foreground" />
			{/snippet}
		</EmptyState>
	{:else}
		<div class="rounded-xl border border-border bg-card overflow-x-auto">
			<table class="w-full text-left border-collapse text-sm">
				<thead>
					<tr class="border-b border-border bg-muted/40 text-xs font-medium text-muted-foreground">
						<th class="px-4 py-3">Lead</th>
						<th class="px-4 py-3">Contact</th>
						<th class="px-4 py-3">Source</th>
						<th class="px-4 py-3">Pipeline Stage</th>
						<th class="px-4 py-3 text-right">Actions</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-border">
					{#each leadsStore.leads as lead (lead.id)}
						<tr class="hover:bg-muted/20 transition-colors">
							<td class="px-4 py-3 font-medium text-foreground">
								<button
									type="button"
									class="text-left hover:underline"
									onclick={() => openDetail(lead.id)}
								>
									{lead.fullName || 'Unnamed Lead'}
								</button>
							</td>
							<td class="px-4 py-3 text-xs text-muted-foreground">
								{#if lead.email}<div>{lead.email}</div>{/if}
								{#if lead.phone}<div>{lead.phone}</div>{/if}
							</td>
							<td class="px-4 py-3 text-xs text-muted-foreground">
								{sourceLabel(lead.source)}
							</td>
							<td class="px-4 py-3">
								<select
									aria-label="Pipeline stage for {lead.fullName || lead.id}"
									value={lead.status}
									onchange={(e) =>
										leadsStore.updateStatus(
											workspaceId,
											lead.id,
											(e.currentTarget as HTMLSelectElement).value as LeadStatus
										)}
									class="rounded-full border px-2.5 py-1 text-xs font-medium {statusBadgeClass(
										lead.status
									)}"
								>
									{#each LEAD_STATUSES as st}
										<option value={st.value}>{st.label}</option>
									{/each}
								</select>
							</td>
							<td class="px-4 py-3 text-right">
								<div class="inline-flex items-center gap-1">
									<Button
										variant="ghost"
										size="sm"
										onclick={() => openDetail(lead.id)}
									>
										Details
									</Button>
									<button
										type="button"
										class="p-1.5 text-muted-foreground hover:text-destructive rounded-md"
										aria-label="Delete lead"
										onclick={() => leadsStore.deleteLead(workspaceId, lead.id)}
									>
										<Trash2 class="w-4 h-4" />
									</button>
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}

	<!-- Lead Detail & WhatsApp Timeline Drawer -->
	{#if leadsStore.selectedDetail}
		{@const detail = leadsStore.selectedDetail}
		<aside
			aria-label="Lead details and timeline"
			class="rounded-xl border border-border bg-card p-5 space-y-5 shadow-md"
		>
			<div class="flex items-start justify-between gap-4 border-b border-border pb-3">
				<div>
					<h2 class="text-lg font-semibold text-foreground">
						{detail.lead.fullName || 'Unnamed Lead'}
					</h2>
					<p class="text-xs text-muted-foreground mt-0.5">
						{detail.lead.email || 'No email'} • {detail.lead.phone || 'No phone'} •
						{sourceLabel(detail.lead.source)}
					</p>
				</div>
				<button
					type="button"
					class="text-muted-foreground hover:text-foreground"
					onclick={() => leadsStore.closeDetail()}
					aria-label="Close lead details"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-5">
				<div class="space-y-4">
					<div>
						<label for="detail-notes" class="block text-xs font-medium text-muted-foreground mb-1">
							CRM Notes
						</label>
						<textarea
							id="detail-notes"
							rows={3}
							bind:value={detailNotes}
							class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
						></textarea>
						<div class="mt-2">
							<Button
								variant="outline"
								size="sm"
								loading={leadsStore.isMutating}
								onclick={() => leadsStore.updateNotes(workspaceId, detail.lead.id, detailNotes)}
							>
								Save Notes
							</Button>
						</div>
					</div>

					<form onsubmit={handleSendWhatsApp} class="space-y-2 border-t border-border pt-4">
						<label for="wa-msg" class="block text-xs font-medium text-muted-foreground">
							Send WhatsApp Message
						</label>
						<div class="flex gap-2">
							<input
								id="wa-msg"
								type="text"
								bind:value={waMessage}
								placeholder={detail.lead.phone
									? `Message ${detail.lead.phone}...`
									: 'Lead has no phone number'}
								disabled={!detail.lead.phone || leadsStore.isMutating}
								class="flex-1 rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground"
							/>
							<Button
								type="submit"
								variant="primary"
								size="sm"
								disabled={!detail.lead.phone || !waMessage.trim()}
								loading={leadsStore.isMutating}
							>
								<Send class="w-4 h-4 mr-1" />
								Send
							</Button>
						</div>
					</form>
				</div>

				<div>
					<h3 class="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-3">
						Activity Timeline
					</h3>
					{#if detail.activities.length === 0}
						<p class="text-xs text-muted-foreground">No recorded activities yet.</p>
					{:else}
						<ul class="space-y-2.5 max-h-64 overflow-y-auto pr-1">
							{#each detail.activities as act (act.id)}
								<li class="rounded-lg border border-border bg-background p-3 text-xs">
									<div class="flex items-center justify-between text-muted-foreground mb-1">
										<span class="font-medium text-foreground">{act.activityType}</span>
										<span>{new Date(act.createdAt).toLocaleString()}</span>
									</div>
									<p class="text-muted-foreground">{act.description}</p>
								</li>
							{/each}
						</ul>
					{/if}
				</div>
			</div>
		</aside>
	{/if}
</div>
