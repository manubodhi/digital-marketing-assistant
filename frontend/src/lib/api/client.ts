import type { components } from './types';

export type UserDTO = components['schemas']['UserDTO'];
export type AuthData = components['schemas']['AuthData'];
export type LoginData = components['schemas']['LoginData'];
export type WorkspaceSummary = components['schemas']['WorkspaceSummary'];
export type RegisterRequest = components['schemas']['RegisterRequest'];
export type LoginRequest = components['schemas']['LoginRequest'];
export type ForgotPasswordRequest = components['schemas']['ForgotPasswordRequest'];
export type ResetPasswordRequest = components['schemas']['ResetPasswordRequest'];
export type VerifyEmailRequest = components['schemas']['VerifyEmailRequest'];
export type TwoFactorStatusData = components['schemas']['TwoFactorStatusData'];
export type TwoFactorSetupData = components['schemas']['TwoFactorSetupData'];
export type TwoFactorBackupCodesData = components['schemas']['TwoFactorBackupCodesData'];
export type TwoFactorLoginRequest = components['schemas']['TwoFactorLoginRequest'];
export type TwoFactorCodeRequest = components['schemas']['TwoFactorCodeRequest'];
export type TwoFactorDisableRequest = components['schemas']['TwoFactorDisableRequest'];
export type OAuthProviderDescriptor = components['schemas']['OAuthProviderDescriptor'];
export type OAuthStartRequest = components['schemas']['OAuthStartRequest'];
export type OAuthStartData = components['schemas']['OAuthStartData'];
export type OAuthCallbackRequest = components['schemas']['OAuthCallbackRequest'];
export type OAuthCallbackData = components['schemas']['OAuthCallbackData'];
export type UserIdentityDTO = components['schemas']['UserIdentityDTO'];
export type UserIdentitiesData = components['schemas']['UserIdentitiesData'];
export type CreateWorkspaceRequest = components['schemas']['CreateWorkspaceRequest'];
export type WorkspaceMemberDTO = components['schemas']['WorkspaceMemberDTO'];
export type WorkspaceInvitationDTO = components['schemas']['WorkspaceInvitationDTO'];
export type CreateInvitationRequest = components['schemas']['CreateInvitationRequest'];
export type UpdateMemberRoleRequest = components['schemas']['UpdateMemberRoleRequest'];
export type AcceptInvitationRequest = components['schemas']['AcceptInvitationRequest'];
export type BrandKitDTO = components['schemas']['BrandKitDTO'];
export type BrandKitColors = components['schemas']['BrandKitColors'];
export type BrandKitFonts = components['schemas']['BrandKitFonts'];
export type UpsertBrandKitRequest = components['schemas']['UpsertBrandKitRequest'];
export type BrandKitLogoData = components['schemas']['BrandKitLogoData'];
export type CopyVariantDTO = components['schemas']['CopyVariantDTO'];
export type GenerateCreativeRequest = components['schemas']['GenerateCreativeRequest'];
export type CreativeDTO = components['schemas']['CreativeDTO'];
export type WorkspaceAIConfigDTO = components['schemas']['WorkspaceAIConfigDTO'];
export type UpsertWorkspaceAIConfigRequest = components['schemas']['UpsertWorkspaceAIConfigRequest'];
export type SocialAccountDTO = components['schemas']['SocialAccountDTO'];
export type ConnectAccountRequest = components['schemas']['ConnectAccountRequest'];
export type RefreshAccountRequest = components['schemas']['RefreshAccountRequest'];
export type ScheduledPostDTO = components['schemas']['ScheduledPostDTO'];
export type SchedulePostRequest = components['schemas']['SchedulePostRequest'];
export type LeadDTO = components['schemas']['LeadDTO'];
export type LeadActivityDTO = components['schemas']['LeadActivityDTO'];
export type LeadDetailDTO = components['schemas']['LeadDetailDTO'];
export type WhatsAppAutoReplyDTO = components['schemas']['WhatsAppAutoReplyDTO'];
export type CreateLeadRequest = components['schemas']['CreateLeadRequest'];
export type UpdateLeadRequest = components['schemas']['UpdateLeadRequest'];
export type SendWhatsAppRequest = components['schemas']['SendWhatsAppRequest'];
export type UpsertWhatsAppAutoReplyRequest = components['schemas']['UpsertWhatsAppAutoReplyRequest'];
export type SEOKeywordDTO = components['schemas']['SEOKeywordDTO'];
export type SEOChecklistItemDTO = components['schemas']['SEOChecklistItemDTO'];
export type SEOArticleDTO = components['schemas']['SEOArticleDTO'];
export type ScoutKeywordsRequest = components['schemas']['ScoutKeywordsRequest'];
export type GenerateSEOArticleRequest = components['schemas']['GenerateSEOArticleRequest'];
export type UpdateSEOArticleRequest = components['schemas']['UpdateSEOArticleRequest'];
export type OverviewKPIsDTO = components['schemas']['OverviewKPIsDTO'];
export type DailyMetricDTO = components['schemas']['DailyMetricDTO'];
export type ChannelBreakdownDTO = components['schemas']['ChannelBreakdownDTO'];
export type AIRecommendationDTO = components['schemas']['AIRecommendationDTO'];
export type AnalyticsOverviewDTO = components['schemas']['AnalyticsOverviewDTO'];
export type UpdateScheduleRequest = components['schemas']['UpdateScheduleRequest'];
export type CampaignTargetingDTO = components['schemas']['CampaignTargetingDTO'];
export type CampaignDTO = components['schemas']['CampaignDTO'];
export type CreateCampaignRequest = components['schemas']['CreateCampaignRequest'];
export type MessageData = components['schemas']['MessageResponse']['data'];

