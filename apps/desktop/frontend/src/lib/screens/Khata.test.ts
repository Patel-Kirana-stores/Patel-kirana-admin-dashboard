import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { en } from '../i18n/en';
import { customerDetail, customerRow, entrySaved, fail, line, overviewOf } from '../test/fixtures';

const api = {
  overview: vi.fn(), customer: vi.fn(), preview: vi.fn(), addEntry: vi.fn(), undo: vi.fn(), reverse: vi.fn(),
  setCustomerActive: vi.fn(), addCustomer: vi.fn(), updateCustomer: vi.fn(), addOpening: vi.fn(), pick: vi.fn(),
};
vi.mock('../api/khata', async (orig) => ({ ...(await orig<typeof import('../api/khata')>()), ...api }));
vi.mock('../api/app', () => ({ appInfo: vi.fn().mockResolvedValue({ ok: true, value: { version: '1', pendingUploads: 0 } }) }));

const { default: Khata } = await import('./Khata.svelte');
const { khata } = await import('../stores/khata.svelte');
const { me } = await import('../stores/me.svelte');
const { toasts } = await import('../feedback/toasts.svelte');
const { dialogs } = await import('../feedback/dialogs.svelte');

const t = en.khata;
const rows = [
  customerRow('c1', 'Ramesh Kumar', { balance: '₹50', state: 'due', dueDays: 2, phone: '98765 43210', limit: '₹40', overLimit: true }),
  customerRow('c2', 'Sita Devi', { balance: '₹20', state: 'advance', note: 'Gali 3' }),
  customerRow('c3', 'Mohan', { active: false }),
];

beforeEach(async () => {
  vi.clearAllMocks();
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
  me.set({ id: 'o1', name: 'Ramesh', role: 'owner' });
  await khata.select(null);
  khata.query = { text: '', filter: 'all', sort: 'name' };
  api.overview.mockResolvedValue({ ok: true, value: overviewOf(rows) });
  api.customer.mockResolvedValue({ ok: true, value: customerDetail('c1', 'Ramesh Kumar', { lines: [line('e1', { canUndo: true }), line('e0', { kind: 'received', increase: false, inCloud: true, state: 'advance', note: 'cash' })], totalLines: 3 }, rows[0]) });
  api.preview.mockResolvedValue({ ok: true, value: { valid: true, balance: '₹150', state: 'due', overLimit: true, advance: false } });
});

async function openRamesh(): Promise<void> {
  render(Khata);
  await fireEvent.click(await screen.findByRole('option', { name: /Ramesh Kumar/ }));
  await screen.findByRole('heading', { name: 'Ramesh Kumar' });
}

