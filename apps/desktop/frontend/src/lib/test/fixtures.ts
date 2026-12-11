// Builders for frontend tests.
import type { ListPage, ProductDetail, ProductForm, ProductRow } from '../api/catalog';
import type { Failure } from '../api/result';
import type { CustomerDetail, CustomerRow, EntryCheck, EntrySaved, EntryWarning, LedgerLine, Overview } from '../api/khata';
import type { PersonRow } from '../api/people';
import type { Role } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth';

export function row(id: string, name: string, extra: Partial<ProductRow> = {}): ProductRow {
  return { id, name, brand: '', size: '1 kg', price: '₹28', mrp: '', checkedDays: 3, stale: false, active: true, shelf: '', ...extra };
}

export function form(extra: Partial<ProductForm> = {}): ProductForm {
  return { name: 'Tata Salt', brand: 'Tata', size: '1 kg', category: '', supplier: '', aliases: ['namak'], selling: '28', mrp: '30', purchase: '', active: true, ...extra };
}

export function detail(id = 'p1', extra: Partial<ProductForm> = {}): ProductDetail {
  return {
    row: row(id, extra.name ?? 'Tata Salt'),
    form: form(extra),
    place: extra.category ? { key: extra.category, label: 'Staples › Sugar, salt and jaggery' } : { key: '', label: '' },
    history: [{ at: '2026-12-11T05:12:00.000000000Z', oldSelling: '', newSelling: '₹28', oldMrp: '', newMrp: '₹30', source: 'manual', by: 'Owner' }],
  };
}

/** page is one page of the Prices list. */
export function page(rows: ProductRow[], extra: Partial<ListPage> = {}): ListPage {
  const n = rows.length;
  return { rows, page: 1, pages: 1, pageSize: 25, from: n ? 1 : 0, to: n, total: n, all: n, catalog: Math.max(n, 1), groups: [], subs: [], ...extra };
}

export function fail(code: Failure['code'], fields: Record<string, string> = {}): Failure {
  return { ok: false, code, fields, importError: null, rule: '', wait: 0 };
}

/** ruleFail is a business-rule refusal such as needs_confirm. */
export function ruleFail(rule: string): Failure {
  return { ...fail('rule'), rule };
}

// Khata and people builders.

export function customerRow(id: string, name: string, extra: Partial<CustomerRow> = {}): CustomerRow {
  return { id, name, phone: '', note: '', balance: '₹0', state: 'clear', dueDays: 0, overLimit: false, limit: '', active: true, ...extra };
}

export function line(id: string, extra: Partial<LedgerLine> = {}): LedgerLine {
  return {
    id, kind: 'udhaar', at: '2026-12-11T05:12:00Z', amount: '₹50', increase: true, note: '', by: 'Ramesh',
    inCloud: false, reversed: false, reverses: '', balance: '₹50', state: 'due', canUndo: false, canReverse: true, ...extra,
  };
}

export function customerDetail(id = 'c1', name = 'Ramesh Kumar', extra: Partial<CustomerDetail> = {}, rowExtra: Partial<CustomerRow> = {}): CustomerDetail {
  return {
    row: customerRow(id, name, { balance: '₹50', state: 'due', dueDays: 2, ...rowExtra }),
    form: { name, phone: '', note: '', limit: '', confirmSimilar: false },
    lines: [line('e1')],
    totalLines: 1,
    hasOpening: false,
    since: '2026-12-01T05:00:00Z',
    ...extra,
  };
}

export function entrySaved(d: CustomerDetail = customerDetail(), extra: Partial<EntrySaved> = {}): EntrySaved {
  return { entryId: 'e9', kind: 'udhaar', amount: '₹50', customer: d, overLimit: false, canUndo: true, replayed: false, ...extra };
}

export function entryCheck(extra: Partial<EntryCheck> = {}): EntryCheck {
  return {
    customer: customerRow('c1', 'Ramesh Kumar', { note: 'Gali 3', phone: '9000000101', balance: '₹100', state: 'due' }),
    kind: 'udhaar', amount: '₹50', paise: 5000, note: '', before: '₹100', beforeState: 'due', after: '₹150', afterState: 'due',
    warnings: [], entryId: 'e9', ...extra,
  };
}

export function warning(code: string, extra: Partial<EntryWarning> = {}): EntryWarning {
  return { code, minutes: 0, by: '', typical: '', limit: '', advance: '', ...extra };
}

export function overviewOf(rows: CustomerRow[]): Overview {
  return {
    metrics: { due: '₹50', owing: 1, givenToday: '₹50', givenCount: 1, receivedToday: '₹0', receivedCount: 0, customers: rows.length, overLimit: 0 },
    rows,
    counts: { all: rows.length, dues: 1, removed: 0 },
  };
}

export function person(id: string, name: string, role: Role, extra: Partial<PersonRow> = {}): PersonRow {
  return { id, name, role, active: true, hasPin: true, isMe: false, ...extra };
}
