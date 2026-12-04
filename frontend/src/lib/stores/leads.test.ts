import { beforeEach, describe, expect, it, vi } from 'vitest';
import { apiClient, type LeadDTO, type WhatsAppAutoReplyDTO } from '$lib/api/client';
import { LeadsStore } from './leads.svelte';

const sampleLead: LeadDTO = {
	id: 'lead-1',
	workspaceId: 'ws-1',
	source: 'meta_lead_form',
	fullName: 'Ada Lovelace',
	email: 'ada@example.com',
	phone: '+15551234567',
	status: 'new',
	notes: '',
	createdAt: '2026-12-04T10:00:00Z',
	updatedAt: '2026-12-04T10:00:00Z'
};

describe('LeadsStore', () => {
	let store: LeadsStore;

	beforeEach(() => {
		store = new LeadsStore();
		vi.restoreAllMocks();
	});

	it('loads leads and computes derived pipeline counts', async () => {
		vi.spyOn(apiClient, 'listLeads').mockResolvedValue([
			sampleLead,
			{ ...sampleLead, id: 'lead-2', status: 'qualified' },
			{ ...sampleLead, id: 'lead-3', status: 'converted' }
		]);

		await store.loadLeads('ws-1');
		expect(store.totalCount).toBe(3);
		expect(store.newCount).toBe(1);
		expect(store.qualifiedCount).toBe(1);
		expect(store.convertedCount).toBe(1);
	});

	it('creates a manual lead and prepends it to the list', async () => {
		vi.spyOn(apiClient, 'createLead').mockResolvedValue(sampleLead);
		const created = await store.createLead('ws-1', {
			source: 'manual',
			fullName: 'Ada Lovelace',
			email: 'ada@example.com',
			phone: '+15551234567'
		});
		expect(created?.id).toBe('lead-1');
		expect(store.leads).toHaveLength(1);
		expect(store.successMessage).toBe('Lead added to CRM.');
	});

	it('updates lead pipeline status', async () => {
		store.leads = [sampleLead];
		vi.spyOn(apiClient, 'updateLead').mockResolvedValue({ ...sampleLead, status: 'contacted' });

		const ok = await store.updateStatus('ws-1', 'lead-1', 'contacted');
		expect(ok).toBe(true);
		expect(store.leads[0].status).toBe('contacted');
	});

	it('sends WhatsApp message and updates selected detail timeline', async () => {
		store.selectedDetail = { lead: sampleLead, activities: [] };
		vi.spyOn(apiClient, 'sendLeadWhatsApp').mockResolvedValue({
			id: 'act-1',
			leadId: 'lead-1',
			activityType: 'whatsapp_outbound',
			description: 'Hello Ada!',
			createdAt: '2026-12-04T10:05:00Z'
		});

		const act = await store.sendWhatsApp('ws-1', 'lead-1', 'Hello Ada!');
		expect(act?.activityType).toBe('whatsapp_outbound');
		expect(store.selectedDetail?.activities).toHaveLength(1);
	});

	it('saves WhatsApp auto-reply configuration', async () => {
		const cfg: WhatsAppAutoReplyDTO = {
			workspaceId: 'ws-1',
			isEnabled: true,
			triggerSource: 'meta_lead_form',
			greetingTemplate: 'Hi {{name}}!',
			notifyPhone: '+15550001111'
		};
		vi.spyOn(apiClient, 'upsertWhatsAppAutoReply').mockResolvedValue(cfg);

		const ok = await store.saveAutoReply('ws-1', {
			isEnabled: true,
			triggerSource: 'meta_lead_form',
			greetingTemplate: 'Hi {{name}}!',
			notifyPhone: '+15550001111'
		});
		expect(ok).toBe(true);
		expect(store.autoReply?.isEnabled).toBe(true);
	});

	it('exports CSV via API client', async () => {
		vi.spyOn(apiClient, 'exportLeadsCsv').mockResolvedValue('ID,Full Name\nlead-1,Ada Lovelace\n');
		const csv = await store.exportCsv('ws-1');
		expect(csv).toContain('Ada Lovelace');
	});
});
