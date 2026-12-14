import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Shelf } from '../api/catalog';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
import { fail } from '../test/fixtures';

const api = { shelves: vi.fn(), saveCategory: vi.fn(), deleteCategory: vi.fn() };
vi.mock('../api/catalog', async (orig) => ({ ...(await orig<typeof import('../api/catalog')>()), ...api }));

const { default: CategoryManager } = await import('./CategoryManager.svelte');
const { shelves } = await import('../stores/shelves.svelte');

const grocery: Shelf = {
  key: 'g', label: 'Grocery', labelMr: 'किराणा', count: 3,
  subs: [{ key: 'r', label: 'Rice', labelMr: 'तांदूळ', count: 2 }],
};

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
  shelves.items = [grocery];
});

const open = () => {
  const onchanged = vi.fn();
  render(CategoryManager, { onchanged, onclose: vi.fn() });
  return onchanged;
};
const field = () => screen.getByRole('textbox', { name: 'New category' });

describe('CategoryManager', () => {
  it('lists categories in both languages and adds one with Enter', async () => {
    const onchanged = open();
    await waitFor(() => {
      expect(field()).toHaveFocus();
    });
    expect(screen.getByText('Grocery')).toBeInTheDocument();
    expect(screen.getByText('तांदूळ')).toBeInTheDocument();
    expect(screen.getByText('3 products')).toBeInTheDocument();
    api.saveCategory.mockResolvedValueOnce({ ok: true, value: [grocery] });
    await fireEvent.input(field(), { target: { value: 'Snacks' } });
    await fireEvent.submit(screen.getByRole('form', { name: 'New category' }));
    await waitFor(() => {
      expect(toasts.items.at(-1)?.text).toBe('Snacks added');
    });
    expect(api.saveCategory).toHaveBeenCalledWith('', '', 'Snacks', '');
    expect(onchanged).toHaveBeenCalledOnce();
    await waitFor(() => {
      expect(field()).toHaveValue(''); // ready for the next one
    });
  });

  it('shows a refused name under its field and keeps what was typed', async () => {
    const onchanged = open();
    api.saveCategory.mockResolvedValueOnce(fail('validation', { name: 'category_duplicate' }));
    await fireEvent.input(field(), { target: { value: 'Grocery' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Add' }));
    expect(await screen.findByText('There is already a category with this name here.')).toBeInTheDocument();
    expect(field()).toHaveValue('Grocery');
    expect(onchanged).not.toHaveBeenCalled();
    expect(toasts.items).toHaveLength(0);
    api.saveCategory.mockResolvedValueOnce(fail('storage_unavailable'));
    await fireEvent.click(screen.getByRole('button', { name: 'Add' }));
    await waitFor(() => {
      expect(toasts.items.at(-1)?.tone).toBe('error');
    });
  });

  it('adds a subcategory and renames, one form at a time, and Esc cancels', async () => {
    open();
    await fireEvent.click(screen.getByRole('button', { name: 'Add a subcategory to Grocery' }));
    const sub = screen.getByRole('textbox', { name: 'New subcategory of Grocery' });
    await waitFor(() => {
      expect(sub).toHaveFocus(); // though the button that opened it had focus
    });
    await fireEvent.keyDown(sub, { key: 'Escape' });
    expect(screen.queryByRole('textbox', { name: 'New subcategory of Grocery' })).toBeNull();

    api.saveCategory.mockResolvedValue({ ok: true, value: [grocery] });
    await fireEvent.click(screen.getByRole('button', { name: 'Add a subcategory to Grocery' }));
    await fireEvent.input(screen.getByRole('textbox', { name: 'New subcategory of Grocery' }), { target: { value: 'Dal' } });
    await fireEvent.submit(screen.getByRole('form', { name: 'New subcategory of Grocery' }));
    await waitFor(() => {
      expect(api.saveCategory).toHaveBeenCalledWith('', 'g', 'Dal', '');
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Rename Rice' }));
    const renaming = screen.getByRole('textbox', { name: 'Rename Rice' });
    expect(renaming).toHaveValue('Rice');
    await waitFor(() => {
      expect(renaming).toHaveFocus();
    });
    await fireEvent.input(renaming, { target: { value: 'Rice and poha' } });
    await fireEvent.submit(screen.getByRole('form', { name: 'Rename Rice' }));
    await waitFor(() => {
      expect(api.saveCategory).toHaveBeenLastCalledWith('r', 'g', 'Rice and poha', 'तांदूळ');
    });
    await waitFor(() => {
      expect(toasts.items.at(-1)?.text).toBe('Rice and poha saved');
    });
  });

  it('asks before deleting, and says what happens to the products', async () => {
    const onchanged = open();
    await fireEvent.click(screen.getByRole('button', { name: 'Delete Grocery' }));
    expect(dialogs.current?.title).toBe('Delete Grocery?');
    expect(dialogs.current?.body).toBe('Its subcategory goes too. 3 products stay in the shop, as not sorted.');
    dialogs.cancel();
    expect(api.deleteCategory).not.toHaveBeenCalled();

    api.deleteCategory.mockResolvedValueOnce(fail('not_found'));
    await fireEvent.click(screen.getByRole('button', { name: 'Delete Rice' }));
    dialogs.answer({ ok: true, reason: '' });
    await waitFor(() => {
      expect(toasts.items.at(-1)?.text).toBe('That item no longer exists.');
    });

    api.deleteCategory.mockResolvedValueOnce({ ok: true, value: [] });
    await fireEvent.click(screen.getByRole('button', { name: 'Delete Grocery' }));
    dialogs.answer({ ok: true, reason: '' });
    await waitFor(() => {
      expect(screen.getByText(/No categories yet/)).toBeInTheDocument();
    });
    expect(toasts.items.at(-1)?.text).toBe('Grocery deleted');
    expect(onchanged).toHaveBeenCalledOnce();
  });
});
