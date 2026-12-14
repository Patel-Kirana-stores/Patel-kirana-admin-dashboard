import { describe, expect, it, vi } from 'vitest';
import { fail } from '../test/fixtures';

const api = { shelves: vi.fn(), saveCategory: vi.fn(), deleteCategory: vi.fn() };
vi.mock('../api/catalog', () => api);

const { shelves } = await import('./shelves.svelte');

const list = (...keys: string[]) => ({ ok: true, value: keys.map((key) => ({ key, label: key, labelMr: '', count: 0, subs: [] })) });

describe('shelves', () => {
  it('keeps the newest list, and the old one when Go refuses', async () => {
    api.shelves.mockResolvedValueOnce(fail('internal'));
    await shelves.load();
    expect(shelves.items).toEqual([]);
    api.shelves.mockResolvedValueOnce(list('a'));
    await shelves.load();
    expect(shelves.items.map((s) => s.key)).toEqual(['a']);
    api.saveCategory.mockResolvedValueOnce(list('a', 'b'));
    await shelves.save('', '', 'b', '');
    expect(api.saveCategory).toHaveBeenCalledWith('', '', 'b', '');
    expect(shelves.items).toHaveLength(2);
    api.deleteCategory.mockResolvedValueOnce(fail('not_found'));
    expect((await shelves.remove('a')).ok).toBe(false);
    expect(shelves.items).toHaveLength(2);
    api.deleteCategory.mockResolvedValueOnce(list('b'));
    await shelves.remove('a');
    expect(shelves.items.map((s) => s.key)).toEqual(['b']);
  });
});
