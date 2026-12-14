import { beforeEach, describe, expect, it, vi } from 'vitest';
import { toasts } from '../feedback/toasts.svelte';
import { detail, fail, page, row } from '../test/fixtures';

const api = {
  list: vi.fn(),
  lookup: vi.fn(),
  stale: vi.fn(),
  summary: vi.fn(),
  setStaleDays: vi.fn(),
  markChecked: vi.fn(),
  UNSORTED: 'none',
};
vi.mock('../api/catalog', () => api);

const { PricesState } = await import('./prices.svelte');

const rows = [row('a', 'Tata Salt'), row('b', 'Tata Tea')];

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  api.list.mockResolvedValue({ ok: true, value: page(rows) });
  api.stale.mockResolvedValue({ ok: true, value: { days: 30, total: 1, rows: [rows[0]] } });
  api.lookup.mockResolvedValue({ ok: true, value: undefined });
  api.summary.mockResolvedValue({ ok: true, value: { products: 2, inactive: 0, stale: 1, staleDays: 30, changesWeek: 3 } });
});

describe('PricesState', () => {
  it('drops answers to older asks', async () => {
    const s = new PricesState(() => false);
    let resolveOld: (v: unknown) => void = () => undefined;
    api.list.mockImplementationOnce(() => new Promise((r) => { resolveOld = r; }));
    s.query = 't';
    const old = s.load();
    s.query = 'tata';
    await s.load();
    resolveOld({ ok: true, value: page([row('z', 'Old')]) });
    await old;
    expect(s.rows.map((r) => r.id)).toEqual(['a', 'b']);
    expect(api.list).toHaveBeenLastCalledWith({ text: 'tata', group: '', sub: '', page: 1 });
  });

  it('starts over on page 1 when the text or the shelf changes', async () => {
    const s = new PricesState(() => false);
    api.list.mockResolvedValue({ ok: true, value: page(rows, { page: 2, pages: 3 }) });
    s.page = 2;
    await s.load();
    s.setSub('rice'); // sub on its own keeps the group
    expect(api.list).toHaveBeenLastCalledWith({ text: '', group: '', sub: 'rice', page: 1 });
    s.page = 2;
    s.setGroup('staples');
    expect(api.list).toHaveBeenLastCalledWith({ text: '', group: 'staples', sub: '', page: 1 });
    s.mode = 'stale';
    s.query = 'dal';
    s.page = 3;
    s.typed();
    expect(s.mode).toBe('list');
    expect(api.list).toHaveBeenLastCalledWith({ text: 'dal', group: 'staples', sub: '', page: 1 });
  });

  it('turns pages with PageUp and PageDown, within the first and last page', async () => {
    const s = new PricesState(() => false);
    api.list.mockResolvedValue({ ok: true, value: page(rows, { page: 1, pages: 2 }) });
    await s.load();
    s.navigate('PageUp');
    expect(api.list).toHaveBeenCalledTimes(1);
    api.list.mockResolvedValue({ ok: true, value: page(rows, { page: 2, pages: 2 }) });
    s.navigate('PageDown');
    expect(api.list).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }));
    await vi.waitFor(() => {
      expect(s.list?.page).toBe(2);
    });
    s.navigate('PageDown');
    expect(api.list).toHaveBeenCalledTimes(2);
    s.goTo(1);
    expect(api.list).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1 }));
  });

  it('moves the highlight with arrows and picks with Enter', async () => {
    const s = new PricesState(() => true);
    await s.load();
    expect(s.current?.id).toBe('a');
    s.navigate('ArrowDown');
    s.navigate('ArrowDown');
    s.navigate('ArrowDown');
    expect(s.highlight).toBe(1);
    s.navigate('ArrowUp');
    s.navigate('ArrowUp');
    s.navigate('ArrowUp');
    expect(s.highlight).toBe(-1);
    s.navigate('ArrowDown');
    s.navigate('Enter');
    expect(api.lookup).toHaveBeenCalledWith('a');
    expect(s.editing).toEqual({ id: 'a', name: 'Tata Salt', category: '' });
  });

  it('a helper picking a row records a lookup but opens no product page', async () => {
    const s = new PricesState(() => false);
    await s.load();
    s.pick(rows[1] ?? row('x', 'x'));
    expect(api.lookup).toHaveBeenCalledWith('b');
    expect(s.editing).toBeNull();
  });

  it('adds a product named after the search, on the shelf being browsed', () => {
    const s = new PricesState(() => true);
    s.query = ' namak ';
    s.addProduct();
    expect(s.editing).toEqual({ id: '', name: 'namak', category: '' });
    s.group = 'staples';
    s.addProduct();
    expect(s.editing?.category).toBe('staples');
    s.sub = 'sugar-salt';
    s.addProduct();
    expect(s.editing?.category).toBe('sugar-salt'); // the subcategory's own ID
    s.group = 'none';
    s.sub = '';
    s.addProduct();
    expect(s.editing?.category).toBe('');
  });

  it('refreshes the list and figures, and the stale list only while it is open', async () => {
    const s = new PricesState(() => true);
    await s.refresh();
    expect(api.list).toHaveBeenCalled();
    expect(s.summary?.changesWeek).toBe(3);
    expect(api.stale).not.toHaveBeenCalled();
    await s.openStale();
    expect(s.mode).toBe('stale');
    expect(s.stale?.total).toBe(1);
    api.setStaleDays.mockResolvedValue({ ok: true, value: { days: 7, total: 2, rows } });
    await s.setStaleDays(7);
    expect(s.stale?.days).toBe(7);
    expect(api.summary).toHaveBeenCalledTimes(2);
    api.markChecked.mockResolvedValue({ ok: true, value: detail('a') });
    await s.markChecked('a');
    expect(api.stale).toHaveBeenCalledTimes(2);
    const before = s.stale;
    api.setStaleDays.mockResolvedValue(fail('forbidden'));
    await s.setStaleDays(9);
    expect(s.stale).toBe(before);
    expect(toasts.items.at(-1)).toMatchObject({ tone: 'error', text: 'Only the owner can do this.' });
  });

  it('shows failures', async () => {
    const s = new PricesState(() => false);
    api.list.mockResolvedValue(fail('storage_unavailable'));
    await s.load();
    expect(s.failure).toBe('storage_unavailable');
    api.markChecked.mockResolvedValue(fail('forbidden'));
    await s.markChecked('a');
    expect(toasts.items.at(-1)).toMatchObject({ tone: 'error', text: 'Only the owner can do this.' });
    s.navigate('Enter'); // nothing to pick
    expect(api.lookup).not.toHaveBeenCalled();
  });
});
