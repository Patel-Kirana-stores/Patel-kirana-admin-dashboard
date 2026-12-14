import { beforeEach, describe, expect, it, vi } from 'vitest';
import { toasts } from '../feedback/toasts.svelte';
import { entryCheck, entrySaved, fail, ruleFail, warning } from '../test/fixtures';

const api = { check: vi.fn(), addEntry: vi.fn(), overview: vi.fn(), customer: vi.fn() };
vi.mock('../api/khata', async (orig) => ({ ...(await orig<typeof import('../api/khata')>()), ...api }));
vi.mock('../api/app', () => ({ appInfo: vi.fn().mockResolvedValue({ ok: true, value: { version: '1', pendingUploads: 0 } }) }));

const { EntryDraft, paiseOf, plainOf, sanitizeAmount } = await import('./entry.svelte');

beforeEach(() => {
  vi.clearAllMocks();
  toasts.clear();
  api.check.mockResolvedValue({ ok: true, value: entryCheck() });
  api.overview.mockResolvedValue({ ok: true, value: { metrics: {}, rows: [], counts: { all: 0, dues: 0, removed: 0 } } });
});

function draft(): InstanceType<typeof EntryDraft> {
  const d = new EntryDraft();
  d.setCustomer('c1');
  return d;
}

describe('amount helpers', () => {
  it('keep digits and one point', () => {
    expect(sanitizeAmount('₹1,200')).toBe('1200');
    expect(sanitizeAmount('12.5.0')).toBe('12.50');
    expect(sanitizeAmount('12o')).toBe('12');
    expect(sanitizeAmount('1234567890123')).toHaveLength(12);
  });

  it('read and write paise', () => {
    expect(paiseOf('')).toBe(0);
    expect(paiseOf('120')).toBe(12000);
    expect(paiseOf('12.5')).toBe(1250);
    expect(paiseOf('12.')).toBe(1200);
    expect(paiseOf('1.234')).toBeNull();
    expect(plainOf(12000)).toBe('120');
    expect(plainOf(1205)).toBe('12.05');
  });
});

