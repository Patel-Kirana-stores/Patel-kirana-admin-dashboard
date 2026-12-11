import { beforeEach, describe, expect, it, vi } from 'vitest';
import { detail, fail } from '../test/fixtures';

const api = { product: vi.fn(), save: vi.fn(), markChecked: vi.fn() };
vi.mock('../api/catalog', async (orig) => ({ ...(await orig<typeof import('../api/catalog')>()), ...api }));

const { ProductEditor } = await import('./editor.svelte');

beforeEach(() => {
  vi.resetAllMocks();
});

describe('ProductEditor', () => {
  it('starts a new product from the searched name and tracks unsaved changes', async () => {
    const ed = new ProductEditor(vi.fn());
    await ed.open('', 'namak');
    expect(ed.form.name).toBe('namak');
    expect(ed.dirty).toBe(false);
    ed.form.selling = '28';
    expect(ed.dirty).toBe(true);
    expect(ed.requestClose()).toBe(false);
    expect(ed.confirmDiscard).toBe(true);
  });

  it('loads, saves and reports success', async () => {
    const changed = vi.fn();
    const ed = new ProductEditor(changed);
    api.product.mockResolvedValue({ ok: true, value: detail('p1') });
    await ed.open('p1');
    expect(ed.form.selling).toBe('28');
    expect(ed.requestClose()).toBe(true);
    ed.form.selling = '30';
    api.save.mockResolvedValue({ ok: true, value: detail('p1', { selling: '30' }) });
    await ed.save();
    expect(api.save).toHaveBeenCalledWith('p1', expect.objectContaining({ selling: '30' }));
    expect(ed.status).toBe('Saved.');
    expect(ed.dirty).toBe(false);
    expect(changed).toHaveBeenCalled();
  });

  it('shows field errors from Go', async () => {
    const ed = new ProductEditor(vi.fn());
    await ed.open('');
    api.save.mockResolvedValue(fail('validation', { selling: 'required' }));
    await ed.save();
    expect(ed.errors).toEqual({ selling: 'required' });
    expect(ed.status).toBe('Some fields need fixing.');
  });

  it('marks the price checked', async () => {
    const changed = vi.fn();
    const ed = new ProductEditor(changed);
    await ed.markChecked(); // nothing open yet
    expect(api.markChecked).not.toHaveBeenCalled();
    api.product.mockResolvedValue({ ok: true, value: detail('p1') });
    await ed.open('p1');
    api.markChecked.mockResolvedValue({ ok: true, value: detail('p1') });
    await ed.markChecked();
    expect(ed.status).toBe('Price marked as checked.');
    expect(changed).toHaveBeenCalled();
    api.markChecked.mockResolvedValue(fail('forbidden'));
    await ed.markChecked();
    expect(ed.status).toBe('Only the owner can do this.');
  });

  it('reports a product that is gone', async () => {
    const ed = new ProductEditor(vi.fn());
    api.product.mockResolvedValue(fail('not_found'));
    await ed.open('gone');
    expect(ed.status).toBe('That product no longer exists.');
  });
});
