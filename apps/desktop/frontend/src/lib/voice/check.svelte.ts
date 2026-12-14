// The check list for spoken entries (ADR 0012): each row needs a customer
// (chosen from "Which Ramesh?", added as new, or found), an amount and
// udhaar or payment. Save all checks every row with Go first; warnings
// (over the limit, a repeat) need a second press.
import { failureMessage } from '../api/errors';
import { addCustomer, addEntry, check, emptyCustomer, type CustomerRow, type EntryWarning } from '../api/khata';
import type { VoiceEntry } from '../api/voice';
import { toasts } from '../feedback/toasts.svelte';
import { en } from '../i18n/en';
import { khata } from '../stores/khata.svelte';

export type Kind = '' | 'udhaar' | 'received';
export type Method = 'cash' | 'upi';

export interface CheckRow {
  key: number;
  query: string;
  customer: CustomerRow | null;
  choices: CustomerRow[];
  amount: string;
  kind: Kind;
  method: Method;
  /** from Go's check: saving with it twice saves once */
  entryId: string;
  warnings: EntryWarning[];
  error: string;
}

const t = en.voice.check;

export class VoiceCheck {
  text: string;
  rows = $state<CheckRow[]>([]);
  busy = $state(false);
  /** set once warnings were shown: the next Save saves anyway */
  lookedTwice = $state(false);
  message = $state('');

  constructor(text: string, entries: VoiceEntry[]) {
    this.text = text;
    this.rows = entries.map((e, key) => ({
      key,
      query: e.query,
      customer: e.customerId ? (e.choices[0] ?? null) : null,
      choices: e.customerId ? [] : e.choices,
      amount: e.amount,
      kind: e.kind === 'udhaar' || e.kind === 'received' ? e.kind : '',
      method: e.method === 'upi' ? 'upi' : 'cash',
      entryId: '',
      warnings: [],
      error: '',
    }));
  }

  /** open is the first row still waiting for "Which one?". */
  get open(): CheckRow | undefined {
    return this.rows.find((r) => !r.customer && r.choices.length > 0);
  }

  /** edit changes a row; Go checks it again before saving. */
  edit(row: CheckRow, change: Partial<Pick<CheckRow, 'customer' | 'amount' | 'kind' | 'method'>>): void {
    Object.assign(row, change, { entryId: '', warnings: [], error: '' });
    this.lookedTwice = false;
    this.message = '';
  }

  async addNew(row: CheckRow): Promise<void> {
    const r = await addCustomer(emptyCustomer(row.query));
    if (!r.ok) {
      row.error = failureMessage(r);
      return;
    }
    this.edit(row, { customer: r.value.row });
  }

  remove(row: CheckRow): void {
    this.rows = this.rows.filter((r) => r.key !== row.key);
  }

  /** save saves every row; true when all are saved. */
  async save(): Promise<boolean> {
    if (this.busy || !this.complete()) return false;
    this.busy = true;
    try {
      if (!(await this.checkAll())) return false;
      if (this.rows.some((r) => r.warnings.length > 0) && !this.lookedTwice) {
        this.lookedTwice = true;
        this.message = t.lookTwice;
        return false;
      }
      return await this.saveAll();
    } finally {
      this.busy = false;
    }
  }

  private complete(): boolean {
    for (const r of this.rows) {
      r.error = !r.customer ? t.needCustomer : !r.amount.trim() ? t.needAmount : !r.kind ? t.needKind : '';
    }
    return this.rows.length > 0 && this.rows.every((r) => !r.error);
  }

  private async checkAll(): Promise<boolean> {
    for (const r of this.rows) {
      if (r.entryId || !r.customer || !r.kind) continue;
      const c = await check({ customerId: r.customer.id, kind: r.kind, amount: r.amount, note: '' });
      if (!c.ok) {
        r.error = failureMessage(c);
        return false;
      }
      r.entryId = c.value.entryId;
      r.warnings = c.value.warnings;
    }
    return true;
  }

  private async saveAll(): Promise<boolean> {
    let saved = 0;
    for (const r of [...this.rows]) {
      if (!r.customer) continue;
      const s = await addEntry({
        customerId: r.customer.id, kind: r.kind || 'udhaar', method: r.kind === 'received' ? r.method : '', amount: r.amount, note: '',
        entryId: r.entryId, confirmed: r.warnings.length > 0,
      });
      if (!s.ok) {
        r.error = failureMessage(s);
        await this.after(saved);
        return false;
      }
      saved += 1;
      this.remove(r);
    }
    await this.after(saved);
    return true;
  }

  private async after(saved: number): Promise<void> {
    if (saved === 0) return;
    toasts.success(t.saved(saved));
    await khata.refresh();
    if (khata.selectedId) await khata.reload();
  }
}
