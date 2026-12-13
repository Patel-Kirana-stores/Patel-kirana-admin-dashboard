import { beforeEach, describe, expect, it, vi } from 'vitest';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
import { en } from '../i18n/en';
import { customerDetail, customerRow, entrySaved, fail, line, overviewOf, ruleFail } from '../test/fixtures';

const api = {
  overview: vi.fn(), customer: vi.fn(), addEntry: vi.fn(), undo: vi.fn(), reverse: vi.fn(), setCustomerActive: vi.fn(),
};
vi.mock('../api/khata', async (orig) => ({ ...(await orig<typeof import('../api/khata')>()), ...api }));
const appInfo = vi.fn();
vi.mock('../api/app', () => ({ appInfo }));

const { KhataStore, PAGE, UNDO_TOAST_MS, UNDO_WINDOW_MS } = await import('./khata.svelte');

const form = (extra = {}) => ({ customerId: 'c1', kind: 'udhaar' as const, method: '' as const, amount: '50', note: 'atta', entryId: 'e9', confirmed: false, ...extra });

const last = () => toasts.items.at(-1);

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
  api.overview.mockResolvedValue({ ok: true, value: overviewOf([customerRow('c1', 'Ramesh Kumar')]) });
  api.customer.mockResolvedValue({ ok: true, value: customerDetail() });
  appInfo.mockResolvedValue({ ok: true, value: { version: '1', pendingUploads: 1 } });
});

async function opened(): Promise<InstanceType<typeof KhataStore>> {
  const k = new KhataStore();
  await k.refresh();
  await k.select('c1');
  return k;
}