describe('Khata screen', () => {
  it('shows the figures, the customer list and an empty pane', async () => {
    render(Khata);
    expect(await screen.findByText(t.metrics.due)).toBeInTheDocument();
    expect(screen.getByText(t.metrics.dueHint(1))).toBeInTheDocument();
    expect(screen.getByText(t.pickCustomer)).toBeInTheDocument();
    const list = screen.getByRole('listbox', { name: t.customersHeading });
    expect(within(list).getAllByRole('option')).toHaveLength(3);
    expect(within(list).getByText(t.dueFor(2))).toBeInTheDocument();
    expect(within(list).getByText(t.advance)).toBeInTheDocument();
    expect(within(list).getByText(t.removedBadge)).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('tab', { name: /Dues/ }));
    expect(api.overview).toHaveBeenLastCalledWith({ text: '', filter: 'dues', sort: 'amount' });
    await fireEvent.change(screen.getByLabelText(t.sortLabel), { target: { value: 'oldest' } });
    expect(api.overview).toHaveBeenLastCalledWith({ text: '', filter: 'dues', sort: 'oldest' });
    await fireEvent.click(screen.getByText(t.metrics.due));
    expect(api.overview).toHaveBeenLastCalledWith({ text: '', filter: 'dues', sort: 'amount' });
  });

  it('searches, moves with arrows and opens with Enter', async () => {
    render(Khata);
    const box = await screen.findByRole('searchbox', { name: t.searchLabel });
    await fireEvent.input(box, { target: { value: 'ra' } });
    await waitFor(() => {
      expect(api.overview).toHaveBeenLastCalledWith({ text: 'ra', filter: 'all', sort: 'name' });
    });
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowUp' });
    await fireEvent.keyDown(box, { key: 'Enter' });
    expect(await screen.findByRole('heading', { name: 'Ramesh Kumar' })).toBeInTheDocument();
    expect(api.customer).toHaveBeenCalledWith('c1', 100);
  });

  it('offers to add a customer named after the search when nothing matches', async () => {
    api.overview.mockResolvedValue({ ok: true, value: overviewOf([]) });
    render(Khata);
    const box = await screen.findByRole('searchbox', { name: t.searchLabel });
    await fireEvent.input(box, { target: { value: 'Gopal' } });
    expect(await screen.findByText(t.noMatch)).toBeInTheDocument();
    await fireEvent.keyDown(box, { key: 'Enter' });
    const dialog = await screen.findByRole('dialog', { name: t.customerDialog.addTitle });
    expect(within(dialog).getByLabelText(t.customerDialog.name)).toHaveValue('Gopal');
    expect(within(dialog).getByLabelText(new RegExp(t.customerDialog.limit))).toBeInTheDocument();
    api.addCustomer.mockResolvedValueOnce(fail('validation', { phone: 'phone_taken' }));
    await fireEvent.click(within(dialog).getByRole('button', { name: t.customerDialog.add }));
    expect(await within(dialog).findByText(en.fields.phone_taken ?? '')).toBeInTheDocument();
    api.addCustomer.mockResolvedValueOnce({ ok: true, value: customerDetail('c9', 'Gopal', { lines: [] }) });
    await fireEvent.click(within(dialog).getByRole('button', { name: t.customerDialog.add }));
    expect(await screen.findByRole('heading', { name: 'Gopal' })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(toasts.items.at(-1)?.text).toBe(t.toasts.customerAdded('Gopal'));
    expect(screen.getByText(t.ledger.empty)).toBeInTheDocument();
  });

  it('shows the balance, ledger and previews, and saves Udhaar with Enter, Received with Shift+Enter', async () => {
    await openRamesh();
    expect(screen.getAllByText(new RegExp(t.overLimit))).toHaveLength(2); // list row and pane
    expect(screen.getByText(t.ledger.by('Ramesh'))).toBeInTheDocument();
    expect(screen.getByText('cash · by Ramesh')).toBeInTheDocument();
    expect(screen.getByRole('img', { name: t.ledger.inCloud })).toBeInTheDocument();
    const amount = screen.getByLabelText(t.entry.amount);
    await waitFor(() => {
      expect(amount).toHaveFocus();
    });
    await fireEvent.click(screen.getByRole('button', { name: t.entry.chip(50) }));
    await fireEvent.click(screen.getByRole('button', { name: t.entry.chip(20) }));
    expect(amount).toHaveValue('70');
    expect(await screen.findAllByText(t.entry.after('₹150', 'due'))).toHaveLength(2);
    expect(screen.getByText(new RegExp(t.entry.overLimit('₹40')))).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: t.entry.addNote }));
    await fireEvent.input(screen.getByLabelText(t.entry.note), { target: { value: 'atta' } });
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved(customerDetail('c1', 'Ramesh Kumar', {}, rows[0])) });
    await fireEvent.keyDown(amount, { key: 'Enter' });
    await waitFor(() => {
      expect(api.addEntry).toHaveBeenCalledWith('c1', 'udhaar', '70', 'atta');
    });
    await waitFor(() => {
      expect(amount).toHaveValue('');
    });
    await fireEvent.input(amount, { target: { value: '20' } });
    await fireEvent.keyDown(amount, { key: 'Enter', shiftKey: true });
    await waitFor(() => {
      expect(api.addEntry).toHaveBeenLastCalledWith('c1', 'received', '20', '');
    });
    api.addEntry.mockResolvedValue(fail('validation', { amount: 'amount_zero' }));
    await fireEvent.input(amount, { target: { value: '0' } });
    await fireEvent.click(screen.getByRole('button', { name: t.entry.udhaar }));
    expect(await screen.findByText(en.fields.amount_zero ?? '')).toBeInTheDocument();
  });

  it('undoes a fresh entry and reverses an older one from the ledger', async () => {
    await openRamesh();
    api.undo.mockResolvedValue({ ok: true, value: entrySaved() });
    await fireEvent.click(screen.getByRole('button', { name: t.ledger.undo }));
    await waitFor(() => {
      expect(api.undo).toHaveBeenCalledWith('c1', 'e1');
    });
    await fireEvent.click(screen.getByRole('button', { name: t.ledger.reverse }));
    expect(dialogs.current?.title).toBe(t.reverseDialog.title);
    dialogs.cancel();
  });

  it('lets the owner edit, add an opening balance and remove a customer', async () => {
    await openRamesh();
    await fireEvent.click(screen.getByRole('button', { name: t.edit }));
    const edit = await screen.findByRole('dialog', { name: t.customerDialog.editTitle });
    expect(within(edit).getByLabelText(t.customerDialog.name)).toHaveValue('Ramesh Kumar');
    api.updateCustomer.mockResolvedValue({ ok: true, value: customerDetail('c1', 'Ramesh K.', {}, { ...rows[0], name: 'Ramesh K.' }) });
    await fireEvent.input(within(edit).getByLabelText(t.customerDialog.name), { target: { value: 'Ramesh K.' } });
    await fireEvent.click(within(edit).getByRole('button', { name: t.customerDialog.save }));
    expect(await screen.findByRole('heading', { name: 'Ramesh K.' })).toBeInTheDocument();
    expect(api.updateCustomer).toHaveBeenCalledWith('c1', expect.objectContaining({ name: 'Ramesh K.' }));

    await fireEvent.click(screen.getByRole('button', { name: t.opening }));
    const opening = await screen.findByRole('dialog', { name: t.openingDialog.title });
    await fireEvent.click(within(opening).getByLabelText(t.openingDialog.advance));
    await fireEvent.input(within(opening).getByLabelText(t.openingDialog.amount), { target: { value: '500' } });
    api.addOpening.mockResolvedValueOnce(fail('rule'));
    await fireEvent.click(within(opening).getByRole('button', { name: t.openingDialog.save }));
    await waitFor(() => {
      expect(toasts.items.at(-1)?.tone).toBe('error');
    });
    api.addOpening.mockResolvedValueOnce({ ok: true, value: entrySaved(customerDetail('c1', 'Ramesh K.', { hasOpening: true }, { balance: '₹500', state: 'advance' })) });
    await fireEvent.click(within(opening).getByRole('button', { name: t.openingDialog.save }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(api.addOpening).toHaveBeenLastCalledWith('c1', true, '500', '');
    expect(screen.queryByRole('button', { name: t.opening })).toBeNull();

    await fireEvent.click(screen.getByRole('button', { name: t.remove }));
    expect(dialogs.current?.title).toBe(t.removeDialog.title('Ramesh K.'));
    dialogs.cancel();
  });

  it('hides owner actions from a helper and blocks entries for a removed customer', async () => {
    me.set({ id: 'h1', name: 'Sunil', role: 'helper' });
    api.customer.mockResolvedValue({ ok: true, value: customerDetail('c3', 'Mohan', {}, { active: false }) });
    render(Khata);
    await fireEvent.click(await screen.findByRole('option', { name: /Mohan/ }));
    await screen.findByRole('heading', { name: /Mohan/ });
    expect(screen.queryByRole('button', { name: t.edit })).toBeNull();
    expect(screen.getByText(t.entry.removed)).toBeInTheDocument();
    expect(screen.queryByLabelText(t.entry.amount)).toBeNull();
  });
});
