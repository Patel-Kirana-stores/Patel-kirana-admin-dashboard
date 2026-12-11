import { afterEach, describe, expect, it, vi } from 'vitest';

const info = vi.fn();
vi.mock('../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services', () => ({
  App: { Info: info },
}));

const { appInfo } = await import('./app');

afterEach(() => {
  info.mockReset();
});

describe('appInfo', () => {
  it('returns the info from Go', async () => {
    info.mockResolvedValue({ version: '0.1.0', pendingUploads: 3 });
    await expect(appInfo()).resolves.toEqual({ ok: true, value: { version: '0.1.0', pendingUploads: 3 } });
  });

  it('turns a Go error into its code', async () => {
    info.mockRejectedValue(Object.assign(new Error('x'), { cause: { code: 'storage_unavailable' } }));
    await expect(appInfo()).resolves.toEqual({ ok: false, code: 'storage_unavailable' });
  });
});
