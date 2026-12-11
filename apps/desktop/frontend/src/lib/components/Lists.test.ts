import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { row } from '../test/fixtures';
import PriceHistory from './PriceHistory.svelte';
import ResultList from './ResultList.svelte';
import StaleView from './StaleView.svelte';

describe('ResultList', () => {
  const rows = [
    row('a', 'Tata Salt', { mrp: '₹30', brand: 'Tata' }),
    row('b', 'Old Soap', { active: false, stale: true, checkedDays: 41 }),
  ];

  it('shows price, struck MRP, staleness and inactive state', () => {
    render(ResultList, { id: 'r', rows, highlight: 1, owner: false, onpick: vi.fn() });
    expect(screen.getByText('₹30')).toHaveAccessibleName('MRP ₹30');
    expect(screen.getByText('Check price · 41d ago')).toBeInTheDocument();
    expect(screen.getByText(/Inactive/)).toBeInTheDocument();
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
    await fireEvent.click(screen.getByRole('button', { name: 'Back to search' }));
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
