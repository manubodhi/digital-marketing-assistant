import { describe, it, expect, beforeEach } from 'vitest';
import { ThemeStore } from './theme.svelte';

describe('ThemeStore (Svelte 5 Runes)', () => {
	let store: ThemeStore;

	beforeEach(() => {
		store = new ThemeStore();
	});

	it('should default to dark mode', () => {
		expect(store.mode).toBe('dark');
		expect(store.isDark).toBe(true);
	});

	it('should toggle between dark and light modes', () => {
		store.toggle();
		expect(store.mode).toBe('light');
		expect(store.isDark).toBe(false);

		store.toggle();
		expect(store.mode).toBe('dark');
		expect(store.isDark).toBe(true);
	});

	it('should allow explicitly setting theme mode', () => {
		store.setMode('light');
		expect(store.mode).toBe('light');
		expect(store.isDark).toBe(false);

		store.setMode('dark');
		expect(store.mode).toBe('dark');
		expect(store.isDark).toBe(true);
	});
});
