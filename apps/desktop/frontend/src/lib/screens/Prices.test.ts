import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { ListQuery } from '../api/catalog';
import { detail, page, row } from '../test/fixtures';

const api = {
  list: vi.fn(),
  lookup: vi.fn(),
  stale: vi.fn(),
  summary: vi.fn(),
  setStaleDays: vi.fn(),
  markChecked: vi.fn(),
  product: vi.fn(),
  save: vi.fn(),
  suggest: vi.fn(),
  shelves: vi.fn(),
  previewImport: vi.fn(),
  importProducts: vi.fn(),
};
vi.mock('../api/catalog', async (orig) => ({ ...(await orig<typeof import('../api/catalog')>()), ...api }));

const { default: Prices } = await import('./Prices.svelte');
const { me } = await import('../stores/me.svelte');

const rows = [row('a', 'Tata Salt', { brand: 'Tata', shelf: 'Sugar, salt and jaggery' }), row('b', 'Tata Tea', { shelf: 'Tea' })];
const GROUPS = [
  { key: 'staples', label: 'Staples', labelMr: '', count: 64 },
  { key: 'drinks', label: 'Beverages', labelMr: '', count: 30 },
];
const SUBS = [
  { key: 'rice', label: 'Rice and poha', labelMr: '', count: 12 },
  { key: 'sugar-salt', label: 'Sugar, salt and jaggery', labelMr: '', count: 9 },
];

// A fake Go List: 312 products, 25 a page; "zzz" finds nothing.
function fakeList(q: ListQuery) {
  if (q.text === 'zzz') return { ok: true, value: page([], { catalog: 312, all: q.group ? 4 : 0, groups: q.group ? [{ key: 'staples', label: 'Staples', labelMr: '', count: 0 }] : [] }) };
  const total = q.group ? (q.sub ? 9 : 64) : 312;
  const pages = Math.ceil(total / 25);
  const p = Math.min(Math.max(q.page, 1), pages);
  return {
    ok: true,
    value: page(rows, { page: p, pages, from: (p - 1) * 25 + 1, to: Math.min(p * 25, total), total, all: 312, catalog: 312, groups: GROUPS, subs: q.group ? SUBS : [] }),
  };
}

beforeEach(() => {
  vi.resetAllMocks();
  me.role = 'owner';
  api.list.mockImplementation((q: ListQuery) => Promise.resolve(fakeList(q)));
  api.stale.mockResolvedValue({ ok: true, value: { days: 30, total: 12, rows: [row('a', 'Tata Salt', { stale: true, checkedDays: 41 })] } });
  api.summary.mockResolvedValue({ ok: true, value: { products: 2990, inactive: 10, stale: 12, staleDays: 30, changesWeek: 41 } });
  api.lookup.mockResolvedValue({ ok: true, value: undefined });
  api.product.mockResolvedValue({ ok: true, value: detail('b', { name: 'Tata Tea' }) });
  api.suggest.mockResolvedValue({ ok: true, value: { key: '', label: '' } });
  api.shelves.mockResolvedValue({ ok: true, value: [] });
});

const box = () => screen.getByRole('searchbox', { name: 'Search products' });

