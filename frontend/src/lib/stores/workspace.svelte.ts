import { apiClient, type WorkspaceSummary } from '$lib/api/client';

export type Workspace = WorkspaceSummary;

export class WorkspaceStore {
	workspaces = $state<Workspace[]>([]);
	currentWorkspace = $state<Workspace | null>(null);
	isLoading = $state<boolean>(false);
	errorMessage = $state<string | null>(null);

	hasWorkspaces = $derived<boolean>(this.workspaces.length > 0);

	private loadPromise: Promise<void> | null = null;

	constructor() {
		// Restore active workspace from localStorage if available
		if (typeof window !== 'undefined') {
			const saved = localStorage.getItem('dma_active_workspace');
			if (saved) {
				try {
					this.currentWorkspace = JSON.parse(saved) as Workspace;
					if (this.currentWorkspace) {
						apiClient.setWorkspaceId(this.currentWorkspace.id);
					}
				} catch {
					localStorage.removeItem('dma_active_workspace');
				}
			}
		}
	}

	async loadWorkspaces(): Promise<void> {
		if (this.loadPromise) {
			return this.loadPromise;
		}

		this.isLoading = true;
		this.errorMessage = null;

		this.loadPromise = (async () => {
			try {
				const list = await apiClient.listWorkspaces();
				this.workspaces = list;

				if (this.workspaces.length === 0) {
					this.clearSelection();
					return;
				}

				// Sync or auto-select first workspace
				if (this.currentWorkspace) {
					const refreshed = list.find((w) => w.id === this.currentWorkspace?.id);
					if (refreshed) {
						this.selectWorkspace(refreshed.id);
						return;
					}
				}

				this.selectWorkspace(this.workspaces[0].id);
			} catch (err) {
				this.errorMessage = (err as Error).message;
			} finally {
				this.isLoading = false;
				this.loadPromise = null;
			}
		})();

		return this.loadPromise;
	}

	selectWorkspace(id: string): boolean {
		const found = this.workspaces.find((w) => w.id === id);
		if (found) {
			this.currentWorkspace = found;
			apiClient.setWorkspaceId(found.id);
			if (typeof window !== 'undefined') {
				localStorage.setItem('dma_active_workspace', JSON.stringify(found));
			}
			return true;
		}
		return false;
	}

	async createWorkspace(name: string, slug?: string): Promise<Workspace | null> {
		this.isLoading = true;
		this.errorMessage = null;

		try {
			const ws = await apiClient.createWorkspace(name, slug);
			this.workspaces = [ws, ...this.workspaces];
			this.selectWorkspace(ws.id);
			return ws;
		} catch (err) {
			this.errorMessage = (err as Error).message;
			return null;
		} finally {
			this.isLoading = false;
		}
	}

	clearSelection(): void {
		this.currentWorkspace = null;
		apiClient.setWorkspaceId(null);
		if (typeof window !== 'undefined') {
			localStorage.removeItem('dma_active_workspace');
		}
	}

	clear(): void {
		this.workspaces = [];
		this.errorMessage = null;
		this.clearSelection();
	}
}

export const workspaceStore = new WorkspaceStore();
