import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import SearchBox from './SearchBox.svelte';

const props = { value: '', label: 'Search products', placeholder: 'Search: surf' };

describe('SearchBox', () => {
  it('focuses on launch when asked', () => {
    render(SearchBox, { ...props, autofocus: true });
    expect(screen.getByRole('searchbox', { name: 'Search products' })).toHaveFocus();
  });

  it('stays unfocused without a request', () => {
    render(SearchBox, props);
    expect(screen.getByRole('searchbox')).not.toHaveFocus();
  });

  it('clears with the button and with Esc', async () => {
    render(SearchBox, props);
    const box = screen.getByRole('searchbox');
    expect(screen.queryByRole('button', { name: 'Clear search' })).toBeNull();
    await fireEvent.input(box, { target: { value: 'namak' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Clear search' }));
    expect(box).toHaveValue('');
    expect(box).toHaveFocus();

    await fireEvent.input(box, { target: { value: 'surf' } });
    await fireEvent.keyDown(box, { key: 'Escape' });
    expect(box).toHaveValue('');
    await fireEvent.keyDown(box, { key: 'Escape' });
    expect(box).toHaveValue('');
  });

  it('focuses when the request number changes', async () => {
    const { rerender } = render(SearchBox, props);
    const box = screen.getByRole('searchbox');
    await rerender({ ...props, focusRequest: 1 });
    expect(box).toHaveFocus();
  });
});
