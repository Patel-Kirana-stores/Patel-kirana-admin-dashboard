import { beforeEach, describe, expect, it, vi } from 'vitest';

const m = vi.hoisted(() => ({
  check: vi.fn(),
  addEntry: vi.fn(),
  addCustomer: vi.fn(),
  refresh: vi.fn(),
  reload: vi.fn(),
  success: vi.fn(),
  khata: { selectedId: null as string | null },
}));

vi.mock('../api/khata', () => ({
  check: m.check,
  addEntry: m.addEntry,
  addCustomer: m.addCustomer,
  emptyCustomer: (name: string) => ({ name }),
}));
vi.mock('../stores/khata.svelte', () => ({ khata: Object.assign(m.khata, { refresh: m.refresh, reload: m.reload }) }));
vi.mock('../feedback/toasts.svelte', () => ({ toasts: { success: m.success } }));

import { VoiceCheck } from './check.svelte';

const row = (id: string, name: string) => ({ id, name, phone: '9876543210', note: '', balance: '₹0', state: 'settled', dueDays: 0, overLimit: false, limit: '', active: true });
const entry = (over: object = {}) => ({ customerId: '', query: 'Ramesh', amount: '50', kind: 'udhaar', method: '', choices: [], ...over });
const ok = <T>(value: T) => ({ ok: true, value });

beforeEach(() => {
  vi.clearAllMocks();
  m.khata.selectedId = null;
  let n = 0;
  m.check.mockImplementation(() => Promise.resolve(ok({ entryId: `e${++n}`, warnings: [] })));
  m.addEntry.mockResolvedValue(ok({}));
});

describe('VoiceCheck', () => {
  it('needs a customer, an amount and a kind before saving', async () => {
    const c = new VoiceCheck('x', [entry({ choices: [row('c1', 'Ramesh Kumar'), row('c3', 'Ramesh Patel')] }), entry({ customerId: 'c2', choices: [row('c2', 'Sunita')], amount: '', kind: '' })]);
    expect(c.open?.query).toBe('Ramesh');
    expect(await c.save()).toBe(false);
    expect(c.rows.map((r) => r.error)).toEqual(['Choose the customer', 'Say or type the amount']);
    const [first, second] = c.rows;
    if (!first || !second) throw new Error('rows');
    c.edit(first, { customer: row('c3', 'Ramesh Patel') });
    c.edit(second, { amount: '20' });
    expect(await c.save()).toBe(false);
    expect(second.error).toBe('Udhaar or payment?');
    c.edit(second, { kind: 'received', method: 'upi' });
    expect(await c.save()).toBe(true);
    expect(m.addEntry).toHaveBeenNthCalledWith(1, expect.objectContaining({ customerId: 'c3', kind: 'udhaar', method: '', amount: '50', entryId: 'e1', confirmed: false }));
    expect(m.addEntry).toHaveBeenNthCalledWith(2, expect.objectContaining({ customerId: 'c2', kind: 'received', method: 'upi', amount: '20', entryId: 'e2' }));
    expect(m.success).toHaveBeenCalledWith('2 entries saved');
    expect(m.refresh).toHaveBeenCalled();
    expect(c.rows).toHaveLength(0);
  });

  it('adds a new customer heard by name', async () => {
    m.addCustomer.mockResolvedValue(ok({ row: row('c9', 'Mohan') }));
    const c = new VoiceCheck('x', [entry({ query: 'Mohan' })]);
    const r = c.rows[0];
    if (!r) throw new Error('row');
    await c.addNew(r);
    expect(m.addCustomer).toHaveBeenCalledWith({ name: 'Mohan' });
    expect(r.customer?.id).toBe('c9');
    m.addCustomer.mockResolvedValue({ ok: false, code: 'validation', fields: {} });
    await c.addNew(r);
    expect(r.error).not.toBe('');
  });

  it('shows warnings once, then saves on the second press', async () => {
    m.check.mockResolvedValue(ok({ entryId: 'e1', warnings: [{ code: 'over_limit', limit: '₹500' }] }));
    m.khata.selectedId = 'c2';
    const c = new VoiceCheck('x', [entry({ customerId: 'c2', choices: [row('c2', 'Sunita')] })]);
    expect(await c.save()).toBe(false);
    expect(c.lookedTwice).toBe(true);
    expect(c.rows[0]?.warnings).toHaveLength(1);
    expect(m.addEntry).not.toHaveBeenCalled();
    expect(await c.save()).toBe(true);
    expect(m.check).toHaveBeenCalledTimes(1);
    expect(m.addEntry).toHaveBeenCalledWith(expect.objectContaining({ confirmed: true, entryId: 'e1' }));
    expect(m.reload).toHaveBeenCalled();
  });

  it('a changed row is checked again', async () => {
    const c = new VoiceCheck('x', [entry({ customerId: 'c2', choices: [row('c2', 'Sunita')] })]);
    m.addEntry.mockResolvedValueOnce({ ok: false, code: 'rule', rule: 'needs_confirm' });
    expect(await c.save()).toBe(false);
    const r = c.rows[0];
    if (!r) throw new Error('row');
    c.edit(r, { amount: '60' });
    expect(r.entryId).toBe('');
    expect(await c.save()).toBe(true);
    expect(m.check).toHaveBeenCalledTimes(2);
  });

  it('keeps the rows not yet saved when one fails', async () => {
    const c = new VoiceCheck('x', [entry({ customerId: 'c1', choices: [row('c1', 'A')] }), entry({ customerId: 'c2', choices: [row('c2', 'B')] })]);
    m.addEntry.mockResolvedValueOnce(ok({})).mockResolvedValueOnce({ ok: false, code: 'internal' });
    expect(await c.save()).toBe(false);
    expect(c.rows.map((r) => r.customer?.id)).toEqual(['c2']);
    expect(c.rows[0]?.error).not.toBe('');
    expect(m.success).toHaveBeenCalledWith('1 entry saved');
  });

  it('a failed check stops before saving anything', async () => {
    m.check.mockResolvedValue({ ok: false, code: 'validation', fields: { amount: 'too_big' } });
    const c = new VoiceCheck('x', [entry({ customerId: 'c1', choices: [row('c1', 'A')] })]);
    expect(await c.save()).toBe(false);
    expect(m.addEntry).not.toHaveBeenCalled();
    c.remove(c.rows[0] ?? ({} as never));
    expect(await c.save()).toBe(false);
  });
});
