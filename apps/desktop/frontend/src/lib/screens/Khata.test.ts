import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { en } from '../i18n/en';
import { customerDetail, customerRow, entryCheck, entrySaved, fail, line, overviewOf, warning } from '../test/fixtures';

const api = {
  overview: vi.fn(), customer: vi.fn(), check: vi.fn(), similar: vi.fn(), addEntry: vi.fn(), undo: vi.fn(), reverse: vi.fn(),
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
const f = t.find;
const c = t.counter;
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
  api.check.mockImplementation((f: { amount: string; kind: string }) =>
    Promise.resolve({ ok: true, value: entryCheck({ amount: `₹${f.amount}`, paise: Number(f.amount) * 100, kind: f.kind }) }));
  api.similar.mockResolvedValue({ ok: true, value: [] });
  api.pick.mockResolvedValue({ ok: true, value: rows.slice(0, 2) });
});

async function openRamesh(): Promise<HTMLElement> {
  render(Khata);
  await fireEvent.click(await screen.findByRole('option', { name: /Ramesh Kumar/ }));
  await screen.findByRole('heading', { name: 'Ramesh Kumar' });
  return screen.getByLabelText(c.amount);
}

async function openFullKhata(): Promise<void> {
  await openRamesh();
  await fireEvent.click(screen.getByRole('button', { name: c.fullKhata(3) }));
  await screen.findByRole('button', { name: t.ledger.reverse });
}

