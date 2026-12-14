import { beforeEach, describe, expect, it, vi } from 'vitest';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
import { detail, fail } from '../test/fixtures';

const api = { product: vi.fn(), save: vi.fn(), markChecked: vi.fn(), suggest: vi.fn() };
vi.mock('../api/catalog', async (orig) => ({ ...(await orig<typeof import('../api/catalog')>()), ...api }));

const { ProductEditor } = await import('./editor.svelte');

const last = () => toasts.items[toasts.items.length - 1];

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
});

describe('ProductEditor', () => {
  it('starts a new product from the searched name and asks before discarding changes', async () => {
    const ed = new ProductEditor(vi.fn());
    await ed.open('', 'namak');
    expect(ed.form.name).toBe('namak');
    expect(ed.dirty).toBe(false);
    expect(await ed.requestClose()).toBe(true);
    ed.form.selling = '28';
    expect(ed.dirty).toBe(true);
    const keep = ed.requestClose();
    expect(dialogs.current?.title).toBe('Discard unsaved changes?');
    dialogs.cancel();
    expect(await keep).toBe(false);
    const discard = ed.requestClose();
    dialogs.answer({ ok: true, reason: '' });
    expect(await discard).toBe(true);
  });

  it('loads, saves and shows a success toast', async () => {
    const changed = vi.fn();
    const ed = new ProductEditor(changed);
    api.product.mockResolvedValue({ ok: true, value: detail('p1') });
    await ed.open('p1');
    expect(ed.form.selling).toBe('28');
    ed.form.selling = '30';
    api.save.mockResolvedValue({ ok: true, value: detail('p1', { selling: '30' }) });
    expect(await ed.save()).toBe(true);
    expect(api.save).toHaveBeenCalledWith('p1', expect.objectContaining({ selling: '30' }));
    expect(last()?.tone).toBe('success');
    expect(last()?.text).toContain('Tata Salt');
    expect(ed.dirty).toBe(false);
    expect(changed).toHaveBeenCalled();
  });

  it('shows field errors from Go and an error toast', async () => {
    const ed = new ProductEditor(vi.fn());
    await ed.open('');
    api.save.mockResolvedValue(fail('validation', { selling: 'required' }));
    expect(await ed.save()).toBe(false);
    expect(ed.errors).toEqual({ selling: 'required' });
    expect(last()?.tone).toBe('error');
    expect(last()?.text).toBe('Some fields need fixing.');
  });

  it('marks the price checked, and reports a refusal', async () => {
    const changed = vi.fn();
    const ed = new ProductEditor(changed);
    await ed.markChecked(); // nothing open yet
    expect(api.markChecked).not.toHaveBeenCalled();
    api.product.mockResolvedValue({ ok: true, value: detail('p1') });
    await ed.open('p1');
    api.markChecked.mockResolvedValue({ ok: true, value: detail('p1') });
    await ed.markChecked();
    expect(last()?.tone).toBe('success');
    expect(changed).toHaveBeenCalled();
    api.markChecked.mockResolvedValue(fail('forbidden'));
    await ed.markChecked();
    expect(last()?.text).toBe('Only the owner can do this.');
  });

  it('reports a product that is gone', async () => {
    const ed = new ProductEditor(vi.fn());
    api.product.mockResolvedValue(fail('not_found'));
    await ed.open('gone');
    expect(last()?.text).toBe('That item no longer exists.');
  });

  it('offers a shelf for a saved product without one, and does not change it unasked', async () => {
    const ed = new ProductEditor(vi.fn());
    api.product.mockResolvedValue({ ok: true, value: detail('p1') });
    api.suggest.mockResolvedValue({ ok: true, value: { key: 'staples/sugar-salt', group: 'staples', label: 'Staples › Sugar, salt and jaggery' } });
    await ed.open('p1');
    ed.suggestOnChange('Tata Salt');
    await vi.waitFor(() => {
      expect(ed.offer?.key).toBe('staples/sugar-salt');
    });
    expect(ed.form.category).toBe('');
    expect(ed.dirty).toBe(false);
    ed.suggestOnChange('Tata Salt'); // same identity: no new ask
    expect(api.suggest).toHaveBeenCalledOnce();
    ed.useOffer();
    expect(ed.form.category).toBe('staples/sugar-salt');
    expect(ed.placeSource).toBe('chosen');
    expect(ed.offer).toBeNull();
    ed.useOffer(); // nothing left to use
    expect(ed.placeLabel).toBe('Staples › Sugar, salt and jaggery');
  });

  it('never asks for a saved product that has a shelf, and drops a guess the owner overtook', async () => {
    const ed = new ProductEditor(vi.fn());
    api.product.mockResolvedValue({ ok: true, value: detail('p1', { category: 'staples/sugar-salt' }) });
    await ed.open('p1');
    expect(ed.placeLabel).toBe('Staples › Sugar, salt and jaggery');
    await ed.suggest();
    expect(api.suggest).not.toHaveBeenCalled();

    const fresh = new ProductEditor(vi.fn());
    await fresh.open('', 'Basmati');
    let answer: (v: unknown) => void = () => undefined;
    api.suggest.mockImplementationOnce(() => new Promise((r) => { answer = r; }));
    const pending = fresh.suggest();
    fresh.choose('other', 'Other');
    answer({ ok: true, value: { key: 'staples/rice', group: 'staples', label: 'Staples › Rice and poha' } });
    await pending;
    expect(fresh.form.category).toBe('other');
    api.suggest.mockResolvedValue(fail('internal'));
    const failing = new ProductEditor(vi.fn());
    await failing.open('', 'x');
    await failing.suggest();
    expect(failing.form.category).toBe('');
  });
});
