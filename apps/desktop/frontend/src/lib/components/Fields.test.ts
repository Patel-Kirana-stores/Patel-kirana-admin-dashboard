import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import type { ProductForm } from '../api/catalog';
import { form } from '../test/fixtures';
import FieldsHarness from '../test/FieldsHarness.svelte';

describe('ProductFields', () => {
  it('labels every field and shows Go errors under the right one', () => {
    render(FieldsHarness, { initial: form(), errors: { selling: 'above_mrp', name: 'something_new' } });
    expect(screen.getByLabelText('Product name')).toHaveValue('Tata Salt');
    const selling = screen.getByLabelText('Selling price');
    expect(selling).toHaveValue('28');
    expect(selling).toHaveAttribute('aria-invalid', 'true');
    expect(selling).toHaveAccessibleDescription('Selling price can’t be above MRP.');
    expect(screen.getByLabelText('Product name')).toHaveAccessibleDescription('Check this value.');
    expect(screen.getByLabelText(/^MRP/)).not.toHaveAttribute('aria-invalid');
  });

  it('keeps rare fields behind More details, and opens it when one of them has a problem', async () => {
    const { container } = render(FieldsHarness, { initial: form() });
    const details = container.querySelector('details');
    expect(details?.open).toBe(false);
    await fireEvent.click(screen.getByText('More details'));
    expect(details?.open).toBe(true);
    expect(screen.getByLabelText('Show this product at the counter')).toBeChecked();
    const { container: c2 } = render(FieldsHarness, { initial: form(), errors: { aliases: 'too_many_aliases' } });
    await vi.waitFor(() => {
      expect(c2.querySelector('details')?.open).toBe(true);
    });
    expect(screen.getByText('At most 20 other names.')).toBeInTheDocument();
  });

  it('shows the shelf, an offer to use and a button to change it', async () => {
    const onshelf = vi.fn();
    let latest = form();
    render(FieldsHarness, {
      initial: form(),
      offer: { key: 'staples/sugar-salt', label: 'Staples › Sugar, salt and jaggery' },
      onshelf,
      onform: (f: ProductForm) => {
        latest = f;
      },
    });
    expect(screen.getByText(/Not sorted yet · Suggested: Staples › Sugar, salt and jaggery/)).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Choose category' }));
    expect(onshelf).toHaveBeenCalled();
    await fireEvent.click(screen.getByRole('button', { name: 'Use it' }));
    expect(screen.getByText('Staples › Sugar, salt and jaggery')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Change' })).toBeInTheDocument();
    expect(latest.category).toBe('staples/sugar-salt');
  });

  it('edits local names as chips: Enter or comma adds, × and Backspace remove, duplicates ignored', async () => {
    let latest = form();
    render(FieldsHarness, { initial: form({ aliases: ['namak'] }), onform: (f: ProductForm) => { latest = f; } });
    await fireEvent.click(screen.getByText('More details'));
    const input = screen.getByLabelText('Local names');
    await fireEvent.input(input, { target: { value: 'नमक' } });
    await fireEvent.keyDown(input, { key: 'Enter' });
    await fireEvent.input(input, { target: { value: 'NAMAK' } });
    await fireEvent.keyDown(input, { key: ',' });
    await fireEvent.input(input, { target: { value: 'lavan' } });
    await fireEvent.blur(input);
    expect(screen.getByText('नमक')).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: /^Remove/ })).toHaveLength(3);
    await fireEvent.click(screen.getByRole('button', { name: 'Remove namak' }));
    await fireEvent.keyDown(input, { key: 'Backspace' });
    expect(screen.getAllByRole('button', { name: /^Remove/ }).map((b) => b.getAttribute('aria-label'))).toEqual(['Remove नमक']);
    expect(latest.aliases).toEqual(['नमक']);
  });
});
