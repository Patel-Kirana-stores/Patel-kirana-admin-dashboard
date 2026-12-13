// Typed wrappers over the generated Khata service bindings. Go sends nil
// slices as null; these wrappers always hand components arrays.
import { Khata } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type * as M from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type CustomerRow = M.CustomerRow;
export type CustomerForm = M.CustomerForm;
export type LedgerLine = M.LedgerLine;
export type KhataMetrics = M.KhataMetrics;
export type EntryWarning = M.EntryWarning;

export type EntryKind = 'udhaar' | 'received';
export type CustomerFilter = 'all' | 'dues' | 'removed';
export type CustomerSort = 'name' | 'amount' | 'oldest' | 'recent';

export interface CustomerQuery {
  text: string;
  filter: CustomerFilter;
  sort: CustomerSort;
}

export interface Overview {
  metrics: KhataMetrics;
  rows: CustomerRow[];
  counts: { all: number; dues: number; removed: number };
}

export interface CustomerDetail extends Omit<M.CustomerDetail, 'lines'> {
  lines: LedgerLine[];
}

export interface EntrySaved extends Omit<M.EntrySaved, 'customer'> {
  customer: CustomerDetail;
}

export interface EntryCheck extends Omit<M.EntryCheck, 'warnings'> {
  warnings: EntryWarning[];
}

export type PaymentMethod = 'cash' | 'upi';

/** EntryForm is an entry to check or save. entryId is the one Check gave. */
export interface EntryForm {
  customerId: string;
  kind: EntryKind;
  /** how a payment came in; '' for udhaar */
  method: PaymentMethod | '';
  amount: string;
  note: string;
  entryId: string;
  confirmed: boolean;
}

/** emptyCustomer is a new customer's starting values. */
export function emptyCustomer(name = ''): CustomerForm {
  return { name, phone: '', note: '', limit: '', confirmSimilar: false };
}

function detail(d: M.CustomerDetail): CustomerDetail {
  return { ...d, lines: d.lines ?? [] };
}

function saved(s: M.EntrySaved): EntrySaved {
  return { ...s, customer: detail(s.customer) };
}

export function overview(q: CustomerQuery): Promise<Result<Overview>> {
  return call(async () => {
    const o = await Khata.Overview(q);
    return { metrics: o.metrics, rows: o.rows ?? [], counts: o.counts };
  });
}

export interface DayClose extends Omit<M.DayClose, 'newCustomers'> {
  newCustomers: string[];
}

/** day returns the figures for the day `back` days before today. */
export function day(back: number): Promise<Result<DayClose>> {
  return call(async () => {
    const d = await Khata.Day(back);
    return { ...d, newCustomers: d.newCustomers ?? [] };
  });
}

export function pick(text: string): Promise<Result<CustomerRow[]>> {
  return call(async () => (await Khata.Pick(text)) ?? []);
}

export function customer(id: string, lines = 0): Promise<Result<CustomerDetail>> {
  return call(async () => detail(await Khata.Customer(id, lines)));
}

export function addCustomer(form: CustomerForm): Promise<Result<CustomerDetail>> {
  return call(async () => detail(await Khata.AddCustomer(form)));
}

export function updateCustomer(id: string, form: CustomerForm): Promise<Result<CustomerDetail>> {
  return call(async () => detail(await Khata.UpdateCustomer(id, form)));
}

export function setCustomerActive(id: string, active: boolean): Promise<Result<CustomerDetail>> {
  return call(async () => detail(await Khata.SetCustomerActive(id, active)));
}

export function similar(name: string, except = ''): Promise<Result<CustomerRow[]>> {
  return call(async () => (await Khata.Similar(name, except)) ?? []);
}

export function check(f: Omit<EntryForm, 'entryId' | 'confirmed' | 'method'>): Promise<Result<EntryCheck>> {
  return call(async () => {
    const c = await Khata.Check({ ...f, method: '', entryId: '', confirmed: false });
    return { ...c, warnings: c.warnings ?? [] };
  });
}

export function addEntry(f: EntryForm): Promise<Result<EntrySaved>> {
  return call(async () => saved(await Khata.AddEntry(f)));
}

export function addOpening(customerId: string, advance: boolean, amount: string, note: string): Promise<Result<EntrySaved>> {
  return call(async () => saved(await Khata.AddOpening({ customerId, advance, amount, note })));
}

export function reverse(customerId: string, entryId: string, reason: string): Promise<Result<EntrySaved>> {
  return call(async () => saved(await Khata.Reverse({ customerId, entryId, reason })));
}

export function undo(customerId: string, entryId: string): Promise<Result<EntrySaved>> {
  return call(async () => saved(await Khata.Undo(customerId, entryId)));
}