interface APIEnvelope<T> {
	success: boolean;
	data?: T;
	error?: {
		code: string;
		message: string;
	};
}

export class APIClient {
	private baseUrl: string;
	private token: string | null = null;
	private lastAuthData: AuthData | null = null;
	private workspaceId: string | null = null;
	private refreshPromise: Promise<AuthData | null> | null = null;
	private onSessionRefreshed?: (data: AuthData) => void;
	private onSessionExpired?: () => void;

	constructor(baseUrl = 'http://localhost:8080/api/v1') {
		this.baseUrl = baseUrl;
	}

	getToken(): string | null {
		return this.token;
	}

	setToken(token: string | null) {
		this.token = token;
		if (!token || (this.lastAuthData && this.lastAuthData.accessToken !== token)) {
			this.lastAuthData = null;
		}
	}

	syncExternalSession(data: AuthData) {
		this.token = data.accessToken;
		this.lastAuthData = data;
	}

	setWorkspaceId(workspaceId: string | null) {
		this.workspaceId = workspaceId;
	}

	setSessionHandlers(
		onRefreshed: (data: AuthData) => void,
		onExpired: () => void
	) {
		this.onSessionRefreshed = onRefreshed;
		this.onSessionExpired = onExpired;
	}

	private async request<T>(
		endpoint: string,
		options: RequestInit = {},
		allowRetry = true
	): Promise<T> {
		const headers: Record<string, string> = {
			...(options.body instanceof FormData ? {} : { 'Content-Type': 'application/json' }),
			...(options.headers as Record<string, string>)
		};

		if (this.token) {
			headers['Authorization'] = `Bearer ${this.token}`;
		}

		if (this.workspaceId && !headers['X-Workspace-ID']) {
			headers['X-Workspace-ID'] = this.workspaceId;
		}

		const tokenAt401 = this.token;

		const res = await fetch(`${this.baseUrl}${endpoint}`, {
			...options,
			credentials: 'include',
			headers
		});

		const isAuthPublicEndpoint =
			endpoint === '/auth/login' ||
			endpoint === '/auth/2fa/login' ||
			endpoint === '/auth/register' ||
			endpoint === '/auth/refresh' ||
			endpoint === '/auth/logout' ||
			endpoint === '/auth/forgot-password' ||
			endpoint === '/auth/reset-password' ||
			endpoint === '/auth/verify-email' ||
			endpoint === '/auth/oauth/providers' ||
			(endpoint.startsWith('/auth/oauth/') && endpoint.endsWith('/callback'));

		if (
			res.status === 401 &&
			allowRetry &&
			!isAuthPublicEndpoint &&
			(tokenAt401 !== null || !endpoint.startsWith('/auth/oauth/'))
		) {
			const refreshed = await this.tryRefreshOnce(tokenAt401);
			if (refreshed) {
				return this.request<T>(endpoint, options, false);
			}
			this.onSessionExpired?.();
		}

		let json: APIEnvelope<T> | null = null;
		const contentType = res.headers.get('content-type') ?? '';
		if (contentType.includes('application/json')) {
			try {
				json = (await res.json()) as APIEnvelope<T>;
			} catch {
				json = null;
			}
		}

		if (!res.ok || !json || !json.success || json.data === undefined) {
			throw new Error(json?.error?.message || `Request failed with status ${res.status}`);
		}

		return json.data;
	}

