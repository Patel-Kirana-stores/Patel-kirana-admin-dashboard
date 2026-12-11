import { afterEach, describe, expect, it, vi } from 'vitest';

const Catalog = {
  List: vi.fn(),
  Shelves: vi.fn(),
  Suggest: vi.fn(),
  Lookup: vi.fn(),
  Product: vi.fn(),
  Save: vi.fn(),
  MarkChecked: vi.fn(),
  Stale: vi.fn(),
  SetStaleDays: vi.fn(),
  PreviewImport: vi.fn(),
  Import: vi.fn(),
};
vi.mock('../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services', () => ({ Catalog }));

const api = await import('./catalog');

afterEach(() => {
  vi.resetAllMocks();
});

const row = { id: 'p1', name: 'Tata Salt', brand: 'Tata', size: '1 kg', price: '₹28', mrp: '', checkedDays: 0, stale: false, active: true, shelf: '' };
const goError = (cause: unknown) => Object.assign(new Error('x'), { cause });

describe('catalog wrappers', () => {
  it('turn Go nulls into arrays', async () => {
    Catalog.List.mockResolvedValue({ rows: null, groups: null, subs: null, page: 1, pages: 1, total: 0 });
    await expect(api.list({ text: '', group: '', sub: '', page: 1 })).resolves.toMatchObject({ ok: true, value: { rows: [], groups: [], subs: [], page: 1 } });
    Catalog.List.mockResolvedValue({ rows: [row], groups: [{ key: 'staples', label: 'Staples', count: 1 }], subs: [], page: 1, pages: 1, total: 1 });
    await expect(api.list({ text: 'salt', group: '', sub: '', page: 1 })).resolves.toMatchObject({ ok: true, value: { rows: [row] } });
    expect(Catalog.List).toHaveBeenLastCalledWith({ text: 'salt', group: '', sub: '', page: 1 });
    Catalog.Shelves.mockResolvedValue([{ key: 'other', label: 'Other', subs: null }]);
    await expect(api.shelves()).resolves.toEqual({ ok: true, value: [{ key: 'other', label: 'Other', subs: [] }] });
    Catalog.Shelves.mockResolvedValue(null);
    await expect(api.shelves()).resolves.toEqual({ ok: true, value: [] });
    Catalog.Suggest.mockResolvedValue({ key: 'staples/rice', label: 'Staples › Rice and poha' });
    await expect(api.suggest('Basmati', '', [])).resolves.toMatchObject({ ok: true, value: { key: 'staples/rice' } });

    const form = { name: 'x', brand: '', size: '', category: '', supplier: '', aliases: null, selling: '1', mrp: '', purchase: '', active: true };
    const place = { key: '', label: '' };
    Catalog.Product.mockResolvedValue({ row, form, place, history: null });
    await expect(api.product('p1')).resolves.toEqual({ ok: true, value: { row, form: { ...form, aliases: [] }, place, history: [] } });
    Catalog.Save.mockResolvedValue({ row, form, place, history: null });
    await expect(api.save('', api.emptyForm('Salt'))).resolves.toMatchObject({ ok: true });
    expect(Catalog.Save).toHaveBeenCalledWith('', expect.objectContaining({ name: 'Salt', active: true }));
    Catalog.MarkChecked.mockResolvedValue({ row, form, place, history: [] });
    await expect(api.markChecked('p1')).resolves.toMatchObject({ ok: true });

    Catalog.Stale.mockResolvedValue({ days: 30, total: 0, rows: null });
    await expect(api.stale()).resolves.toEqual({ ok: true, value: { days: 30, total: 0, rows: [] } });
    Catalog.SetStaleDays.mockResolvedValue({ days: 14, total: 1, rows: [row] });
    await expect(api.setStaleDays(14)).resolves.toMatchObject({ ok: true, value: { days: 14 } });

    Catalog.PreviewImport.mockResolvedValue({ new: 1, updated: 0, unchanged: 0, invalid: 0, ignoredColumns: null, rows: [{ line: 2, errors: null }] });
    await expect(api.previewImport('csv')).resolves.toMatchObject({ ok: true, value: { ignoredColumns: [], rows: [{ line: 2, errors: [] }] } });
    Catalog.Import.mockResolvedValue({ new: 1, updated: 0, unchanged: 0, skipped: 0 });
    await expect(api.importProducts('csv')).resolves.toMatchObject({ ok: true, value: { new: 1 } });
    Catalog.Lookup.mockResolvedValue(undefined);
    await expect(api.lookup('p1')).resolves.toEqual({ ok: true, value: undefined });
  });

  it('pass field errors and import details through', async () => {
    Catalog.Save.mockRejectedValue(goError({ code: 'validation', fields: [{ field: 'selling', code: 'above_mrp' }, { field: 'selling', code: 'x' }, 7, { field: 1 }] }));
    await expect(api.save('', api.emptyForm())).resolves.toEqual({
      ok: false, code: 'validation', fields: { selling: 'above_mrp' }, importError: null, rule: '', wait: 0,
    });
    Catalog.PreviewImport.mockRejectedValue(goError({ code: 'import', import: 'bad_csv', line: 4 }));
    await expect(api.previewImport('x')).resolves.toMatchObject({ ok: false, code: 'import', importError: { code: 'bad_csv', line: 4, column: '' } });
    Catalog.List.mockRejectedValue(new Error('network'));
    await expect(api.list({ text: 'x', group: '', sub: '', page: 1 })).resolves.toEqual({ ok: false, code: 'internal', fields: {}, importError: null, rule: '', wait: 0 });
  });
});
