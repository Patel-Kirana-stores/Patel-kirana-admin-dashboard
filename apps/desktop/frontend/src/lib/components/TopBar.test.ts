import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import TopBar from './TopBar.svelte';

describe('TopBar', () => {
  it('always shows the store name and marks the active tab', () => {
    render(TopBar, { active: 'khata', onselect: vi.fn() });
    expect(screen.getByText('Patel Kirana Stores')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Khata' })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('button', { name: 'Prices' })).not.toHaveAttribute('aria-current');
  });

  it('reports tab clicks', async () => {
    const onselect = vi.fn();
    render(TopBar, { active: 'prices', onselect });
    await fireEvent.click(screen.getByRole('button', { name: 'Khata' }));
    expect(onselect).toHaveBeenCalledWith('khata');
  });
});
