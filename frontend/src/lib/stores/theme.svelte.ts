export type ThemeMode = 'dark' | 'light';

const STORAGE_KEY = 'dma_theme';

export class ThemeStore {
	mode = $state<ThemeMode>('dark');

	isDark = $derived<boolean>(this.mode === 'dark');

	constructor() {
		if (typeof window !== 'undefined') {
			const saved = localStorage.getItem(STORAGE_KEY);
			if (saved === 'light' || saved === 'dark') {
				this.mode = saved;
			}
			this.applyToDOM();
		}
	}

	setMode(mode: ThemeMode): void {
		this.mode = mode;
		if (typeof window !== 'undefined') {
			localStorage.setItem(STORAGE_KEY, mode);
			this.applyToDOM();
		}
	}

	toggle(): void {
		this.setMode(this.mode === 'dark' ? 'light' : 'dark');
	}

	private applyToDOM(): void {
		if (typeof document === 'undefined') return;
		const root = document.documentElement;
		if (this.mode === 'dark') {
			root.classList.add('dark');
		} else {
			root.classList.remove('dark');
		}
	}
}

export const themeStore = new ThemeStore();
