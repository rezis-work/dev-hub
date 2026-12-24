import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
	testDir: './e2e',
	timeout: 45_000,
	expect: { timeout: 10_000 },
	fullyParallel: false,
	retries: 0,
	use: {
		baseURL: process.env.E2E_BASE_URL || 'http://127.0.0.1:5173',
		trace: 'on-first-retry'
	},
	projects: [
		{
			name: 'chromium',
			use: { ...devices['Desktop Chrome'] }
		}
	]
});
