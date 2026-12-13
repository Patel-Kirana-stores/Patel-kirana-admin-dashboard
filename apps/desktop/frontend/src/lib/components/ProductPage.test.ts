import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
import { detail, fail } from '../test/fixtures';

const SHELVES = [
  {
    key: 'staples', label: 'Staples', labelMr: 'किराणा', count: 3,
    subs: [{ key: 'rice', label: 'Rice and poha', labelMr: 'तांदूळ', count: 2 }, { key: 'dal', label: 'Dal and pulses', labelMr: '', count: 1 }],
  },
  { key: 'other', label: 'Other', labelMr: '', count: 0, subs: [] },
];
const RICE = { key: 'rice', group: 'staples', label: 'Staples › Rice and poha' };
const api = { product: vi.fn(), save: vi.fn(), markChecked: vi.fn(), suggest: vi.fn(), shelves: vi.fn() };
vi.mock('../api/catalog', async (orig) => ({ ...(await orig<typeof import('../api/catalog')>()), ...api }));

const { default: ProductPage } = await import('./ProductPage.svelte');

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
  api.product.mockResolvedValue({ ok: true, value: detail('p1') });
  api.shelves.mockResolvedValue({ ok: true, value: SHELVES });
  api.suggest.mockImplementation((name: string) =>
    Promise.resolve({ ok: true, value: /rice/i.test(name) ? RICE : { key: '', group: '', label: '' } }),
  );
});

const name = () => screen.getByLabelText('Product name');

describe('ProductPage', () => {
  it('opens a product, focuses the name and keeps its history behind a link', async () => {
    render(ProductPage, { id: 'p1', onclose: vi.fn(), onchanged: vi.fn() });
    await waitFor(() => {
      expect(name()).toHaveValue('Tata Salt');
    });
    expect(name()).toHaveFocus();
    expect(screen.getByRole('heading', { name: 'Edit product' })).toBeInTheDocument();
    expect(screen.getByText('Price checked 3 days ago')).toBeInTheDocument();
    expect(screen.queryByText('Added at ₹28')).toBeNull();
    await fireEvent.click(screen.getByRole('button', { name: 'Price history (1)' }));
    expect(screen.getByText('Added at ₹28')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Mark price checked' })).toBeInTheDocument();
  });

  it('suggests the shelf while a new product is typed, and saves with Ctrl+S', async () => {
    const onclose = vi.fn();
    const onchanged = vi.fn();
    render(ProductPage, { id: '', name: 'namak', onclose, onchanged });
    await waitFor(() => {
      expect(name()).toHaveValue('namak');
    });
    expect(screen.getByRole('heading', { name: 'Add product' })).toBeInTheDocument();
    expect(screen.getByText('Not sorted yet')).toBeInTheDocument();
    await fireEvent.input(name(), { target: { value: 'India Gate Basmati Rice' } });
    await waitFor(() => {
      expect(screen.getByText('Staples › Rice and poha')).toBeInTheDocument();
    });
    expect(screen.getByText('Suggested from similar products')).toBeInTheDocument();
    api.save.mockResolvedValueOnce(fail('validation', { selling: 'required' }));
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true });
    await waitFor(() => {
      expect(screen.getByText('Required.')).toBeInTheDocument();
    });
    expect(api.save).toHaveBeenCalledWith('', expect.objectContaining({ category: 'rice' }));
    expect(onclose).not.toHaveBeenCalled();
    api.save.mockResolvedValueOnce({ ok: true, value: detail('p9', { name: 'India Gate Basmati Rice' }) });
    await fireEvent.click(screen.getByRole('button', { name: 'Save product' }));
    await waitFor(() => {
      expect(onclose).toHaveBeenCalledOnce();
    });
    expect(toasts.items.at(-1)).toMatchObject({ tone: 'success', text: 'India Gate Basmati Rice added' });
    expect(onchanged).toHaveBeenCalled();
  });

  it('picks a shelf in two steps, and then stops suggesting', async () => {
    render(ProductPage, { id: '', name: 'Sona Masoori', onclose: vi.fn(), onchanged: vi.fn() });
    await waitFor(() => {
      expect(name()).toHaveValue('Sona Masoori');
    });
    await fireEvent.click(screen.getByRole('button', { name: 'Choose category' }));
    const dialog = await screen.findByRole('dialog', { name: 'Choose a category' });
    expect(dialog).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: /^Staples/ }));
    expect(screen.getByRole('dialog', { name: 'Where in Staples?' })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: /^Rice and poha/ }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(screen.getByText('Staples › Rice and poha')).toBeInTheDocument();
    expect(screen.queryByText('Suggested from similar products')).toBeNull();
    await fireEvent.input(name(), { target: { value: 'Sona Masoori Dal' } });
    expect(screen.getByText('Staples › Rice and poha')).toBeInTheDocument();
  });

  it('starts on the shelf being browsed', async () => {
    render(ProductPage, { id: '', name: '', category: 'staples', categoryLabel: 'Staples', onclose: vi.fn(), onchanged: vi.fn() });
    await waitFor(() => {
      expect(screen.getByText('Staples')).toBeInTheDocument();
    });
    await fireEvent.input(name(), { target: { value: 'Basmati rice' } });
    await waitFor(() => {
      expect(screen.getByText('Staples › Rice and poha')).toBeInTheDocument();
    });
    await fireEvent.input(name(), { target: { value: 'Kitchen towel' } });
    await waitFor(() => {
      expect(screen.getByText('Staples')).toBeInTheDocument();
    });
  });

  it('asks before discarding unsaved changes on Esc or Cancel', async () => {
    const onclose = vi.fn();
    render(ProductPage, { id: 'p1', onclose, onchanged: vi.fn() });
    await waitFor(() => {
      expect(name()).toHaveValue('Tata Salt');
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
    await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    await waitFor(() => {
      expect(dialogs.current).not.toBeNull();
    });
    dialogs.answer({ ok: true, reason: '' });
    await waitFor(() => {
      expect(onclose).toHaveBeenCalledOnce();
    });
  });

  it('goes back at once when nothing changed, and marks prices checked', async () => {
    const onclose = vi.fn();
    render(ProductPage, { id: 'p1', onclose, onchanged: vi.fn() });
    await waitFor(() => {
      expect(name()).toHaveValue('Tata Salt');
    });
    api.markChecked.mockResolvedValue({ ok: true, value: detail('p1') });
    await fireEvent.click(screen.getByRole('button', { name: 'Mark price checked' }));
    await waitFor(() => {
      expect(toasts.items.at(-1)?.tone).toBe('success');
    });
    await fireEvent.click(screen.getByRole('button', { name: /Products/ }));
    await waitFor(() => {
      expect(onclose).toHaveBeenCalledOnce();
    });
  });
});
