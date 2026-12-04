import {
	apiClient,
	type CreateLeadRequest,
	type LeadActivityDTO,
	type LeadDetailDTO,
	type LeadDTO,
	type UpsertWhatsAppAutoReplyRequest,
	type WhatsAppAutoReplyDTO
} from '$lib/api/client';

export type LeadStatus = 'new' | 'contacted' | 'qualified' | 'converted' | 'lost';
export type LeadSource = 'meta_lead_form' | 'whatsapp' | 'google_ads' | 'manual';

export const LEAD_STATUSES: { value: LeadStatus; label: string }[] = [
	{ value: 'new', label: 'New' },
	{ value: 'contacted', label: 'Contacted' },
	{ value: 'qualified', label: 'Qualified' },
	{ value: 'converted', label: 'Converted' },
	{ value: 'lost', label: 'Lost' }
];

export const LEAD_SOURCES: { value: LeadSource; label: string }[] = [
	{ value: 'meta_lead_form', label: 'Meta Lead Form' },
	{ value: 'whatsapp', label: 'WhatsApp' },
	{ value: 'google_ads', label: 'Google Ads' },
	{ value: 'manual', label: 'Manual' }
];

export class LeadsStore {
	leads = $state<LeadDTO[]>([]);
	selectedDetail = $state<LeadDetailDTO | null>(null);
	autoReply = $state<WhatsAppAutoReplyDTO | null>(null);

	statusFilter = $state<string>('');
	sourceFilter = $state<string>('');
	searchQuery = $state<string>('');

	isLoading = $state(false);
	isDetailLoading = $state(false);
	isMutating = $state(false);
	errorMessage = $state<string | null>(null);
	successMessage = $state<string | null>(null);

	totalCount = $derived(this.leads.length);
	newCount = $derived(this.leads.filter((l) => l.status === 'new').length);
	qualifiedCount = $derived(this.leads.filter((l) => l.status === 'qualified').length);
	convertedCount = $derived(this.leads.filter((l) => l.status === 'converted').length);

	clearMessages() {
		this.errorMessage = null;
		this.successMessage = null;
	}

	async loadLeads(workspaceId: string): Promise<void> {
		this.isLoading = true;
		this.errorMessage = null;
		try {
			this.leads = await apiClient.listLeads(workspaceId, {
				status: this.statusFilter || undefined,
				source: this.sourceFilter || undefined,
				search: this.searchQuery.trim() || undefined
			});
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to load leads.';
		} finally {
			this.isLoading = false;
		}
	}

	async loadDetail(workspaceId: string, leadId: string): Promise<void> {
		this.isDetailLoading = true;
		this.errorMessage = null;
		try {
			this.selectedDetail = await apiClient.getLeadDetail(workspaceId, leadId);
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to load lead detail.';
		} finally {
			this.isDetailLoading = false;
		}
	}

	closeDetail() {
		this.selectedDetail = null;
	}

	async createLead(workspaceId: string, input: CreateLeadRequest): Promise<LeadDTO | null> {
		this.isMutating = true;
		this.clearMessages();
		try {
			const created = await apiClient.createLead(workspaceId, input);
			this.leads = [created, ...this.leads];
			this.successMessage = 'Lead added to CRM.';
			return created;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to create lead.';
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async updateStatus(workspaceId: string, leadId: string, status: LeadStatus): Promise<boolean> {
		this.isMutating = true;
		this.clearMessages();
		try {
			const updated = await apiClient.updateLead(workspaceId, leadId, { status });
			this.leads = this.leads.map((l) => (l.id === leadId ? updated : l));
			if (this.selectedDetail?.lead.id === leadId) {
				await this.loadDetail(workspaceId, leadId);
			}
			this.successMessage = `Lead moved to ${status}.`;
			return true;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to update lead status.';
			return false;
		} finally {
			this.isMutating = false;
		}
	}

	async updateNotes(workspaceId: string, leadId: string, notes: string): Promise<boolean> {
		this.isMutating = true;
		this.clearMessages();
		try {
			const updated = await apiClient.updateLead(workspaceId, leadId, { notes });
			this.leads = this.leads.map((l) => (l.id === leadId ? updated : l));
			if (this.selectedDetail?.lead.id === leadId) {
				await this.loadDetail(workspaceId, leadId);
			}
			this.successMessage = 'Lead notes saved.';
			return true;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to save lead notes.';
			return false;
		} finally {
			this.isMutating = false;
		}
	}

	async deleteLead(workspaceId: string, leadId: string): Promise<boolean> {
		this.isMutating = true;
		this.clearMessages();
		try {
			await apiClient.deleteLead(workspaceId, leadId);
			this.leads = this.leads.filter((l) => l.id !== leadId);
			if (this.selectedDetail?.lead.id === leadId) {
				this.selectedDetail = null;
			}
			this.successMessage = 'Lead deleted.';
			return true;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to delete lead.';
			return false;
		} finally {
			this.isMutating = false;
		}
	}

	async sendWhatsApp(
		workspaceId: string,
		leadId: string,
		message: string
	): Promise<LeadActivityDTO | null> {
		this.isMutating = true;
		this.clearMessages();
		try {
			const act = await apiClient.sendLeadWhatsApp(workspaceId, leadId, { message });
			if (this.selectedDetail?.lead.id === leadId) {
				this.selectedDetail = {
					...this.selectedDetail,
					activities: [act, ...this.selectedDetail.activities]
				};
			}
			this.successMessage = 'WhatsApp message sent.';
			return act;
		} catch (err) {
			this.errorMessage =
				err instanceof Error ? err.message : 'Failed to send WhatsApp message.';
			return null;
		} finally {
			this.isMutating = false;
		}
	}

	async loadAutoReply(workspaceId: string): Promise<void> {
		try {
			this.autoReply = await apiClient.getWhatsAppAutoReply(workspaceId);
		} catch (err) {
			this.errorMessage =
				err instanceof Error ? err.message : 'Failed to load WhatsApp auto-reply settings.';
		}
	}

	async saveAutoReply(
		workspaceId: string,
		input: UpsertWhatsAppAutoReplyRequest
	): Promise<boolean> {
		this.isMutating = true;
		this.clearMessages();
		try {
			this.autoReply = await apiClient.upsertWhatsAppAutoReply(workspaceId, input);
			this.successMessage = 'WhatsApp auto-reply settings saved.';
			return true;
		} catch (err) {
			this.errorMessage =
				err instanceof Error ? err.message : 'Failed to save auto-reply settings.';
			return false;
		} finally {
			this.isMutating = false;
		}
	}

	async exportCsv(workspaceId: string): Promise<string | null> {
		this.clearMessages();
		try {
			const csv = await apiClient.exportLeadsCsv(workspaceId, {
				status: this.statusFilter || undefined,
				source: this.sourceFilter || undefined,
				search: this.searchQuery.trim() || undefined
			});
			if (typeof document !== 'undefined') {
				const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
				const url = URL.createObjectURL(blob);
				const a = document.createElement('a');
				a.href = url;
				a.download = `leads-${workspaceId.slice(0, 8)}.csv`;
				a.click();
				URL.revokeObjectURL(url);
			}
			this.successMessage = 'Leads exported to CSV.';
			return csv;
		} catch (err) {
			this.errorMessage = err instanceof Error ? err.message : 'Failed to export CSV.';
			return null;
		}
	}
}

export const leadsStore = new LeadsStore();