describe('Prices', () => {
  it('lists products a page at a time, with shelf chips', async () => {
    render(Prices);
    await waitFor(() => {
      expect(screen.getByText('1–25 of 312')).toBeInTheDocument();
    });
    expect(box()).toHaveFocus();
    expect(screen.getByText('Page 1 of 13')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'All 312' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByText('Tata · Sugar, salt and jaggery')).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
    await waitFor(() => {
      expect(screen.getByText('26–50 of 312')).toBeInTheDocument();
    });
    await fireEvent.keyDown(box(), { key: 'PageDown' });
    await waitFor(() => {
      expect(screen.getByText('Page 3 of 13')).toBeInTheDocument();
    });
    await fireEvent.keyDown(box(), { key: 'PageUp' });
    await waitFor(() => {
      expect(screen.getByText('Page 2 of 13')).toBeInTheDocument();
    });
  });

  it('browses one shelf, then a part of it, and searches inside it', async () => {
    render(Prices);
    await fireEvent.click(await screen.findByRole('button', { name: 'Staples 64' }));
    await waitFor(() => {
      expect(screen.getByRole('group', { name: 'Parts of Staples' })).toBeInTheDocument();
    });
    expect(screen.getByText('1–25 of 64')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'All of Staples 64' })).toHaveAttribute('aria-pressed', 'true');
    await fireEvent.click(screen.getByRole('button', { name: 'Sugar, salt and jaggery 9' }));
    await waitFor(() => {
      expect(screen.getByText('1–9 of 9')).toBeInTheDocument();
    });
    expect(box()).toHaveAttribute('placeholder', 'Search in Staples › Sugar, salt and jaggery: name, brand or local name');
    await fireEvent.input(box(), { target: { value: 'tata' } });
    expect(api.list).toHaveBeenLastCalledWith({ text: 'tata', group: 'staples', sub: 'sugar-salt', page: 1 });
    await fireEvent.click(screen.getByRole('button', { name: 'All 312' }));
    expect(api.list).toHaveBeenLastCalledWith({ text: 'tata', group: '', sub: '', page: 1 });
  });

  it('↓ and Enter open the product page for the owner and count a lookup', async () => {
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
      expect(screen.getByLabelText('Product name')).toHaveValue('Tata Tea');
    });
    expect(screen.queryByRole('searchbox')).toBeNull(); // the page replaces the list
    await fireEvent.click(screen.getByRole('button', { name: /Products/ }));
    await waitFor(() => {
      expect(box()).toBeInTheDocument();
    });
  });

  it('offers Add product, prefilled, when nothing matches, and to search every shelf', async () => {
    render(Prices);
    await fireEvent.click(await screen.findByRole('button', { name: 'Staples 64' }));
    await fireEvent.input(box(), { target: { value: 'zzz' } });
    await waitFor(() => {
      expect(screen.getByText('Nothing in Staples matches. Search all categories instead?')).toBeInTheDocument();
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Search all categories' }));
    await waitFor(() => {
      expect(screen.getByText('No match. Try a brand or local name.')).toBeInTheDocument();
    });
    const buttons = screen.getAllByRole('button', { name: 'Add product' });
    await fireEvent.click(buttons[buttons.length - 1] as HTMLElement);
    await waitFor(() => {
      expect(screen.getByLabelText('Product name')).toHaveValue('zzz');
    });
  });

  it('flags stale prices in one line that opens the stale list, and opens import from the header', async () => {
    render(Prices);
    expect(await screen.findByText('12 prices not checked in 30 days')).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Review them' }));
    expect(screen.getByText('Check price · 41d ago')).toBeInTheDocument();
    api.markChecked.mockResolvedValue({ ok: true, value: detail('a') });
    await fireEvent.click(screen.getByRole('button', { name: 'Mark Tata Salt price checked' }));
    await waitFor(() => {
      expect(api.markChecked).toHaveBeenCalledWith('a');
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Back to products' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Import CSV' }));
    expect(screen.getByRole('dialog', { name: 'Import products from CSV' })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
  });

  it('shows a helper no owner controls and no product page', async () => {
    me.role = 'helper';
    render(Prices);
    await fireEvent.input(box(), { target: { value: 'tata' } });
    await waitFor(() => {
      expect(screen.getAllByRole('option')).toHaveLength(2);
    });
    expect(screen.queryByRole('button', { name: 'Add product' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Import CSV' })).toBeNull();
    expect(screen.getByText('12 prices not checked in 30 days')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Review them' })).toBeNull();
    await fireEvent.click(screen.getByText('Tata Tea'));
    expect(api.lookup).toHaveBeenCalledWith('b');
    expect(screen.queryByLabelText('Product name')).toBeNull();
    expect(api.stale).not.toHaveBeenCalled();
  });

  it('says so when the shop has no products yet, or a shelf is empty', async () => {
    api.list.mockResolvedValue({ ok: true, value: page([], { catalog: 0 }) });
    const { unmount } = render(Prices);
    await waitFor(() => {
      expect(screen.getByText('No products yet. Add one, or import a CSV file.')).toBeInTheDocument();
    });
    unmount();
    api.list.mockResolvedValue({ ok: true, value: page([], { catalog: 5 }) });
    render(Prices);
    await waitFor(() => {
      expect(screen.getByText('Nothing in this category yet.')).toBeInTheDocument();
    });
  });

  it('shows a storage failure', async () => {
    api.list.mockResolvedValue({ ok: false, code: 'storage_unavailable', fields: {}, importError: null });
    render(Prices);
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent("Couldn't read the shop's data");
    });
  });
});
