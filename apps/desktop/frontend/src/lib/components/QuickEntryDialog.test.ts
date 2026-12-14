import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { en } from '../i18n/en';
import { customerRow, entryCheck, entrySaved, fail } from '../test/fixtures';

const api = { pick: vi.fn(), addEntry: vi.fn(), overview: vi.fn(), check: vi.fn() };
vi.mock('../api/khata', async (orig) => ({ ...(await orig<typeof import('../api/khata')>()), ...api }));
vi.mock('../api/app', () => ({ appInfo: vi.fn().mockResolvedValue({ ok: true, value: { version: '1', pendingUploads: 0 } }) }));

const { default: QuickEntryDialog } = await import('./QuickEntryDialog.svelte');

const q = en.quick;
const c = en.khata.counter;
const rows = [
  customerRow('c1', 'Ramesh Kumar', { balance: '₹50', state: 'due', note: 'Gali 3' }),
  customerRow('c2', 'Rani', { balance: '₹20', state: 'advance' }),
  customerRow('c3', 'Raju'),
];

beforeEach(() => {
  vi.clearAllMocks();
  api.pick.mockResolvedValue({ ok: true, value: rows });
  api.overview.mockResolvedValue({ ok: true, value: { metrics: {}, rows: [], counts: { all: 0, dues: 0, removed: 0 } } });
  api.check.mockResolvedValue({ ok: true, value: entryCheck({ customer: rows[1], amount: '₹30', paise: 3000 }) });
});

describe('QuickEntryDialog', () => {
  it('finds a customer by typing, then U and Enter save udhaar', async () => {
    const onclose = vi.fn();
    render(QuickEntryDialog, { onclose });
    const box = screen.getByRole('searchbox', { name: q.customer });
    await waitFor(() => {
      expect(box).toHaveFocus();
    });
    await fireEvent.input(box, { target: { value: 'ra' } });
    await waitFor(() => {
      expect(api.pick).toHaveBeenLastCalledWith('ra');
    });
    expect(await screen.findByText(q.owes('₹50'))).toBeInTheDocument();
    expect(screen.getByText(q.advance('₹20'))).toBeInTheDocument();
    expect(screen.getByText(q.settled)).toBeInTheDocument();
    expect(screen.queryByText(/Add new customer/)).toBeNull(); // quick entry only picks
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowUp' });
    expect(screen.getByRole('option', { name: /Rani/ })).toHaveAttribute('aria-selected', 'true');
    await fireEvent.keyDown(box, { key: 'Enter' });
    const amount = await screen.findByLabelText(c.amount);
    await waitFor(() => {
      expect(amount).toHaveFocus();
    });
    await fireEvent.input(amount, { target: { value: '30' } });
    await fireEvent.keyDown(amount, { key: 'u' });
    const review = await screen.findByRole('dialog', { name: en.khata.review.title });
    expect(within(review).getByText('Rani')).toBeInTheDocument();
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved() });
    await fireEvent.keyDown(within(review).getByRole('button', { name: /Save udhaar/ }), { key: 'Enter' });
    await waitFor(() => {
      expect(onclose).toHaveBeenCalled();
    });
    expect(api.addEntry).toHaveBeenCalledWith({ customerId: 'c2', kind: 'udhaar', method: '', amount: '30', note: '', entryId: 'e9', confirmed: false });
  });

  it('shows a refused amount, and Esc goes back to the name', async () => {
    const onclose = vi.fn();
    render(QuickEntryDialog, { onclose });
    await fireEvent.click(await screen.findByRole('option', { name: /Ramesh Kumar/ }));
    const amount = await screen.findByLabelText(c.amount);
    api.check.mockResolvedValue(fail('validation', { amount: 'amount_zero' }));
    await fireEvent.input(amount, { target: { value: '0' } });
    await fireEvent.keyDown(amount, { key: 'r' });
    expect(await screen.findByText(en.fields.amount_zero ?? '')).toBeInTheDocument();
    expect(api.addEntry).not.toHaveBeenCalled();
    expect(onclose).not.toHaveBeenCalled();
    await fireEvent.keyDown(amount, { key: 'Escape' }); // clears
    await fireEvent.keyDown(amount, { key: 'Escape' }); // empty: back to the name
    expect(await screen.findByRole('searchbox', { name: q.customer })).toBeInTheDocument();
  });

  it('says when nobody matches', async () => {
    api.pick.mockResolvedValue({ ok: true, value: [] });
    render(QuickEntryDialog, { onclose: vi.fn() });
    expect(await screen.findByText(en.khata.find.noCustomers)).toBeInTheDocument();
  });
});
