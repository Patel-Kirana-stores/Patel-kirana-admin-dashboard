import { describe, expect, it, vi } from 'vitest';

const me = vi.fn();
vi.mock('../api/app', () => ({ me }));
const { me: store } = await import('./me.svelte');

describe('me store', () => {
  it('loads the signed-in person and keeps the last good value on failure', async () => {
    me.mockResolvedValueOnce({ ok: true, value: { name: 'Owner', role: 'owner' } });
    await store.load();
    expect(store.isOwner).toBe(true);
    me.mockResolvedValueOnce({ ok: false, code: 'internal', fields: {}, importError: null });
    await store.load();
    expect(store.name).toBe('Owner');
  });
});
