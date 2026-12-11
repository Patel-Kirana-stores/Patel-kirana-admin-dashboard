import { beforeEach, describe, expect, it, vi } from 'vitest';
import { toasts } from '../feedback/toasts.svelte';
import { detail, fail, row } from '../test/fixtures';

const api = {
  search: vi.fn(),
  lookup: vi.fn(),
  stale: vi.fn(),
  summary: vi.fn(),
  setStaleDays: vi.fn(),
  markChecked: vi.fn(),
};
vi.mock('../api/catalog', () => api);

const { PricesState } = await import('./prices.svelte');

const rows = [row('a', 'Tata Salt'), row('b', 'Tata Tea')];

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  api.search.mockResolvedValue({ ok: true, value: { mode: 'results', rows, total: 2 } });
  api.stale.mockResolvedValue({ ok: true, value: { days: 30, total: 1, rows: [rows[0]] } });
  api.lookup.mockResolvedValue({ ok: true, value: undefined });
  api.summary.mockResolvedValue({ ok: true, value: { products: 2, inactive: 0, stale: 1, staleDays: 30, changesWeek: 3 } });
});

describe('PricesState', () => {
  it('drops answers to older queries', async () => {
    const s = new PricesState(() => false);
    let resolveOld: (v: unknown) => void = () => undefined;
    api.search.mockImplementationOnce(() => new Promise((r) => { resolveOld = r; }));
    const old = s.search('t');
    await s.search('tata');
    resolveOld({ ok: true, value: { mode: 'results', rows: [row('z', 'Old')], total: 2 } });
    await old;
    expect(s.rows.map((r) => r.id)).toEqual(['a', 'b']);
  });

  it('moves the highlight with arrows and picks with Enter', async () => {
    const s = new PricesState(() => true);
    await s.search('tata');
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
    expect(s.panel).toEqual({ id: 'a', name: 'Tata Salt' });
  });

  it('a helper picking a row records a lookup but opens no panel', async () => {
    const s = new PricesState(() => false);
    await s.search('tata');
    s.pick(rows[1] ?? row('x', 'x'));
    expect(api.lookup).toHaveBeenCalledWith('b');
    expect(s.panel).toBeNull();
  });

  it('adds a product named after the query and leaves stale mode when typing', async () => {
    const s = new PricesState(() => true);
    s.mode = 'stale';
    s.query = ' namak ';
    await s.search(s.query);
    expect(s.mode).toBe('search');
    s.addProduct();
    expect(s.panel).toEqual({ id: '', name: 'namak' });
  });

  it('refreshes the list and figures, and the stale list only while it is open', async () => {
    const s = new PricesState(() => true);
    await s.refresh();
    expect(api.search).toHaveBeenCalled();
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
    api.search.mockResolvedValue(fail('storage_unavailable'));
    await s.search('x');
    expect(s.failure).toBe('storage_unavailable');
    api.markChecked.mockResolvedValue(fail('forbidden'));
    await s.markChecked('a');
    expect(toasts.items.at(-1)).toMatchObject({ tone: 'error', text: 'Only the owner can do this.' });
    s.navigate('Enter'); // nothing to pick
    expect(api.lookup).not.toHaveBeenCalled();
  });
});