describe('KhataStore', () => {
  it('lists customers, filters and opens one', async () => {
    const k = await opened();
    expect(k.overview?.rows).toHaveLength(1);
    expect(api.customer).toHaveBeenCalledWith('c1', PAGE);
    expect(k.detail?.row.name).toBe('Ramesh Kumar');
    k.setQuery({ filter: 'dues' });
    expect(api.overview).toHaveBeenLastCalledWith({ text: '', filter: 'dues', sort: 'name' });
    await k.select('c1'); // already open: no second load
    expect(api.customer).toHaveBeenCalledTimes(1);
    await k.showMore();
    expect(api.customer).toHaveBeenLastCalledWith('c1', PAGE * 2);
    await k.select(null);
    expect(k.detail).toBeNull();
  });

  it('saves an entry with an Undo toast, remembers it for Ctrl+Z, and undo puts it back', async () => {
    const k = await opened();
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved(customerDetail('c1', 'Ramesh Kumar', {}, { balance: '₹100' })) });
    const r = await k.record(form());
    expect(r.ok).toBe(true);
    expect(api.addEntry).toHaveBeenCalledWith(form());
    expect(k.detail?.row.balance).toBe('₹100');
    expect(appInfo).toHaveBeenCalled();
    expect(k.lastSaved).toMatchObject({ customerId: 'c1', entryId: 'e9', kind: 'udhaar', amount: '₹50', name: 'Ramesh Kumar' });
    const t = last();
    expect(t).toMatchObject({ tone: 'success', text: '₹50 udhaar added for Ramesh Kumar', detail: 'Now owes ₹100 · Ctrl+Z to undo' });
    expect(UNDO_TOAST_MS).toBeGreaterThan(4000);
    api.undo.mockResolvedValue({ ok: true, value: entrySaved() });
    t?.action?.run();
    await vi.waitFor(() => {
      expect(last()?.text).toBe('Entry undone');
    });
    expect(api.undo).toHaveBeenCalledWith('c1', 'e9');
    expect(k.lastSaved).toBeNull();
  });

  it('warns when an entry crosses the credit limit, and records for another customer', async () => {
    const k = await opened();
    const other = customerDetail('c2', 'Sita', {}, { balance: '₹900' });
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved(other, { overLimit: true, canUndo: false, kind: 'received' }) });
    expect((await k.record(form({ customerId: 'c2', kind: 'received' }))).ok).toBe(true);
    expect(last()).toMatchObject({ tone: 'warning', text: '₹50 received from Sita', detail: 'Now owes ₹900 · Over the credit limit', action: null });
    expect(k.detail?.row.id).toBe('c1'); // the open customer stays
    expect(k.lastSaved).toBeNull(); // nothing this person can undo
  });

  it('toasts refusals, but leaves needs_confirm and locked to others', async () => {
    const k = await opened();
    api.addEntry.mockResolvedValue(fail('validation', { amount: 'amount_zero' }));
    expect((await k.record(form({ amount: '0' }))).ok).toBe(false);
    expect(last()).toMatchObject({ tone: 'error', text: 'Some fields need fixing.', detail: 'Enter an amount above zero.' });
    api.undo.mockResolvedValue(fail('rule'));
    await k.undo('c1', 'e1');
    expect(last()?.tone).toBe('error');
    const before = toasts.items.length;
    api.addEntry.mockResolvedValue(fail('locked'));
    await k.record(form());
    api.addEntry.mockResolvedValue(ruleFail('needs_confirm'));
    await k.record(form());
    expect(toasts.items.length).toBe(before);
  });

  it('Ctrl+Z asks before undoing the last entry, and says when there is nothing to undo', async () => {
    const k = await opened();
    await k.undoLast();
    expect(last()).toMatchObject({ tone: 'info', text: 'Nothing to undo' });
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved() });
    await k.record(form());
    const asking = k.undoLast();
    expect(dialogs.current?.title).toBe('Undo the last entry?');
    expect(dialogs.current?.facts).toEqual([['Customer', 'Ramesh Kumar'], ['Entry', 'Udhaar ₹50']]);
    dialogs.cancel();
    await asking;
    expect(api.undo).not.toHaveBeenCalled();
    api.undo.mockResolvedValue({ ok: true, value: entrySaved() });
    const again = k.undoLast();
    dialogs.answer({ ok: true, reason: '' });
    await again;
    expect(api.undo).toHaveBeenCalledWith('c1', 'e9');
    // Past the window, Go would refuse: don't even ask.
    await k.record(form());
    if (k.lastSaved) k.lastSaved.at -= UNDO_WINDOW_MS + 1;
    await k.undoLast();
    expect(dialogs.current).toBeNull();
    expect(last()?.text).toBe('Nothing to undo');
  });

  it('reverses only after a reason, keeping the dialog open when Go refuses', async () => {
    const k = await opened();
    const l = line('e1', { note: 'chawal' });
    const done = k.reverse(l);
    const req = dialogs.current;
    expect(req?.title).toBe('Reverse entry');
    expect(req?.facts?.[0]?.[1]).toBe('Udhaar ₹50 · chawal');
    api.reverse.mockResolvedValueOnce(fail('validation', { reason: 'required' }));
    expect(await req?.check?.({ ok: true, reason: '' })).toBe('Write a reason.');
    api.reverse.mockResolvedValueOnce(fail('forbidden'));
    expect(await req?.check?.({ ok: true, reason: 'typed twice' })).toBe(en.errors.forbidden);
    api.reverse.mockResolvedValueOnce({ ok: true, value: entrySaved(customerDetail('c1', 'Ramesh Kumar', {}, { balance: '₹0', state: 'clear' })) });
    expect(await req?.check?.({ ok: true, reason: 'typed twice' })).toBeNull();
    expect(api.reverse).toHaveBeenLastCalledWith('c1', 'e1', 'typed twice');
    dialogs.answer({ ok: true, reason: 'typed twice' });
    await done;
    expect(last()).toMatchObject({ tone: 'success', text: '₹50 entry reversed', detail: 'Khata settled' });
  });

  it('does nothing when the reversal is cancelled', async () => {
    const k = await opened();
    const done = k.reverse(line('e1'));
    dialogs.cancel();
    await done;
    expect(api.reverse).not.toHaveBeenCalled();
    await new KhataStore().reverse(line('e1')); // nothing open
    expect(dialogs.current).toBeNull();
  });

  it('asks before removing a customer, and restores without asking', async () => {
    const k = await opened();
    const removing = k.setActive(false);
    expect(dialogs.current?.tone).toBe('danger');
    dialogs.cancel();
    await removing;
    expect(api.setCustomerActive).not.toHaveBeenCalled();
    api.setCustomerActive.mockResolvedValue(fail('rule'));
    const again = k.setActive(false);
    dialogs.answer({ ok: true, reason: '' });
    await again;
    expect(last()?.tone).toBe('error');
    api.setCustomerActive.mockResolvedValue({ ok: true, value: customerDetail('c1', 'Ramesh Kumar', {}, { active: true }) });
    await k.setActive(true);
    expect(last()).toMatchObject({ tone: 'success', text: 'Ramesh Kumar is back in the list' });
  });

  it('reloads the full khata when opened, and after an undo that came too late', async () => {
    const k = await opened();
    expect(api.customer).toHaveBeenCalledTimes(1);
    k.openHistory();
    expect(k.view).toBe('history');
    await vi.waitFor(() => {
      expect(api.customer).toHaveBeenCalledTimes(2);
    });
    api.undo.mockResolvedValueOnce(ruleFail('undo_expired'));
    await k.undo('c1', 'e1');
    expect(last()?.text).toBe(en.rules.undo_expired);
    expect(api.customer).toHaveBeenCalledTimes(3);
    api.undo.mockResolvedValueOnce(fail('storage_unavailable'));
    await k.undo('c1', 'e1');
    expect(api.customer).toHaveBeenCalledTimes(3);
  });

  it('does not open the full khata with no customer', () => {
    const k = new KhataStore();
    k.openHistory();
    expect(k.view).not.toBe('history');
    expect(api.customer).not.toHaveBeenCalled();
  });

  it('toasts load failures', async () => {
    api.overview.mockResolvedValue(fail('storage_unavailable'));
    const k = new KhataStore();
    await k.refresh();
    expect(last()?.tone).toBe('error');
    api.customer.mockResolvedValue(fail('not_found'));
    await k.select('gone');
    expect(last()?.text).toBe('That item no longer exists.');
  });
});
