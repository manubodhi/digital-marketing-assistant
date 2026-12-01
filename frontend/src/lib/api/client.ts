import type { components } from './types';

export type UserDTO = components['schemas']['UserDTO'];
export type AuthData = components['schemas']['AuthData'];
export type WorkspaceSummary = components['schemas']['WorkspaceSummary'];
export type RegisterRequest = components['schemas']['RegisterRequest'];
export type LoginRequest = components['schemas']['LoginRequest'];
export type CreateWorkspaceRequest = components['schemas']['CreateWorkspaceRequest'];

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
	private workspaceId: string | null = null;

	constructor(baseUrl = 'http://localhost:8080/api/v1') {
		this.baseUrl = baseUrl;
	}

	setToken(token: string | null) {
		this.token = token;
	}

	setWorkspaceId(workspaceId: string | null) {
		this.workspaceId = workspaceId;
	}

	private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
		const headers: Record<string, string> = {
			'Content-Type': 'application/json',
			...(options.headers as Record<string, string>)
		};

		if (this.token) {
			headers['Authorization'] = `Bearer ${this.token}`;
		}

		if (this.workspaceId) {
			headers['X-Workspace-ID'] = this.workspaceId;
		}

		const res = await fetch(`${this.baseUrl}${endpoint}`, {
			...options,
			headers
		});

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

	async register(email: string, password: string, fullName: string): Promise<AuthData> {
		const body: RegisterRequest = { email, password, fullName };
		return this.request<AuthData>('/auth/register', {
			method: 'POST',
			body: JSON.stringify(body)
		});
	}

	async login(email: string, password: string): Promise<AuthData> {
		const body: LoginRequest = { email, password };
		return this.request<AuthData>('/auth/login', {
			method: 'POST',
			body: JSON.stringify(body)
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
}

export const apiClient = new APIClient();
