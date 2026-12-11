import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { en } from '../i18n/en';
import { customerRow, entrySaved, fail } from '../test/fixtures';

const api = { pick: vi.fn(), addEntry: vi.fn(), overview: vi.fn() };
vi.mock('../api/khata', async (orig) => ({ ...(await orig<typeof import('../api/khata')>()), ...api }));
vi.mock('../api/app', () => ({ appInfo: vi.fn().mockResolvedValue({ ok: true, value: { version: '1', pendingUploads: 0 } }) }));

const { default: QuickEntryDialog } = await import('./QuickEntryDialog.svelte');

const q = en.quick;
const rows = [
  customerRow('c1', 'Ramesh Kumar', { balance: '₹50', state: 'due', note: 'Gali 3' }),
  customerRow('c2', 'Rani', { balance: '₹20', state: 'advance' }),
  customerRow('c3', 'Raju'),
];

beforeEach(() => {
  vi.clearAllMocks();
  api.pick.mockResolvedValue({ ok: true, value: rows });
  api.overview.mockResolvedValue({ ok: true, value: { metrics: {}, rows: [], counts: { all: 0, dues: 0, removed: 0 } } });
});

describe('QuickEntryDialog', () => {
  it('finds a customer by typing, takes an amount and saves Udhaar with U', async () => {
    const onclose = vi.fn();
    render(QuickEntryDialog, { onclose });
    const box = screen.getByRole('combobox', { name: q.customer });
    expect(box).toHaveFocus();
    await fireEvent.input(box, { target: { value: 'ra' } });
    await waitFor(() => {
      expect(api.pick).toHaveBeenLastCalledWith('ra');
    });
    expect(await screen.findByText(q.owes('₹50'))).toBeInTheDocument();
    expect(screen.getByText(q.advance('₹20'))).toBeInTheDocument();
    expect(screen.getByText(q.settled)).toBeInTheDocument();
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowUp' });
    expect(screen.getByRole('option', { name: /Rani/ })).toHaveAttribute('aria-selected', 'true');
    await fireEvent.keyDown(box, { key: 'Enter' });
    const amount = await screen.findByLabelText(en.khata.entry.amount);
    await waitFor(() => {
      expect(amount).toHaveFocus();
    });
    await fireEvent.input(amount, { target: { value: '30' } });
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved() });
    await fireEvent.keyDown(amount, { key: 'u' });
    await waitFor(() => {
      expect(onclose).toHaveBeenCalled();
    });
    expect(api.addEntry).toHaveBeenCalledWith('c2', 'udhaar', '30', '');
  });

  it('saves Received with R, shows a refused amount, and goes back with Backspace', async () => {
    const onclose = vi.fn();
    render(QuickEntryDialog, { onclose });
    await fireEvent.click(await screen.findByRole('option', { name: /Ramesh Kumar/ }));
    const amount = await screen.findByLabelText(en.khata.entry.amount);
    api.addEntry.mockResolvedValue(fail('validation', { amount: 'amount_zero' }));
    await fireEvent.keyDown(amount, { key: 'r' });
    expect(await screen.findByRole('alert')).toHaveTextContent(en.fields.amount_zero ?? '');
    expect(api.addEntry).toHaveBeenCalledWith('c1', 'received', '', '');
    expect(onclose).not.toHaveBeenCalled();
    await fireEvent.click(screen.getByRole('button', { name: /Received/ }));
    await fireEvent.keyDown(amount, { key: 'Enter', shiftKey: true });
    await fireEvent.keyDown(amount, { key: 'Backspace' });
    expect(await screen.findByRole('combobox', { name: q.customer })).toBeInTheDocument();
  });

  it('says when nobody matches', async () => {
    api.pick.mockResolvedValue({ ok: true, value: [] });
    render(QuickEntryDialog, { onclose: vi.fn() });
    expect(await screen.findByText(q.noMatch)).toBeInTheDocument();
  });
});
