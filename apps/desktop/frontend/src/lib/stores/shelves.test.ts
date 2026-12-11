import { describe, expect, it, vi } from 'vitest';
import { fail } from '../test/fixtures';

const api = { shelves: vi.fn() };
vi.mock('../api/catalog', () => api);

const { shelves } = await import('./shelves.svelte');

describe('shelves', () => {
  it('loads once, and tries again after a failure', async () => {
    api.shelves.mockResolvedValueOnce(fail('internal'));
    await shelves.load();
    expect(shelves.items).toEqual([]);
    api.shelves.mockResolvedValue({ ok: true, value: [{ key: 'other', label: 'Other', subs: [] }] });
    await shelves.load();
    await shelves.load();
    expect(shelves.items.map((s) => s.key)).toEqual(['other']);
    expect(api.shelves).toHaveBeenCalledTimes(2);
  });
});