describe('Khata screen', () => {
  it('starts at one name box with a few recent customers, not a list of everyone', async () => {
    render(Khata);
    const box = await screen.findByRole('searchbox', { name: f.label });
    await waitFor(() => {
      expect(box).toHaveFocus();
    });
    expect(api.pick).toHaveBeenCalledWith('');
    expect(await screen.findByText(f.recent)).toBeInTheDocument();
    expect(screen.getAllByRole('option')).toHaveLength(2);
    expect(screen.queryByRole('listbox', { name: t.customersHeading })).toBeNull();
    expect(await screen.findByRole('button', { name: f.collect('₹50', 1) })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: f.all(3) })).toBeInTheDocument();
  });

  it('types a name and Enter opens the amount step straight away', async () => {
    render(Khata);
    const box = await screen.findByRole('searchbox', { name: f.label });
    await fireEvent.input(box, { target: { value: 'ra' } });
    await waitFor(() => {
      expect(api.pick).toHaveBeenLastCalledWith('ra');
    });
    expect(await screen.findByText(f.matches)).toBeInTheDocument();
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowDown' });
    await fireEvent.keyDown(box, { key: 'ArrowUp' });
    await fireEvent.keyDown(box, { key: 'ArrowUp' });
    expect(screen.getByRole('option', { name: /Ramesh Kumar/ })).toHaveAttribute('aria-selected', 'true');
    await fireEvent.keyDown(box, { key: 'Enter' });
    expect(await screen.findByRole('heading', { name: 'Ramesh Kumar' })).toBeInTheDocument();
    expect(api.customer).toHaveBeenCalledWith('c1', 100);
    await waitFor(() => {
      expect(screen.getByLabelText(c.amount)).toHaveFocus();
    });
    expect(screen.getByText('Last entries')).toBeInTheDocument();
  });

  it('offers to add a new customer named after what was typed', async () => {
    render(Khata);
    const box = await screen.findByRole('searchbox', { name: f.label });
    api.pick.mockResolvedValue({ ok: true, value: [] });
    await fireEvent.input(box, { target: { value: 'Gopal' } });
    expect(await screen.findByText(f.none)).toBeInTheDocument();
    expect(screen.getByRole('option', { name: f.add('Gopal') })).toHaveAttribute('aria-selected', 'true');
    await fireEvent.keyDown(box, { key: 'Enter' });
    const dialog = await screen.findByRole('dialog', { name: t.customerDialog.addTitle });
    expect(within(dialog).getByLabelText(t.customerDialog.name)).toHaveValue('Gopal');
    expect(within(dialog).getByRole('button', { name: en.feedback.closeDialog })).toBeInTheDocument();
    api.addCustomer.mockResolvedValueOnce(fail('validation', { phone: 'phone_taken' }));
    await fireEvent.click(within(dialog).getByRole('button', { name: t.customerDialog.add }));
    expect(await within(dialog).findByText(en.fields.phone_taken ?? '')).toBeInTheDocument();
    api.addCustomer.mockResolvedValueOnce({ ok: true, value: customerDetail('c9', 'Gopal', { lines: [] }) });
    await fireEvent.click(within(dialog).getByRole('button', { name: t.customerDialog.add }));
    expect(await screen.findByRole('heading', { name: 'Gopal' })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(toasts.items.at(-1)?.text).toBe(t.toasts.customerAdded('Gopal'));
    expect(screen.getByText(c.noEntries)).toBeInTheDocument();
  });

  it('runs the counter on keys: amount, U, Enter saves, back to the name box', async () => {
    const amount = await openRamesh();
    await waitFor(() => {
      expect(amount).toHaveFocus();
    });
    await fireEvent.keyDown(amount, { key: 'ArrowUp' });
    await fireEvent.keyDown(amount, { key: 'ArrowUp', shiftKey: true });
    await fireEvent.keyDown(amount, { key: 'ArrowUp', shiftKey: true });
    await fireEvent.keyDown(amount, { key: 'ArrowDown' });
    await fireEvent.keyDown(amount, { key: 'ArrowDown', shiftKey: true });
    await fireEvent.keyDown(amount, { key: 'ArrowUp' });
    await fireEvent.keyDown(amount, { key: 'ArrowUp' });
    await fireEvent.keyDown(amount, { key: 'ArrowUp' });
    await fireEvent.keyDown(amount, { key: 'ArrowUp' });
    await fireEvent.keyDown(amount, { key: 'ArrowUp' });
    expect(amount).toHaveValue('150');
    expect(screen.getByText('One hundred fifty rupees')).toBeInTheDocument();
    await fireEvent.input(screen.getByLabelText(c.note), { target: { value: 'atta' } });
    await fireEvent.keyDown(amount, { key: 'u' });
    const review = await screen.findByRole('dialog', { name: t.review.title });
    expect(within(review).getByText(t.review.udhaar)).toBeInTheDocument();
    expect(within(review).getByText('₹150')).toBeInTheDocument();
    expect(api.addEntry).not.toHaveBeenCalled();
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved(customerDetail('c1', 'Ramesh Kumar', {}, rows[0])) });
    const save = within(review).getByRole('button', { name: /Save udhaar/ });
    await fireEvent.keyDown(save, { key: 'Enter' });
    await fireEvent.keyDown(save, { key: 'Enter', repeat: true });
    await waitFor(() => {
      expect(api.addEntry).toHaveBeenCalledWith({ customerId: 'c1', kind: 'udhaar', method: '', amount: '150', note: 'atta', entryId: 'e9', confirmed: false });
    });
    expect(api.addEntry).toHaveBeenCalledTimes(1);
    const box = await screen.findByRole('searchbox', { name: f.label });
    await waitFor(() => {
      expect(box).toHaveFocus();
    });
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('asks for U or R when Enter is pressed alone, and holds a risky payment for Ctrl+Enter', async () => {
    const amount = await openRamesh();
    await fireEvent.input(amount, { target: { value: '1500' } });
    await fireEvent.keyDown(amount, { key: 'Enter' });
    expect(screen.getByRole('alert')).toHaveTextContent(c.choose);
    await fireEvent.keyDown(screen.getByLabelText(c.note), { key: 'Enter' });
    expect(screen.queryByRole('dialog')).toBeNull();
    api.check.mockResolvedValue({ ok: true, value: entryCheck({ kind: 'received', amount: '₹1,500', paise: 150000, warnings: [warning('advance', { advance: '₹1,450' })] }) });
    await fireEvent.click(screen.getByRole('button', { name: /Payment received/ }));
    let review = await screen.findByRole('dialog', { name: t.review.title });
    expect(within(review).getByText(t.warnings.advance('₹1,450'))).toBeInTheDocument();
    await fireEvent.keyDown(within(review).getByRole('button', { name: /Save anyway/ }), { key: 'Enter' });
    expect(await within(review).findByText(t.review.nudge)).toBeInTheDocument();
    expect(api.addEntry).not.toHaveBeenCalled();
    await fireEvent.click(within(review).getByRole('button', { name: /Back/ }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(amount).toHaveValue('1500');
    await fireEvent.keyDown(amount, { key: 'R' });
    review = await screen.findByRole('dialog', { name: t.review.title });
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved(customerDetail('c1', 'Ramesh Kumar', {}, rows[0]), { kind: 'received' }) });
    // A payment is cash unless the check says UPI (the U key, or the radio).
    expect(await screen.findByRole('radio', { name: 'Cash' })).toBeChecked();
    await fireEvent.keyDown(screen.getByRole('dialog'), { key: 'u' });
    expect(screen.getByRole('radio', { name: 'UPI' })).toBeChecked();
    await fireEvent.keyDown(screen.getByRole('dialog'), { key: 'c' });
    await fireEvent.click(screen.getByRole('radio', { name: 'UPI' }));
    await fireEvent.keyDown(within(review).getByRole('button', { name: /Save anyway/ }), { key: 'Enter', ctrlKey: true });
    await waitFor(() => {
      expect(api.addEntry).toHaveBeenCalledWith(expect.objectContaining({ kind: 'received', method: 'upi', amount: '1500', confirmed: true }));
    });
  });

  it('shows a refused amount in place; Esc clears, then goes back to the name box', async () => {
    const amount = await openRamesh();
    await fireEvent.keyDown(amount, { key: 'u' });
    expect(await screen.findByText(en.fields.required ?? '')).toBeInTheDocument();
    api.check.mockResolvedValue(fail('validation', { amount: 'amount_zero' }));
    await fireEvent.input(amount, { target: { value: '0' } });
    await fireEvent.click(screen.getByRole('button', { name: /Udhaar given/ }));
    expect(await screen.findByText(en.fields.amount_zero ?? '')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
    await fireEvent.keyDown(amount, { key: 'Escape' });
    expect(amount).toHaveValue('');
    await fireEvent.keyDown(amount, { key: 'Escape' });
    expect(await screen.findByRole('searchbox', { name: f.label })).toBeInTheDocument();
  });

  it('goes back with the arrow button', async () => {
    await openRamesh();
    await fireEvent.click(screen.getByRole('button', { name: c.back }));
    expect(await screen.findByRole('searchbox', { name: f.label })).toBeInTheDocument();
  });

  it('stops a namesake: open the existing customer, or add a different one with a note', async () => {
    render(Khata);
    await fireEvent.click(await screen.findByRole('button', { name: t.addCustomer }));
    const dialog = await screen.findByRole('dialog', { name: t.customerDialog.addTitle });
    api.similar.mockResolvedValue({ ok: true, value: [rows[0]] });
    await fireEvent.input(within(dialog).getByLabelText(t.customerDialog.name), { target: { value: 'ramesh kumar' } });
    expect(await within(dialog).findByText(t.customerDialog.similarTitle)).toBeInTheDocument();
    await fireEvent.click(within(dialog).getByRole('button', { name: t.customerDialog.add }));
    expect(api.addCustomer).not.toHaveBeenCalled(); // the first Enter stops at the warning
    const different = within(dialog).getByRole('button', { name: t.customerDialog.addDifferent });
    api.addCustomer.mockResolvedValueOnce(fail('validation', { note: 'note_needed' }));
    await fireEvent.click(different);
    expect(api.addCustomer).toHaveBeenCalledWith(expect.objectContaining({ name: 'ramesh kumar', confirmSimilar: true }));
    expect(await within(dialog).findByText(en.fields.note_needed ?? '')).toBeInTheDocument();
    await fireEvent.click(within(dialog).getByRole('button', { name: t.customerDialog.open }));
    expect(await screen.findByRole('heading', { name: 'Ramesh Kumar' })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(api.customer).toHaveBeenCalledWith('c1', 100);
  });

  it('opens the full khata to undo or reverse, and Esc comes back to the amount', async () => {
    await openFullKhata();
    expect(screen.getByText(t.ledger.by('Ramesh'))).toBeInTheDocument();
    expect(screen.getByText('cash · by Ramesh')).toBeInTheDocument();
    expect(screen.getByRole('img', { name: t.ledger.inCloud })).toBeInTheDocument();
    api.undo.mockResolvedValue({ ok: true, value: entrySaved() });
    await fireEvent.click(screen.getByRole('button', { name: t.ledger.undo }));
    await waitFor(() => {
      expect(api.undo).toHaveBeenCalledWith('c1', 'e1');
    });
    await fireEvent.click(screen.getByRole('button', { name: t.ledger.reverse }));
    expect(dialogs.current?.title).toBe(t.reverseDialog.title);
    dialogs.cancel();
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(await screen.findByLabelText(c.amount)).toBeInTheDocument();
  });

  it('lets the owner edit, add an opening balance and remove a customer', async () => {
    await openFullKhata();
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

  it('lists every customer on its own step, with filters', async () => {
    render(Khata);
    await fireEvent.click(await screen.findByRole('button', { name: f.collect('₹50', 1) }));
    expect(api.overview).toHaveBeenLastCalledWith({ text: '', filter: 'dues', sort: 'amount' });
    const list = await screen.findByRole('listbox', { name: t.customersHeading });
    expect(within(list).getAllByRole('option')).toHaveLength(3);
    expect(within(list).getByText(t.dueFor(2))).toBeInTheDocument();
    expect(within(list).getByText(t.removedBadge)).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('tab', { name: /All/ }));
    expect(api.overview).toHaveBeenLastCalledWith({ text: '', filter: 'all', sort: 'amount' });
    await fireEvent.change(screen.getByLabelText(t.sortLabel), { target: { value: 'oldest' } });
    expect(api.overview).toHaveBeenLastCalledWith({ text: '', filter: 'all', sort: 'oldest' });
    await fireEvent.click(screen.getByRole('button', { name: t.backToSearch }));
    expect(await screen.findByRole('searchbox', { name: f.label })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: f.all(3) }));
    await fireEvent.click(await screen.findByRole('option', { name: /Ramesh Kumar/ }));
    expect(await screen.findByRole('heading', { name: 'Ramesh Kumar' })).toBeInTheDocument();
  });

  it('hides owner actions from a helper and blocks entries for a removed customer', async () => {
    me.set({ id: 'h1', name: 'Sunil', role: 'helper' });
    api.customer.mockResolvedValue({ ok: true, value: customerDetail('c3', 'Mohan', { totalLines: 1 }, { active: false }) });
    render(Khata);
    await fireEvent.click(await screen.findByRole('button', { name: f.all(3) }));
    await fireEvent.click(await screen.findByRole('option', { name: /Mohan/ }));
    await screen.findByRole('heading', { name: /Mohan/ });
    expect(screen.getByText(t.entry.removed)).toBeInTheDocument();
    expect(screen.queryByLabelText(c.amount)).toBeNull();
    await fireEvent.click(screen.getByRole('button', { name: c.fullKhata(1) }));
    expect(screen.queryByRole('button', { name: t.edit })).toBeNull();
  });
});
