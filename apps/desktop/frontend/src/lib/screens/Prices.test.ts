import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { detail, row } from '../test/fixtures';

const api = {
  search: vi.fn(),
  lookup: vi.fn(),
  stale: vi.fn(),
  summary: vi.fn(),
  setStaleDays: vi.fn(),
  markChecked: vi.fn(),
  product: vi.fn(),
  save: vi.fn(),
  previewImport: vi.fn(),
  importProducts: vi.fn(),
};
vi.mock('../api/catalog', async (orig) => ({ ...(await orig<typeof import('../api/catalog')>()), ...api }));

const { default: Prices } = await import('./Prices.svelte');
const { me } = await import('../stores/me.svelte');

const rows = [row('a', 'Tata Salt', { brand: 'Tata' }), row('b', 'Tata Tea')];

beforeEach(() => {
  vi.resetAllMocks();
  me.role = 'owner';
  api.search.mockImplementation((q: string) =>
    Promise.resolve({
      ok: true,
      value: q.trim() === '' ? { mode: 'popular', rows: [rows[0]], total: 3000 } : { mode: 'results', rows: q === 'zzz' ? [] : rows, total: 3000 },
    }),
  );
  api.stale.mockResolvedValue({ ok: true, value: { days: 30, total: 12, rows: [row('a', 'Tata Salt', { stale: true, checkedDays: 41 })] } });
  api.summary.mockResolvedValue({ ok: true, value: { products: 2990, inactive: 10, stale: 12, staleDays: 30, changesWeek: 41 } });
  api.lookup.mockResolvedValue({ ok: true, value: undefined });
  api.product.mockResolvedValue({ ok: true, value: detail('b', { name: 'Tata Tea' }) });
});

const box = () => screen.getByRole('searchbox', { name: 'Search products' });

describe('Prices', () => {
  it('shows the most looked-up products, then results as you type', async () => {
    render(Prices);
    await waitFor(() => {
      expect(screen.getByText('1 of 3,000 products · most looked up first · type to search')).toBeInTheDocument();
    });
    expect(box()).toHaveFocus();
    await fireEvent.input(box(), { target: { value: 'tata' } });
    await waitFor(() => {
      expect(screen.getByText('2 products')).toBeInTheDocument();
    });
    expect(api.search).toHaveBeenLastCalledWith('tata');
    expect(screen.getAllByRole('option')).toHaveLength(2);
  });

  it('↓ and Enter open the product panel for the owner and count a lookup', async () => {
    render(Prices);
    await fireEvent.input(box(), { target: { value: 'tata' } });
    await waitFor(() => {
      expect(screen.getAllByRole('option')).toHaveLength(2);
    });
    await fireEvent.keyDown(box(), { key: 'ArrowDown' });
    await fireEvent.keyDown(box(), { key: 'ArrowDown' });
    expect(box()).toHaveAttribute('aria-activedescendant', 'price-results-b');
    await fireEvent.keyDown(box(), { key: 'Enter' });
    expect(api.lookup).toHaveBeenCalledWith('b');
    await waitFor(() => {
      expect(screen.getByLabelText('Name')).toHaveValue('Tata Tea');
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Close' }));
    expect(screen.queryByLabelText('Name')).toBeNull();
  });

  it('offers Add product, prefilled, when nothing matches', async () => {
    render(Prices);
    await fireEvent.input(box(), { target: { value: 'zzz' } });
    await waitFor(() => {
      expect(screen.getByText('No match. Try a brand or local name.')).toBeInTheDocument();
    });
    const buttons = screen.getAllByRole('button', { name: 'Add product' });
    await fireEvent.click(buttons[buttons.length - 1] as HTMLElement);
    await waitFor(() => {
      expect(screen.getByLabelText('Name')).toHaveValue('zzz');
    });
  });

  it('shows the catalogue figures', async () => {
    render(Prices);
    const tiles = await screen.findByRole('region', { name: 'Catalogue summary' });
    expect(tiles).toHaveTextContent('Products 2,990 10 inactive');
    expect(tiles).toHaveTextContent('Price changes 41 Last 7 days');
    expect(tiles).toHaveTextContent('Waiting to upload 0 Saved on this laptop');
  });

  it('opens the stale list from its tile and the import dialog from the header', async () => {
    render(Prices);
    const staleButton = await screen.findByRole('button', { name: /^Prices to check 12/ });
    await fireEvent.click(staleButton);
    expect(screen.getByText('Check price · 41d ago')).toBeInTheDocument();
    api.markChecked.mockResolvedValue({ ok: true, value: detail('a') });
    await fireEvent.click(screen.getByRole('button', { name: 'Mark Tata Salt price checked' }));
    await waitFor(() => {
      expect(api.markChecked).toHaveBeenCalledWith('a');
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Back to search' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Import CSV' }));
    expect(screen.getByRole('dialog', { name: 'Import products from CSV' })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
  });

  it('shows a helper no owner controls and no edit panel', async () => {
    me.role = 'helper';
    render(Prices);
    await fireEvent.input(box(), { target: { value: 'tata' } });
    await waitFor(() => {
      expect(screen.getAllByRole('option')).toHaveLength(2);
    });
    expect(screen.queryByRole('button', { name: 'Add product' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Import CSV' })).toBeNull();
    expect(screen.queryByRole('button', { name: /^Prices to check/ })).toBeNull();
    expect(screen.getByText('Prices to check')).toBeInTheDocument();
    await fireEvent.click(screen.getByText('Tata Tea'));
    expect(api.lookup).toHaveBeenCalledWith('b');
    expect(screen.queryByLabelText('Name')).toBeNull();
    expect(api.stale).not.toHaveBeenCalled();
  });

  it('says how many products there are when the empty search has nothing to show', async () => {
    api.search.mockResolvedValue({ ok: true, value: { mode: 'popular', rows: [], total: 3000 } });
    render(Prices);
    await waitFor(() => {
      expect(screen.getByText('Type to search 3,000 products.')).toBeInTheDocument();
    });
  });

  it('shows a storage failure', async () => {
    api.search.mockResolvedValue({ ok: false, code: 'storage_unavailable', fields: {}, importError: null });
    render(Prices);
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent("Couldn't read the shop's data");
    });
  });
});
