import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import Sidebar from './Sidebar.svelte';

const base = { active: 'prices' as const, onselect: vi.fn(), pendingUploads: 0, person: 'Ramesh', role: 'owner' };

describe('Sidebar', () => {
  it('shows the logo, the person and where the data is', () => {
    render(Sidebar, base);
    expect(screen.getByRole('img', { name: 'Patel Kirana Stores' })).toBeInTheDocument();
    expect(screen.getByText('Ramesh')).toBeInTheDocument();
    expect(screen.getByText('Owner')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('All changes saved On this laptop');
  });

  it('marks the active page and reports clicks', async () => {
    const onselect = vi.fn();
    render(Sidebar, { ...base, active: 'khata', onselect });
    expect(screen.getByRole('button', { name: /^Khata/ })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('button', { name: /^Prices/ })).not.toHaveAttribute('aria-current');
    await fireEvent.click(screen.getByRole('button', { name: /^Prices/ }));
    expect(onselect).toHaveBeenCalledWith('prices');
  });

  it('counts changes waiting to upload, and hides an unknown person', () => {
    render(Sidebar, { ...base, pendingUploads: 3, person: '' });
    expect(screen.getByRole('status')).toHaveTextContent('3 changes to upload Cloud sync is not set up yet');
    expect(screen.queryByText('Owner')).toBeNull();
  });
});
