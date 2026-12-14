import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { toasts } from '../feedback/toasts.svelte';

const api = { previewImport: vi.fn(), importProducts: vi.fn() };
vi.mock('../api/catalog', () => api);

const { default: ImportDialog } = await import('./ImportDialog.svelte');

const preview = {
  new: 1, updated: 1, unchanged: 0, invalid: 2, ignoredColumns: ['Rack'],
  rows: [
    { line: 2, name: 'Sugar', size: '1 kg', price: '₹46', oldPrice: '', status: 'new', errors: [], duplicateOf: 0 },
    { line: 3, name: 'Tata Salt', size: '1 kg', price: '₹30', oldPrice: '₹28', status: 'update', errors: [], duplicateOf: 0 },
    { line: 4, name: 'Bad', size: '', price: '', oldPrice: '', status: 'invalid', errors: [{ field: 'selling', code: 'too_many_decimals' }], duplicateOf: 0 },
    { line: 5, name: 'sugar', size: '1kg', price: '', oldPrice: '', status: 'invalid', errors: [{ field: 'name', code: 'duplicate_row' }], duplicateOf: 2 },
  ],
};

function choose(text: string): Promise<boolean> {
  const input = screen.getByLabelText('Choose CSV file');
  const file = new File([text], 'products.csv', { type: 'text/csv' });
  return fireEvent.change(input, { target: { files: [file] } });
}

beforeEach(() => {
  vi.resetAllMocks();
});

describe('ImportDialog', () => {
  it('previews a file row by row, then imports the valid rows', async () => {
    api.previewImport.mockResolvedValue({ ok: true, value: preview });
    api.importProducts.mockResolvedValue({ ok: true, value: { new: 1, updated: 1, unchanged: 0, skipped: 2 } });
    const onimported = vi.fn();
    const onclose = vi.fn();
    render(ImportDialog, { onclose, onimported });
    expect(screen.getByRole('dialog', { name: 'Import products from CSV' })).toBeInTheDocument();
    await choose('name,price\nSugar,46\n');
    await waitFor(() => {
      expect(screen.getByText('1 new · 1 price updates · 0 unchanged · 2 with problems')).toBeInTheDocument();
    });
    expect(api.previewImport).toHaveBeenCalledWith('name,price\nSugar,46\n');
    expect(screen.getByText('Ignored columns: Rack')).toBeInTheDocument();
    expect(screen.getByText('₹28 → ₹30')).toBeInTheDocument();
    expect(screen.getByText(/Use at most 2 digits/)).toBeInTheDocument();
    expect(screen.getByText(/Same product as row 2/)).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Import 2 products' }));
    await waitFor(() => {
      expect(onimported).toHaveBeenCalled();
    });
    expect(onclose).toHaveBeenCalled();
    expect(toasts.items.at(-1)).toMatchObject({ tone: 'success', text: 'Products imported', detail: '1 new, 1 updated, 2 skipped' });
  });

  it('explains a refused file, with the row', async () => {
    api.previewImport.mockResolvedValue({ ok: false, code: 'import', fields: {}, importError: { code: 'bad_csv', line: 7, column: '' } });
    render(ImportDialog, { onclose: vi.fn(), onimported: vi.fn() });
    await choose('x');
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('isn’t valid CSV');
    });
    expect(screen.getByRole('alert')).toHaveTextContent('(row 7)');
    expect(screen.queryByRole('button', { name: /^Import \d/ })).toBeNull();
  });

  it('says when there is nothing to import, and shows other failures', async () => {
    api.previewImport.mockResolvedValue({ ok: true, value: { ...preview, new: 0, updated: 0, rows: [] } });
    render(ImportDialog, { onclose: vi.fn(), onimported: vi.fn() });
    await choose('x');
    await waitFor(() => {
      expect(screen.getByText(/Nothing to import/)).toBeInTheDocument();
    });
    api.previewImport.mockResolvedValue({ ok: false, code: 'forbidden', fields: {}, importError: null });
    await choose('y');
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent('Only the owner can do this.');
    });
  });
});
