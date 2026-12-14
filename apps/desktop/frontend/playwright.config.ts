import { defineConfig } from '@playwright/test';

// AGENTS.md §12.2.7: click-through tests against the GUI-less server-mode
// build (`wails3 task build:server DEV=true`). The tests start the app
// themselves, so they can restart it; they use the installed Edge, so no
// browser is downloaded.
export default defineConfig({
  testDir: 'e2e',
  timeout: 180_000,
  expect: { timeout: 15_000 },
  workers: 1,
  forbidOnly: !!process.env['CI'],
  reporter: process.env['CI'] ? [['github'], ['list']] : 'list',
  use: {
    channel: process.env['PKS_E2E_BROWSER'] ?? 'msedge',
    viewport: { width: 1366, height: 768 },
    trace: 'retain-on-failure',
  },
});
