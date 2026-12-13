import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { row } from '../test/fixtures';
import Pager from './Pager.svelte';
import PriceHistory from './PriceHistory.svelte';
import ResultList from './ResultList.svelte';
import ShelfChips from './ShelfChips.svelte';
import StaleView from './StaleView.svelte';

describe('ResultList', () => {
  const rows = [
    row('a', 'Tata Salt', { mrp: '₹30', brand: 'Tata', shelf: 'Sugar, salt and jaggery' }),
    row('b', 'Old Soap', { active: false, stale: true, checkedDays: 41 }),
  ];

  it('shows price, struck MRP, staleness and inactive state', () => {
    render(ResultList, { id: 'r', rows, highlight: 1, owner: false, onpick: vi.fn() });
    expect(screen.getByText('₹30')).toHaveAccessibleName('MRP ₹30');
    expect(screen.getByText('Check price · 41d ago')).toBeInTheDocument();
    expect(screen.getByText(/Hidden/)).toBeInTheDocument();
    expect(screen.getByText('Tata · Sugar, salt and jaggery')).toBeInTheDocument();
    expect(screen.getAllByRole('option')[1]).toHaveAttribute('aria-selected', 'true');
    expect(screen.queryByRole('img', { name: /Edit/ })).toBeNull();
  });

  it('picks on click and Enter; the owner sees edit icons', async () => {
    const onpick = vi.fn();
    render(ResultList, { id: 'r', rows, highlight: -1, owner: true, onpick });
    expect(screen.getByRole('img', { name: 'Edit Tata Salt' })).toBeInTheDocument();
    await fireEvent.click(screen.getByText('Old Soap'));
    await fireEvent.keyDown(screen.getAllByRole('option')[0] as HTMLElement, { key: 'Enter' });
    expect(onpick.mock.calls.map((c: unknown[]) => (c[0] as { id: string }).id)).toEqual(['b', 'a']);
  });
});

describe('ShelfChips', () => {
  it('shows All and each shelf with its count, and says which is on', async () => {
    const onselect = vi.fn();
    render(ShelfChips, {
      label: 'Shelves',
      allLabel: 'All',
      allCount: 1240,
      items: [{ key: 'staples', label: 'Staples', labelMr: '', count: 64 }, { key: 'none', label: 'Not sorted', labelMr: '', count: 3 }],
      selected: 'staples',
      onselect,
    });
    const group = screen.getByRole('group', { name: 'Shelves' });
    expect(group).toHaveTextContent('All 1,240');
    expect(screen.getByRole('button', { name: 'Staples 64' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'All 1,240' })).toHaveAttribute('aria-pressed', 'false');
    await fireEvent.click(screen.getByRole('button', { name: 'All 1,240' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Not sorted 3' }));
    expect(onselect.mock.calls).toEqual([[''], ['none']]);
  });
});

describe('Pager', () => {
  it('says which rows are shown and turns pages', async () => {
    const onpage = vi.fn();
    render(Pager, { from: 26, to: 50, total: 1240, page: 2, pages: 50, onpage });
    expect(screen.getByText('26–50 of 1,240')).toBeInTheDocument();
    expect(screen.getByText('Page 2 of 50')).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Previous' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(onpage.mock.calls).toEqual([[1], [3]]);
  });

  it('hides the buttons when everything fits on one page, and disables the ends', () => {
    const { unmount } = render(Pager, { from: 1, to: 3, total: 3, page: 1, pages: 1, onpage: vi.fn() });
    expect(screen.queryByRole('button')).toBeNull();
    unmount();
    render(Pager, { from: 26, to: 30, total: 30, page: 2, pages: 2, onpage: vi.fn() });
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Previous' })).toBeEnabled();
  });
});

describe('StaleView', () => {
  it('changes the days, marks rows checked and goes back', async () => {
    const props = { list: { days: 45, total: 1, rows: [row('a', 'Tata Salt', { stale: true, checkedDays: 50 })] }, onmarkchecked: vi.fn(), ondays: vi.fn(), onback: vi.fn() };
    render(StaleView, props);
    const select = screen.getByLabelText('Days before a price counts as stale');
    expect(select).toHaveValue('45'); // an unusual setting is still offered
    await fireEvent.change(select, { target: { value: '14' } });
    expect(props.ondays).toHaveBeenCalledWith(14);
    await fireEvent.click(screen.getByRole('button', { name: 'Mark Tata Salt price checked' }));
    expect(props.onmarkchecked).toHaveBeenCalledWith('a');
    await fireEvent.click(screen.getByRole('button', { name: 'Back to products' }));
    expect(props.onback).toHaveBeenCalled();
  });

  it('says when nothing is stale', () => {
    render(StaleView, { list: { days: 30, total: 0, rows: [] }, onmarkchecked: vi.fn(), ondays: vi.fn(), onback: vi.fn() });
    expect(screen.getByText('Every price has been checked recently.')).toBeInTheDocument();
  });
});

describe('PriceHistory', () => {
  it('describes each change with its source and person', () => {
    render(PriceHistory, {
      rows: [
        { at: '2020-01-02T05:00:00.000000000Z', oldSelling: '₹28', newSelling: '₹30', oldMrp: '₹30', newMrp: '₹32', source: 'import', by: 'Owner' },
        { at: '2020-01-01T05:00:00.000000000Z', oldSelling: '', newSelling: '₹28', oldMrp: '', newMrp: '', source: 'manual', by: '' },
      ],
    });
    expect(screen.getByText('₹28 → ₹30 · MRP ₹30 → ₹32')).toBeInTheDocument();
    expect(screen.getByText('2 Jan 2020 · CSV import by Owner')).toBeInTheDocument();
    expect(screen.getByText('Added at ₹28')).toBeInTheDocument();
    expect(screen.getByText('1 Jan 2020 · edited')).toBeInTheDocument();
  });

  it('says when there is no history', () => {
    render(PriceHistory, { rows: [] });
    expect(screen.getByText('No price changes yet.')).toBeInTheDocument();
  });
});
