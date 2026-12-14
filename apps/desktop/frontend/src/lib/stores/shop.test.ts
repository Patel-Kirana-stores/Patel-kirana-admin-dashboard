import { describe, expect, it, vi } from 'vitest';

const appInfo = vi.fn();
vi.mock('../api/app', () => ({ appInfo }));
const { shop } = await import('./shop.svelte');

describe('shop store', () => {
  it('loads the version and pending uploads, and reports a failure', async () => {
    appInfo.mockResolvedValueOnce({ ok: true, value: { version: '0.2.0', pendingUploads: 4 } });
    await shop.load();
    expect(shop.pendingUploads).toBe(4);
    expect(shop.failure).toBeNull();
    appInfo.mockResolvedValueOnce({ ok: false, code: 'storage_unavailable', fields: {}, importError: null });
    await shop.load();
    expect(shop.failure).toBe('storage_unavailable');
    expect(shop.version).toBe('0.2.0');
  });
});
