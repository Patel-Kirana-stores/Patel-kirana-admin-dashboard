// Builders for frontend tests.
import type { ProductDetail, ProductForm, ProductRow } from '../api/catalog';
import type { Failure } from '../api/result';

export function row(id: string, name: string, extra: Partial<ProductRow> = {}): ProductRow {
  return { id, name, brand: '', size: '1 kg', price: '₹28', mrp: '', checkedDays: 3, stale: false, active: true, ...extra };
}

export function form(extra: Partial<ProductForm> = {}): ProductForm {
  return { name: 'Tata Salt', brand: 'Tata', size: '1 kg', category: '', supplier: '', aliases: ['namak'], selling: '28', mrp: '30', purchase: '', active: true, ...extra };
}

export function detail(id = 'p1', extra: Partial<ProductForm> = {}): ProductDetail {
  return {
    row: row(id, extra.name ?? 'Tata Salt'),
    form: form(extra),
    history: [{ at: '2026-12-11T05:12:00.000000000Z', oldSelling: '', newSelling: '₹28', oldMrp: '', newMrp: '₹30', source: 'manual', by: 'Owner' }],
  };
}

export function fail(code: Failure['code'], fields: Record<string, string> = {}): Failure {
  return { ok: false, code, fields, importError: null };
}