	async tryRefreshOnce(expectedOldToken?: string | null): Promise<AuthData | null> {
		if (this.refreshPromise) {
			return this.refreshPromise;
		}

		const baselineToken = expectedOldToken !== undefined ? expectedOldToken : this.token;

		const executeRefresh = async (): Promise<AuthData | null> => {
			// Post-lock check: another tab may have already rotated the token & synced via BroadcastChannel
			if (
				this.token &&
				this.token !== baselineToken &&
				this.lastAuthData?.accessToken === this.token
			) {
				return this.lastAuthData;
			}

			try {
				const data = await this.request<AuthData>(
					'/auth/refresh',
					{ method: 'POST' },
					false
				);
				this.token = data.accessToken;
				this.lastAuthData = data;
				this.onSessionRefreshed?.(data);
				return data;
			} catch {
				this.token = null;
				this.lastAuthData = null;
				return null;
			}
		};

		this.refreshPromise = (async () => {
			try {
				if (typeof navigator !== 'undefined' && navigator.locks) {
					return await navigator.locks.request('dma_auth_refresh', executeRefresh);
				}
				return await executeRefresh();
			} finally {
				this.refreshPromise = null;
			}
		})();

		return this.refreshPromise;
	}

	async register(email: string, password: string, fullName: string): Promise<AuthData> {
		const body: RegisterRequest = { email, password, fullName };
		return this.request<AuthData>('/auth/register', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async login(email: string, password: string): Promise<LoginData> {
		const body: LoginRequest = { email, password };
		return this.request<LoginData>('/auth/login', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async verifyTwoFactorLogin(challengeToken: string, code: string): Promise<AuthData> {
		const body: TwoFactorLoginRequest = { challengeToken, code };
		return this.request<AuthData>('/auth/2fa/login', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async getTwoFactorStatus(): Promise<TwoFactorStatusData> {
		return this.request<TwoFactorStatusData>('/auth/2fa/status');
	}

	async setupTwoFactor(): Promise<TwoFactorSetupData> {
		return this.request<TwoFactorSetupData>('/auth/2fa/setup', {
			method: 'POST'
		});
	}

	async enableTwoFactor(code: string): Promise<TwoFactorBackupCodesData> {
		const body: TwoFactorCodeRequest = { code };
		return this.request<TwoFactorBackupCodesData>('/auth/2fa/enable', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async disableTwoFactor(password: string, code: string): Promise<MessageData> {
		const body: TwoFactorDisableRequest = { password, code };
		return this.request<MessageData>('/auth/2fa/disable', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async regenerateBackupCodes(code: string): Promise<TwoFactorBackupCodesData> {
		const body: TwoFactorCodeRequest = { code };
		return this.request<TwoFactorBackupCodesData>('/auth/2fa/backup-codes/regenerate', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async listOAuthProviders(): Promise<OAuthProviderDescriptor[]> {
		return this.request<OAuthProviderDescriptor[]>('/auth/oauth/providers');
	}

	async startOAuth(
		provider: 'google' | 'facebook',
		intent: 'login' | 'link' = 'login',
		redirect?: string
	): Promise<OAuthStartData> {
		const body: OAuthStartRequest = redirect ? { intent, redirect } : { intent };
		return this.request<OAuthStartData>(`/auth/oauth/${provider}/start`, {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async completeOAuthCallback(
		provider: string,
		code: string,
		state: string
	): Promise<OAuthCallbackData> {
		const body: OAuthCallbackRequest = { code, state };
		return this.request<OAuthCallbackData>(`/auth/oauth/${provider}/callback`, {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async listIdentities(): Promise<UserIdentitiesData> {
		return this.request<UserIdentitiesData>('/auth/identities');
	}

	async unlinkIdentity(provider: 'google' | 'facebook'): Promise<MessageData> {
		return this.request<MessageData>(`/auth/identities/${provider}`, {
			method: 'DELETE'
		});
	}

	async refresh(): Promise<AuthData> {
		return this.request<AuthData>('/auth/refresh', { method: 'POST' }, false);
	}

	async logout(): Promise<MessageData> {
		return this.request<MessageData>('/auth/logout', { method: 'POST' }, false);
	}

	async forgotPassword(email: string): Promise<MessageData> {
		const body: ForgotPasswordRequest = { email };
		return this.request<MessageData>('/auth/forgot-password', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async resetPassword(token: string, newPassword: string): Promise<MessageData> {
		const body: ResetPasswordRequest = { token, newPassword };
		return this.request<MessageData>('/auth/reset-password', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async verifyEmail(token: string): Promise<MessageData> {
		const body: VerifyEmailRequest = { token };
		return this.request<MessageData>('/auth/verify-email', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async resendVerification(): Promise<MessageData> {
		return this.request<MessageData>('/auth/resend-verification', {
			method: 'POST'
		});
	}

	async listWorkspaces(): Promise<WorkspaceSummary[]> {
		return this.request<WorkspaceSummary[]>('/workspaces');
	}

	async createWorkspace(name: string, slug?: string): Promise<WorkspaceSummary> {
		const body: CreateWorkspaceRequest = slug ? { name, slug } : { name };
		return this.request<WorkspaceSummary>('/workspaces', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async listMembers(workspaceId: string): Promise<WorkspaceMemberDTO[]> {
		return this.request<WorkspaceMemberDTO[]>(`/workspaces/${workspaceId}/members`, {
			headers: { 'X-Workspace-ID': workspaceId }
		});
	}

	async updateMemberRole(
		workspaceId: string,
		memberId: string,
		role: UpdateMemberRoleRequest['role']
	): Promise<WorkspaceMemberDTO> {
		const body: UpdateMemberRoleRequest = { role };
		return this.request<WorkspaceMemberDTO>(`/workspaces/${workspaceId}/members/${memberId}/role`, {
			method: 'PUT',
			headers: { 'X-Workspace-ID': workspaceId },
			body: JSON.stringify(body)
		});
	}

	async removeMember(workspaceId: string, memberId: string): Promise<MessageData> {
		return this.request<MessageData>(`/workspaces/${workspaceId}/members/${memberId}`, {
			method: 'DELETE',
			headers: { 'X-Workspace-ID': workspaceId }
		});
	}

	async listInvitations(workspaceId: string): Promise<WorkspaceInvitationDTO[]> {
		return this.request<WorkspaceInvitationDTO[]>(`/workspaces/${workspaceId}/invitations`, {
			headers: { 'X-Workspace-ID': workspaceId }
		});
	}

	async createInvitation(
		workspaceId: string,
		email: string,
		role: CreateInvitationRequest['role']
	): Promise<WorkspaceInvitationDTO> {
		const body: CreateInvitationRequest = { email, role };
		return this.request<WorkspaceInvitationDTO>(`/workspaces/${workspaceId}/invitations`, {
			method: 'POST',
			headers: { 'X-Workspace-ID': workspaceId },
			body: JSON.stringify(body)
		});
	}

	async revokeInvitation(workspaceId: string, invitationId: string): Promise<MessageData> {
		return this.request<MessageData>(`/workspaces/${workspaceId}/invitations/${invitationId}`, {
			method: 'DELETE',
			headers: { 'X-Workspace-ID': workspaceId }
		});
	}

	async acceptInvitation(token: string): Promise<WorkspaceSummary> {
		const body: AcceptInvitationRequest = { token };
		return this.request<WorkspaceSummary>('/workspaces/invitations/accept', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async getBrandKit(workspaceId: string): Promise<BrandKitDTO> {
		return this.request<BrandKitDTO>(`/workspaces/${encodeURIComponent(workspaceId)}/brand-kit`, {
			headers: {
				'X-Workspace-ID': workspaceId
			}
		});
	}

	async upsertBrandKit(workspaceId: string, body: UpsertBrandKitRequest): Promise<BrandKitDTO> {
		return this.request<BrandKitDTO>(`/workspaces/${encodeURIComponent(workspaceId)}/brand-kit`, {
			method: 'PUT',
			headers: {
				'X-Workspace-ID': workspaceId
			},
			body: JSON.stringify(body)
		});
	}

	async uploadBrandKitLogo(workspaceId: string, file: File): Promise<BrandKitLogoData> {
		const formData = new FormData();
		formData.append('logo', file);
		return this.request<BrandKitLogoData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/brand-kit/logo`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: formData
			}
		);
	}

	async listCreatives(workspaceId: string, limit = 24, offset = 0): Promise<CreativeDTO[]> {
		return this.request<CreativeDTO[]>(
			`/workspaces/${encodeURIComponent(workspaceId)}/creatives?limit=${limit}&offset=${offset}`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async generateCreative(workspaceId: string, body: GenerateCreativeRequest): Promise<CreativeDTO> {
		return this.request<CreativeDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/creatives/generate`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async getCreative(workspaceId: string, creativeId: string): Promise<CreativeDTO> {
		return this.request<CreativeDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/creatives/${encodeURIComponent(creativeId)}`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async deleteCreative(workspaceId: string, creativeId: string): Promise<MessageData> {
		return this.request<MessageData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/creatives/${encodeURIComponent(creativeId)}`,
			{
				method: 'DELETE',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async getWorkspaceAIConfig(workspaceId: string): Promise<WorkspaceAIConfigDTO> {
		return this.request<WorkspaceAIConfigDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/ai-config`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async upsertWorkspaceAIConfig(
		workspaceId: string,
		body: UpsertWorkspaceAIConfigRequest
	): Promise<WorkspaceAIConfigDTO> {
		return this.request<WorkspaceAIConfigDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/ai-config`,
			{
				method: 'PUT',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async deleteWorkspaceAIConfig(workspaceId: string): Promise<MessageData> {
		return this.request<MessageData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/ai-config`,
			{
				method: 'DELETE',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async listConnections(workspaceId: string): Promise<SocialAccountDTO[]> {
		return this.request<SocialAccountDTO[]>(
			`/workspaces/${encodeURIComponent(workspaceId)}/connections`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async connectAccount(
		workspaceId: string,
		body: ConnectAccountRequest
	): Promise<SocialAccountDTO> {
		return this.request<SocialAccountDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/connections`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async refreshConnection(
		workspaceId: string,
		connectionId: string,
		body: RefreshAccountRequest
	): Promise<SocialAccountDTO> {
		return this.request<SocialAccountDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/connections/${encodeURIComponent(connectionId)}/refresh`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async disconnectAccount(workspaceId: string, connectionId: string): Promise<MessageData> {
		return this.request<MessageData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/connections/${encodeURIComponent(connectionId)}`,
			{
				method: 'DELETE',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async listScheduledPosts(workspaceId: string): Promise<ScheduledPostDTO[]> {
		return this.request<ScheduledPostDTO[]>(
			`/workspaces/${encodeURIComponent(workspaceId)}/scheduled-posts`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async schedulePost(workspaceId: string, body: SchedulePostRequest): Promise<ScheduledPostDTO> {
		return this.request<ScheduledPostDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/scheduled-posts`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async updateScheduledPost(
		workspaceId: string,
		postId: string,
		body: UpdateScheduleRequest
	): Promise<ScheduledPostDTO> {
		return this.request<ScheduledPostDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/scheduled-posts/${encodeURIComponent(postId)}`,
			{
				method: 'PATCH',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async publishScheduledPostNow(workspaceId: string, postId: string): Promise<ScheduledPostDTO> {
		return this.request<ScheduledPostDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/scheduled-posts/${encodeURIComponent(postId)}/publish-now`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async deleteScheduledPost(workspaceId: string, postId: string): Promise<MessageData> {
		return this.request<MessageData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/scheduled-posts/${encodeURIComponent(postId)}`,
			{
				method: 'DELETE',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async listCampaigns(workspaceId: string): Promise<CampaignDTO[]> {
		return this.request<CampaignDTO[]>(
			`/workspaces/${encodeURIComponent(workspaceId)}/campaigns`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async createCampaign(workspaceId: string, body: CreateCampaignRequest): Promise<CampaignDTO> {
		return this.request<CampaignDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/campaigns`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async launchCampaign(workspaceId: string, campaignId: string): Promise<CampaignDTO> {
		return this.request<CampaignDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/campaigns/${encodeURIComponent(campaignId)}/launch`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async pauseCampaign(workspaceId: string, campaignId: string): Promise<CampaignDTO> {
		return this.request<CampaignDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/campaigns/${encodeURIComponent(campaignId)}/pause`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async resumeCampaign(workspaceId: string, campaignId: string): Promise<CampaignDTO> {
		return this.request<CampaignDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/campaigns/${encodeURIComponent(campaignId)}/resume`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async deleteCampaign(workspaceId: string, campaignId: string): Promise<MessageData> {
		return this.request<MessageData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/campaigns/${encodeURIComponent(campaignId)}`,
			{
				method: 'DELETE',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async listLeads(
		workspaceId: string,
		filters?: { status?: string; source?: string; search?: string }
	): Promise<LeadDTO[]> {
		const params = new URLSearchParams();
		if (filters?.status) params.set('status', filters.status);
		if (filters?.source) params.set('source', filters.source);
		if (filters?.search) params.set('search', filters.search);
		const qs = params.toString();
		return this.request<LeadDTO[]>(
			`/workspaces/${encodeURIComponent(workspaceId)}/leads${qs ? `?${qs}` : ''}`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async getLeadDetail(workspaceId: string, leadId: string): Promise<LeadDetailDTO> {
		return this.request<LeadDetailDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/leads/${encodeURIComponent(leadId)}`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async createLead(workspaceId: string, body: CreateLeadRequest): Promise<LeadDTO> {
		return this.request<LeadDTO>(`/workspaces/${encodeURIComponent(workspaceId)}/leads`, {
			method: 'POST',
			headers: {
				'X-Workspace-ID': workspaceId
			},
			body: JSON.stringify(body)
		});
	}

	async updateLead(
		workspaceId: string,
		leadId: string,
		body: UpdateLeadRequest
	): Promise<LeadDTO> {
		return this.request<LeadDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/leads/${encodeURIComponent(leadId)}`,
			{
				method: 'PATCH',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async deleteLead(workspaceId: string, leadId: string): Promise<MessageData> {
		return this.request<MessageData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/leads/${encodeURIComponent(leadId)}`,
			{
				method: 'DELETE',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async sendLeadWhatsApp(
		workspaceId: string,
		leadId: string,
		body: SendWhatsAppRequest
	): Promise<LeadActivityDTO> {
		return this.request<LeadActivityDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/leads/${encodeURIComponent(leadId)}/whatsapp`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async exportLeadsCsv(
		workspaceId: string,
		filters?: { status?: string; source?: string; search?: string }
	): Promise<string> {
		const params = new URLSearchParams();
		if (filters?.status) params.set('status', filters.status);
		if (filters?.source) params.set('source', filters.source);
		if (filters?.search) params.set('search', filters.search);
		const qs = params.toString();
		const headers: Record<string, string> = {
			'X-Workspace-ID': workspaceId
		};
		if (this.token) {
			headers['Authorization'] = `Bearer ${this.token}`;
		}
		const res = await fetch(
			`${this.baseUrl}/workspaces/${encodeURIComponent(workspaceId)}/leads/export${qs ? `?${qs}` : ''}`,
			{
				headers,
				credentials: 'include'
			}
		);
		if (!res.ok) {
			throw new Error(`Failed to export leads (${res.status})`);
		}
		return res.text();
	}

	async getWhatsAppAutoReply(workspaceId: string): Promise<WhatsAppAutoReplyDTO> {
		return this.request<WhatsAppAutoReplyDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/whatsapp/auto-reply`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async upsertWhatsAppAutoReply(
		workspaceId: string,
		body: UpsertWhatsAppAutoReplyRequest
	): Promise<WhatsAppAutoReplyDTO> {
		return this.request<WhatsAppAutoReplyDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/whatsapp/auto-reply`,
			{
				method: 'PUT',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async listSEOKeywords(workspaceId: string): Promise<SEOKeywordDTO[]> {
		return this.request<SEOKeywordDTO[]>(
			`/workspaces/${encodeURIComponent(workspaceId)}/seo/keywords`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async scoutSEOKeywords(
		workspaceId: string,
		body: ScoutKeywordsRequest
	): Promise<SEOKeywordDTO[]> {
		return this.request<SEOKeywordDTO[]>(
			`/workspaces/${encodeURIComponent(workspaceId)}/seo/keywords/scout`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async deleteSEOKeyword(workspaceId: string, keywordId: string): Promise<MessageData> {
		return this.request<MessageData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/seo/keywords/${encodeURIComponent(keywordId)}`,
			{
				method: 'DELETE',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async listSEOArticles(workspaceId: string): Promise<SEOArticleDTO[]> {
		return this.request<SEOArticleDTO[]>(
			`/workspaces/${encodeURIComponent(workspaceId)}/seo/articles`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async generateSEOArticle(
		workspaceId: string,
		body: GenerateSEOArticleRequest
	): Promise<SEOArticleDTO> {
		return this.request<SEOArticleDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/seo/articles/generate`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async updateSEOArticle(
		workspaceId: string,
		articleId: string,
		body: UpdateSEOArticleRequest
	): Promise<SEOArticleDTO> {
		return this.request<SEOArticleDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/seo/articles/${encodeURIComponent(articleId)}`,
			{
				method: 'PUT',
				headers: {
					'X-Workspace-ID': workspaceId
				},
				body: JSON.stringify(body)
			}
		);
	}

	async deleteSEOArticle(workspaceId: string, articleId: string): Promise<MessageData> {
		return this.request<MessageData>(
			`/workspaces/${encodeURIComponent(workspaceId)}/seo/articles/${encodeURIComponent(articleId)}`,
			{
				method: 'DELETE',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async getAnalyticsOverview(
		workspaceId: string,
		days = 30,
		channel?: string
	): Promise<AnalyticsOverviewDTO> {
		const params = new URLSearchParams({ days: String(days) });
		if (channel) params.set('channel', channel);
		return this.request<AnalyticsOverviewDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/analytics/overview?${params.toString()}`,
			{
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async syncAnalytics(workspaceId: string): Promise<{ recommendationsCreated: number }> {
		return this.request<{ recommendationsCreated: number }>(
			`/workspaces/${encodeURIComponent(workspaceId)}/analytics/sync`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async approveRecommendation(
		workspaceId: string,
		recommendationId: string
	): Promise<AIRecommendationDTO> {
		return this.request<AIRecommendationDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/analytics/recommendations/${encodeURIComponent(recommendationId)}/approve`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async dismissRecommendation(
		workspaceId: string,
		recommendationId: string
	): Promise<AIRecommendationDTO> {
		return this.request<AIRecommendationDTO>(
			`/workspaces/${encodeURIComponent(workspaceId)}/analytics/recommendations/${encodeURIComponent(recommendationId)}/dismiss`,
			{
				method: 'POST',
				headers: {
					'X-Workspace-ID': workspaceId
				}
			}
		);
	}

	async exportAnalyticsCsv(
		workspaceId: string,
		days = 30,
		channel?: string
	): Promise<string> {
		const params = new URLSearchParams({ days: String(days) });
		if (channel) params.set('channel', channel);
		const headers: Record<string, string> = {
			'X-Workspace-ID': workspaceId
		};
		if (this.token) {
			headers['Authorization'] = `Bearer ${this.token}`;
		}
		const res = await fetch(
			`${this.baseUrl}/workspaces/${encodeURIComponent(workspaceId)}/analytics/export?${params.toString()}`,
			{
				headers,
				credentials: 'include'
			}
		);
		if (!res.ok) {
			throw new Error(`Failed to export analytics (${res.status})`);
		}
		return res.text();
	}
}

export const apiClient = new APIClient();
