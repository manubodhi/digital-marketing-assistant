import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { chromium, defineConfig } from '@playwright/test';

function resolveChromiumExecutable(): string | undefined {
	const defaultPath = chromium.executablePath();
	if (fs.existsSync(defaultPath)) {
		return defaultPath;
	}

	const cacheDir = path.join(os.homedir(), 'Library', 'Caches', 'ms-playwright');
	if (fs.existsSync(cacheDir)) {
		const dirs = fs.readdirSync(cacheDir).filter((d) => d.startsWith('chromium-'));
		for (const dir of dirs) {
			const candidate = path.join(
				cacheDir,
				dir,
				'chrome-mac-arm64',
				'Google Chrome for Testing.app',
				'Contents',
				'MacOS',
				'Google Chrome for Testing'
			);
			if (fs.existsSync(candidate)) {
				return candidate;
			}
		}
	}

	return undefined;
}

const executablePath = resolveChromiumExecutable();

export default defineConfig({
	testDir: './tests/e2e',
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 2 : 0,
	workers: process.env.CI ? 1 : undefined,
	reporter: 'list',
	use: {
		baseURL: 'http://127.0.0.1:4173',
		trace: 'on-first-retry',
		launchOptions: executablePath ? { executablePath } : undefined
	},
	webServer: {
		command: 'npm run build && npm run preview -- --host 127.0.0.1 --port 4173',
		url: 'http://127.0.0.1:4173',
		reuseExistingServer: !process.env.CI,
		timeout: 120_000
	}
});
