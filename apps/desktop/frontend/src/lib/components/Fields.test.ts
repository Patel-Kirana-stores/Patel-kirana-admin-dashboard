import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import type { ProductForm } from '../api/catalog';
import { form } from '../test/fixtures';
import FieldsHarness from '../test/FieldsHarness.svelte';
import ProductFields from './ProductFields.svelte';

describe('ProductFields', () => {
  it('labels every field and shows Go errors under the right one', () => {
    render(ProductFields, { form: form(), errors: { selling: 'above_mrp', name: 'something_new' } });
    expect(screen.getByLabelText('Name')).toHaveValue('Tata Salt');
    const selling = screen.getByLabelText('Selling price');
    expect(selling).toHaveValue('28');
    expect(selling).toHaveAttribute('aria-invalid', 'true');
    expect(selling).toHaveAccessibleDescription('Selling price can’t be above MRP.');
    expect(screen.getByLabelText('Name')).toHaveAccessibleDescription('Check this value.');
    expect(screen.getByLabelText(/MRP/)).not.toHaveAttribute('aria-invalid');
    expect(screen.getByLabelText('Active (shown in search)')).toBeChecked();
  });

  it('edits aliases as chips: Enter or comma adds, × and Backspace remove, duplicates ignored', async () => {
    let latest = form();
    render(FieldsHarness, { initial: form({ aliases: ['namak'] }), onform: (f: ProductForm) => { latest = f; } });
    const input = screen.getByLabelText('Other names');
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

  it('shows an alias error in place of the hint', () => {
    render(ProductFields, { form: form(), errors: { aliases: 'too_many_aliases' } });
    expect(screen.getByText('At most 20 other names.')).toBeInTheDocument();
  });
});
