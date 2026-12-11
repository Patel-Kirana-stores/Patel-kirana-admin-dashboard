import { afterEach, describe, expect, it, vi } from 'vitest';

const Catalog = {
  Search: vi.fn(),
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

const row = { id: 'p1', name: 'Tata Salt', brand: 'Tata', size: '1 kg', price: '₹28', mrp: '', checkedDays: 0, stale: false, active: true };
const goError = (cause: unknown) => Object.assign(new Error('x'), { cause });

describe('catalog wrappers', () => {
  it('turn Go nulls into arrays', async () => {
    Catalog.Search.mockResolvedValue({ mode: 'popular', rows: null, total: 0 });
    await expect(api.search('')).resolves.toEqual({ ok: true, value: { mode: 'popular', rows: [], total: 0 } });
    Catalog.Search.mockResolvedValue({ mode: 'results', rows: [row], total: 1 });
    await expect(api.search('salt')).resolves.toMatchObject({ ok: true, value: { mode: 'results', rows: [row] } });

    const form = { name: 'x', brand: '', size: '', category: '', supplier: '', aliases: null, selling: '1', mrp: '', purchase: '', active: true };
    Catalog.Product.mockResolvedValue({ row, form, history: null });
    await expect(api.product('p1')).resolves.toEqual({ ok: true, value: { row, form: { ...form, aliases: [] }, history: [] } });
    Catalog.Save.mockResolvedValue({ row, form, history: null });
    await expect(api.save('', api.emptyForm('Salt'))).resolves.toMatchObject({ ok: true });
    expect(Catalog.Save).toHaveBeenCalledWith('', expect.objectContaining({ name: 'Salt', active: true }));
    Catalog.MarkChecked.mockResolvedValue({ row, form, history: [] });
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
    Catalog.Search.mockRejectedValue(new Error('network'));
    await expect(api.search('x')).resolves.toEqual({ ok: false, code: 'internal', fields: {}, importError: null, rule: '', wait: 0 });
  });
});
