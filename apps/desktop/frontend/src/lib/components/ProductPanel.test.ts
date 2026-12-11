import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
import { detail, fail } from '../test/fixtures';

const api = { product: vi.fn(), save: vi.fn(), markChecked: vi.fn() };
vi.mock('../api/catalog', async (orig) => ({ ...(await orig<typeof import('../api/catalog')>()), ...api }));

const { default: ProductPanel } = await import('./ProductPanel.svelte');

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
  api.product.mockResolvedValue({ ok: true, value: detail('p1') });
});

describe('ProductPanel', () => {
  it('opens a product with its history and focuses the name', async () => {
    render(ProductPanel, { id: 'p1', onclose: vi.fn(), onchanged: vi.fn() });
    await waitFor(() => {
      expect(screen.getByLabelText('Name')).toHaveValue('Tata Salt');
    });
    expect(screen.getByLabelText('Name')).toHaveFocus();
    expect(screen.getByRole('heading', { name: 'Edit product' })).toBeInTheDocument();
    expect(screen.getByText('Added at ₹28')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Mark price checked' })).toBeInTheDocument();
  });

  it('saves with Ctrl+S and shows field errors', async () => {
    const onchanged = vi.fn();
    render(ProductPanel, { id: '', name: 'namak', onclose: vi.fn(), onchanged });
    await waitFor(() => {
      expect(screen.getByLabelText('Name')).toHaveValue('namak');
    });
    expect(screen.getByRole('heading', { name: 'Add product' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Mark price checked' })).toBeNull();
    api.save.mockResolvedValueOnce(fail('validation', { selling: 'required' }));
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true });
    await waitFor(() => {
      expect(screen.getByText('Required.')).toBeInTheDocument();
    });
    api.save.mockResolvedValueOnce({ ok: true, value: detail('p9', { name: 'namak' }) });
    await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(toasts.items.at(-1)).toMatchObject({ tone: 'success', text: 'namak added' });
    });
    expect(onchanged).toHaveBeenCalled();
    expect(screen.getByRole('heading', { name: 'Edit product' })).toBeInTheDocument();
  });

  it('asks before discarding unsaved changes on Esc', async () => {
    const onclose = vi.fn();
    render(ProductPanel, { id: 'p1', onclose, onchanged: vi.fn() });
    await waitFor(() => {
      expect(screen.getByLabelText('Name')).toHaveValue('Tata Salt');
    });
    await fireEvent.input(screen.getByLabelText('Selling price'), { target: { value: '31' } });
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(dialogs.current?.title).toBe('Discard unsaved changes?');
    await fireEvent.keyDown(window, { key: 'Escape' }); // the open dialog owns Esc
    dialogs.cancel(); // Keep editing
    await waitFor(() => {
      expect(dialogs.current).toBeNull();
    });
    expect(onclose).not.toHaveBeenCalled();
    await fireEvent.click(screen.getByRole('button', { name: 'Close' }));
    await waitFor(() => {
      expect(dialogs.current).not.toBeNull();
    });
    dialogs.answer({ ok: true, reason: '', pin: '' });
    await waitFor(() => {
      expect(onclose).toHaveBeenCalledOnce();
    });
  });

  it('closes at once when nothing changed, and marks prices checked', async () => {
    const onclose = vi.fn();
    render(ProductPanel, { id: 'p1', onclose, onchanged: vi.fn() });
    await waitFor(() => {
      expect(screen.getByLabelText('Name')).toHaveValue('Tata Salt');
    });
    api.markChecked.mockResolvedValue({ ok: true, value: detail('p1') });
    await fireEvent.click(screen.getByRole('button', { name: 'Mark price checked' }));
    await waitFor(() => {
      expect(toasts.items.at(-1)?.tone).toBe('success');
    });
    await fireEvent.keyDown(window, { key: 'Escape' });
    await waitFor(() => {
      expect(onclose).toHaveBeenCalledOnce();
    });
  });
});
