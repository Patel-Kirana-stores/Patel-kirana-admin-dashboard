import { beforeEach, describe, expect, it, vi } from 'vitest';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
import { customerDetail, customerRow, entrySaved, fail, line, overviewOf } from '../test/fixtures';

const api = {
  overview: vi.fn(), customer: vi.fn(), preview: vi.fn(), addEntry: vi.fn(), undo: vi.fn(), reverse: vi.fn(), setCustomerActive: vi.fn(),
};
vi.mock('../api/khata', async (orig) => ({ ...(await orig<typeof import('../api/khata')>()), ...api }));
const appInfo = vi.fn();
vi.mock('../api/app', () => ({ appInfo }));

const { KhataStore, PAGE, UNDO_TOAST_MS } = await import('./khata.svelte');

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

  it('previews both kinds and drops stale previews', async () => {
    const k = await opened();
    k.amount = '';
    await k.updatePreview();
    expect(api.preview).not.toHaveBeenCalled();
    let release: (v: unknown) => void = () => undefined;
    api.preview.mockImplementationOnce(() => new Promise((r) => { release = r; }));
    api.preview.mockResolvedValueOnce({ ok: true, value: { valid: true, balance: '₹0', state: 'clear', overLimit: false, advance: false } });
    k.amount = '5';
    const old = k.updatePreview();
    api.preview.mockResolvedValue({ ok: true, value: { valid: true, balance: '₹100', state: 'due', overLimit: true, advance: false } });
    k.amount = '50';
    await k.updatePreview();
    release({ ok: true, value: { valid: true, balance: 'old', state: 'due', overLimit: false, advance: false } });
    await old;
    expect(k.previews.udhaar?.balance).toBe('₹100');
    api.preview.mockResolvedValue({ ok: true, value: { valid: false, balance: '', state: '', overLimit: false, advance: false } });
    await k.updatePreview();
    expect(k.previews.received).toBeNull();
  });

  it('saves an entry with an Undo toast, and undo puts it back', async () => {
    const k = await opened();
    k.amount = '50';
    k.note = 'atta';
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved(customerDetail('c1', 'Ramesh Kumar', {}, { balance: '₹100' })) });
    expect(await k.save('udhaar')).toBe(true);
    expect(api.addEntry).toHaveBeenCalledWith('c1', 'udhaar', '50', 'atta');
    expect(k.amount).toBe('');
    expect(k.detail?.row.balance).toBe('₹100');
    expect(appInfo).toHaveBeenCalled();
    const t = last();
    expect(t).toMatchObject({ tone: 'success', text: '₹50 udhaar added for Ramesh Kumar', detail: 'Now owes ₹100' });
    expect(UNDO_TOAST_MS).toBeGreaterThan(4000);
    api.undo.mockResolvedValue({ ok: true, value: entrySaved() });
    t?.action?.run();
    await vi.waitFor(() => {
      expect(last()?.text).toBe('Entry undone');
    });
    expect(api.undo).toHaveBeenCalledWith('c1', 'e9');
  });

  it('warns when an entry crosses the credit limit, and records for another customer', async () => {
    const k = await opened();
    const other = customerDetail('c2', 'Sita', {}, { balance: '₹900' });
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved(other, { overLimit: true, canUndo: false, kind: 'received' }) });
    expect(await k.record('c2', 'received', '20', '')).toBeNull();
    expect(last()).toMatchObject({ tone: 'warning', text: '₹50 received from Sita', detail: 'Now owes ₹900 · Over the credit limit', action: null });
    expect(k.detail?.row.id).toBe('c1'); // the open customer stays
  });

  it('keeps the typed entry and shows field errors when Go refuses it', async () => {
    const k = await opened();
    k.amount = '0';
    api.addEntry.mockResolvedValue(fail('validation', { amount: 'amount_zero' }));
    expect(await k.save('udhaar')).toBe(false);
    expect(k.amount).toBe('0');
    expect(k.entryErrors).toEqual({ amount: 'amount_zero' });
    expect(last()).toMatchObject({ tone: 'error', text: 'Some fields need fixing.', detail: 'Enter an amount above zero.' });
    api.undo.mockResolvedValue(fail('rule'));
    await k.undo('c1', 'e1');
    expect(last()?.tone).toBe('error');
    const before = toasts.items.length;
    api.addEntry.mockResolvedValue(fail('locked'));
    await k.record('c1', 'udhaar', '1', '');
    expect(toasts.items.length).toBe(before); // the lock screen explains
  });

  it('reverses only after a reason and owner PIN, keeping the dialog open on a wrong PIN', async () => {
    const k = await opened();
    const l = line('e1', { note: 'chawal' });
    const done = k.reverse(l);
    const req = dialogs.current;
    expect(req?.title).toBe('Reverse entry');
    expect(req?.facts?.[0]?.[1]).toBe('Udhaar ₹50 · chawal');
    api.reverse.mockResolvedValueOnce(fail('validation', { reason: 'required' }));
    expect(await req?.check?.({ ok: true, reason: '', pin: '' })).toBe('Write a reason.');
    api.reverse.mockResolvedValueOnce(fail('wrong_pin'));
    expect(await req?.check?.({ ok: true, reason: 'typed twice', pin: '0000' })).toBe('Wrong PIN. Try again.');
    api.reverse.mockResolvedValueOnce({ ok: true, value: entrySaved(customerDetail('c1', 'Ramesh Kumar', {}, { balance: '₹0', state: 'clear' })) });
    expect(await req?.check?.({ ok: true, reason: 'typed twice', pin: '1357' })).toBeNull();
    expect(api.reverse).toHaveBeenLastCalledWith('c1', 'e1', 'typed twice', '1357');
    dialogs.answer({ ok: true, reason: 'typed twice', pin: '1357' });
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
    dialogs.answer({ ok: true, reason: '', pin: '' });
    await again;
    expect(last()?.tone).toBe('error');
    api.setCustomerActive.mockResolvedValue({ ok: true, value: customerDetail('c1', 'Ramesh Kumar', {}, { active: true }) });
    await k.setActive(true);
    expect(last()).toMatchObject({ tone: 'success', text: 'Ramesh Kumar is back in the list' });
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
