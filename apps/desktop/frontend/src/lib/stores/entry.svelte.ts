// One entry being typed at the counter: the customer pane and F2 quick
// entry each hold one. The flow (DESIGN.md §6.4) is type → Enter → review
// → Enter, and Go decides everything that matters: the balance, the
// warnings and the entry ID that makes a second Enter harmless.
import * as api from '../api/khata';
import type { EntryCheck, EntryKind, EntrySaved, PaymentMethod } from '../api/khata';
import { khata } from './khata.svelte';

/** ↑/↓ change the amount by BUMP rupees; with Shift, by BUMP_BIG. */
export const BUMP = 10;
export const BUMP_BIG = 100;
/** The per-entry limit (AGENTS.md §5.2), in rupees; Go enforces it too. */
const MAX_RUPEES = 10_00_000;

/** sanitizeAmount keeps what an amount can hold: digits and one point. */
export function sanitizeAmount(text: string): string {
  let out = '';
  let point = false;
  for (const ch of text) {
    if (ch >= '0' && ch <= '9') out += ch;
    else if (ch === '.' && !point) {
      point = true;
      out += ch;
    }
  }
  return out.slice(0, 12);
}

/** paiseOf reads a plain amount ("120", "12.5"); '' is 0, junk is null. */
export function paiseOf(text: string): number | null {
  const t = text.trim();
  if (t === '') return 0;
  const m = /^(\d+)(?:\.(\d{0,2}))?$/.exec(t);
  if (!m) return null;
  return Number(m[1]) * 100 + Number((m[2] ?? '').padEnd(2, '0'));
}

/** plainOf writes paise back as the box shows it: "120", "12.50". */
export function plainOf(paise: number): string {
  const r = Math.floor(paise / 100);
  const p = paise % 100;
  return p === 0 ? String(r) : `${r}.${String(p).padStart(2, '0')}`;
}

export class EntryDraft {
  customerId = $state<string | null>(null);
  kind = $state<EntryKind>('udhaar');
  /** for a payment: cash unless the review says UPI */
  method = $state<PaymentMethod>('cash');
  amount = $state('');
  note = $state('');
  /** Go's reading of what is typed, for the line under the box */
  live = $state<EntryCheck | null>(null);
  /** field → error code, set when Review finds a problem */
  errors = $state<Record<string, string>>({});
  /** the open review; saving uses its entry ID */
  review = $state<EntryCheck | null>(null);
  /** bumped when Enter is pressed on a review that needs Ctrl+Enter */
  nudge = $state(0);
  /** a review is being prepared or an entry saved */
  busy = $state(false);
  private seq = 0;

  setCustomer(id: string | null): void {
    if (id === this.customerId) return;
    this.customerId = id;
    this.reset();
  }

  /** reset starts a fresh entry. The type goes back to Udhaar every time,
   * so a Received never carries over to the next customer by accident. */
  reset(): void {
    this.seq += 1;
    this.kind = 'udhaar';
    this.method = 'cash';
    this.amount = '';
    this.note = '';
    this.live = null;
    this.errors = {};
    this.review = null;
    this.nudge = 0;
  }

  setKind(kind: EntryKind): void {
    if (this.kind === kind) return;
    this.kind = kind;
    void this.refresh();
  }

  setAmount(text: string): void {
    this.amount = sanitizeAmount(text);
    this.errors = {};
    void this.refresh();
  }

  setNote(text: string): void {
    this.note = text;
    if (this.errors.note) this.errors = {};
  }

  /** bump adds rupees (negative takes away), never below 0 or above the limit. */
  bump(rupees: number): void {
    const cur = paiseOf(this.amount);
    if (cur === null) return;
    const next = Math.min(Math.max(cur + rupees * 100, 0), MAX_RUPEES * 100);
    this.amount = next === 0 ? '' : plainOf(next);
    this.errors = {};
    void this.refresh();
  }

  /** refresh asks Go what the typed entry would do; stale answers are dropped. */
  async refresh(): Promise<void> {
    const id = this.customerId;
    const seq = ++this.seq;
    if (!id || this.amount.trim() === '') {
      this.live = null;
      return;
    }
    const r = await api.check({ customerId: id, kind: this.kind, amount: this.amount, note: '' });
    if (seq !== this.seq) return;
    this.live = r.ok ? r.value : null;
  }

  /** openReview gets a fresh check from Go and opens the review; false when
   * something must be fixed first (shown in errors or a toast). */
  async openReview(): Promise<boolean> {
    const id = this.customerId;
    if (!id || this.busy || this.review) return false;
    if (this.amount.trim() === '') {
      this.errors = { amount: 'required' };
      return false;
    }
    this.busy = true;
    const r = await api.check({ customerId: id, kind: this.kind, amount: this.amount, note: this.note });
    this.busy = false;
    if (!r.ok) {
      if (r.code === 'validation') this.errors = r.fields;
      else khata.toastFailure(r);
      return false;
    }
    this.review = r.value;
    this.method = 'cash';
    this.nudge = 0;
    return true;
  }

  closeReview(): void {
    this.review = null;
    this.nudge = 0;
  }

  /**
   * confirm saves the reviewed entry. An entry with warnings needs force
   * (Ctrl+Enter); plain Enter only nudges. Returns the saved entry, or null.
   */
  async confirm(force: boolean): Promise<EntrySaved | null> {
    const rv = this.review;
    const id = this.customerId;
    if (!rv || !id || this.busy) return null;
    const risky = rv.warnings.length > 0;
    if (risky && !force) {
      this.nudge += 1;
      return null;
    }
    this.busy = true;
    const r = await khata.record({
      customerId: id, kind: this.kind, method: this.kind === 'received' ? this.method : '', amount: this.amount, note: this.note, entryId: rv.entryId, confirmed: risky,
    });
    this.busy = false;
    if (!r.ok) {
      // Something changed since the review (say, the same entry saved on
      // another screen): show the person the fresh warnings.
      if (r.code === 'rule' && r.rule === 'needs_confirm') {
        this.review = null;
        await this.openReview();
      }
      return null;
    }
    this.reset();
    return r.value;
  }
}