describe('EntryDraft', () => {
  it('steps the amount with arrows, never below zero or above the limit', () => {
    const d = draft();
    d.bump(10);
    d.bump(10);
    expect(d.amount).toBe('20');
    d.bump(100);
    expect(d.amount).toBe('120');
    d.bump(-500);
    expect(d.amount).toBe('');
    d.setAmount('12.50');
    d.bump(10);
    expect(d.amount).toBe('22.50');
    d.setAmount('999995');
    d.bump(100);
    expect(d.amount).toBe('1000000');
    d.setAmount('1.');
    d.amount = '1.234'; // unreadable: arrows leave it alone
    d.bump(10);
    expect(d.amount).toBe('1.234');
  });

  it('asks Go about what is typed, dropping stale answers', async () => {
    const d = draft();
    let release: (v: unknown) => void = () => undefined;
    api.check.mockImplementationOnce(() => new Promise((r) => { release = r; }));
    d.setAmount('5');
    api.check.mockResolvedValue({ ok: true, value: entryCheck({ amount: '₹50' }) });
    d.setAmount('50');
    await vi.waitFor(() => {
      expect(d.live?.amount).toBe('₹50');
    });
    release({ ok: true, value: entryCheck({ amount: 'stale' }) });
    await Promise.resolve();
    expect(d.live?.amount).toBe('₹50');
    expect(api.check).toHaveBeenLastCalledWith({ customerId: 'c1', kind: 'udhaar', amount: '50', note: '' });
    d.setKind('received');
    expect(api.check).toHaveBeenLastCalledWith({ customerId: 'c1', kind: 'received', amount: '50', note: '' });
    d.setKind('received'); // no change, no call
    expect(api.check).toHaveBeenCalledTimes(3);
    api.check.mockResolvedValue(fail('validation', { amount: 'too_many_decimals' }));
    d.setAmount('1.234');
    await vi.waitFor(() => {
      expect(d.live).toBeNull();
    });
    d.setAmount('');
    expect(d.live).toBeNull();
  });

  it('starts fresh, back on Udhaar, for another customer', () => {
    const d = draft();
    d.setKind('received');
    d.setAmount('40');
    d.setNote('cash');
    d.setCustomer('c1'); // same customer keeps it
    expect(d.amount).toBe('40');
    d.setCustomer('c2');
    expect([d.kind, d.amount, d.note, d.live, d.review]).toEqual(['udhaar', '', '', null, null]);
  });

  it('opens a review only for a valid entry', async () => {
    const d = draft();
    expect(await d.openReview()).toBe(false);
    expect(d.errors).toEqual({ amount: 'required' });
    api.check.mockResolvedValue(fail('validation', { amount: 'amount_zero' }));
    d.setAmount('0');
    expect(await d.openReview()).toBe(false);
    expect(d.errors).toEqual({ amount: 'amount_zero' });
    api.check.mockResolvedValue(ruleFail('customer_removed'));
    expect(await d.openReview()).toBe(false);
    expect(toasts.items.at(-1)?.text).toBe('This customer was removed. Bring them back first.');
    api.check.mockResolvedValue({ ok: true, value: entryCheck() });
    d.setAmount('50');
    d.setNote('atta');
    expect(await d.openReview()).toBe(true);
    expect(api.check).toHaveBeenLastCalledWith({ customerId: 'c1', kind: 'udhaar', amount: '50', note: 'atta' });
    expect(await d.openReview()).toBe(false); // already open
    d.closeReview();
    expect(d.review).toBeNull();
    expect(await new EntryDraft().openReview()).toBe(false); // no customer
  });

  it('saves a clean review with the review’s ID, once', async () => {
    const d = draft();
    d.setAmount('50');
    await d.openReview();
    let finish: (v: unknown) => void = () => undefined;
    api.addEntry.mockImplementationOnce(() => new Promise((r) => { finish = r; }));
    const first = d.confirm(false);
    expect(await d.confirm(false)).toBeNull(); // a second Enter while saving
    finish({ ok: true, value: entrySaved() });
    expect(await first).toMatchObject({ entryId: 'e9' });
    expect(api.addEntry).toHaveBeenCalledTimes(1);
    expect(api.addEntry).toHaveBeenCalledWith({ customerId: 'c1', kind: 'udhaar', method: '', amount: '50', note: '', entryId: 'e9', confirmed: false });
    expect([d.amount, d.review]).toEqual(['', null]);
    expect(await d.confirm(false)).toBeNull(); // nothing open
  });

  it('needs Ctrl+Enter for warnings: Enter only nudges', async () => {
    const d = draft();
    api.check.mockResolvedValue({ ok: true, value: entryCheck({ warnings: [warning('unusual', { typical: '₹120' })] }) });
    d.setAmount('1200');
    await d.openReview();
    expect(await d.confirm(false)).toBeNull();
    expect(await d.confirm(false)).toBeNull();
    expect(d.nudge).toBe(2);
    expect(api.addEntry).not.toHaveBeenCalled();
    api.addEntry.mockResolvedValue({ ok: true, value: entrySaved() });
    expect(await d.confirm(true)).not.toBeNull();
    expect(api.addEntry).toHaveBeenCalledWith(expect.objectContaining({ amount: '1200', confirmed: true }));
  });

  it('re-reviews when Go finds new warnings at save time, and keeps the entry on other failures', async () => {
    const d = draft();
    d.setAmount('50');
    await d.openReview();
    api.addEntry.mockResolvedValueOnce(ruleFail('needs_confirm'));
    api.check.mockResolvedValue({ ok: true, value: entryCheck({ warnings: [warning('duplicate', { minutes: 0 })], entryId: 'e10' }) });
    expect(await d.confirm(false)).toBeNull();
    expect(d.review?.entryId).toBe('e10');
    expect(d.review?.warnings[0]?.code).toBe('duplicate');
    api.addEntry.mockResolvedValueOnce(fail('storage_unavailable'));
    expect(await d.confirm(true)).toBeNull();
    expect(d.amount).toBe('50');
    expect(toasts.items.at(-1)?.tone).toBe('error');
  });
});
