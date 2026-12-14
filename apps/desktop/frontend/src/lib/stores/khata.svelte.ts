// The Khata screen's state: the customer list, the open customer and the
// entry being typed. Balances and previews always come from Go.
import * as api from '../api/khata';
import type { CustomerDetail, CustomerQuery, EntryForm, EntryKind, EntrySaved, LedgerLine, Overview } from '../api/khata';
import { failureMessage } from '../api/errors';
import type { Failure, Result } from '../api/result';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts, type ToastAction } from '../feedback/toasts.svelte';
import { whatsapp } from './whatsapp.svelte';
import { formatWhen } from '../format';
import { en } from '../i18n/en';
import { me } from './me.svelte';
import { shop } from './shop.svelte';

/** How many ledger lines one "Show older entries" adds. */
export const PAGE = 100;

/** How long the Undo button stays on a saved-entry toast, in ms. */
export const UNDO_TOAST_MS = 8000;

/** How long the maker may undo an entry (ledger.UndoWindow); Go enforces it. */
export const UNDO_WINDOW_MS = 2 * 60 * 1000;

/** LastSaved is the entry Ctrl+Z takes back. */
export interface LastSaved {
  customerId: string;
  entryId: string;
  kind: EntryKind;
  amount: string;
  name: string;
  at: number;
}

/** View is the step the Khata screen shows: one thing at a time (DESIGN.md §6.4). */
export type View = 'find' | 'entry' | 'history' | 'all';

export class KhataStore {
  view = $state<View>('find');
  query = $state<CustomerQuery>({ text: '', filter: 'all', sort: 'name' });
  overview = $state<Overview | null>(null);
  selectedId = $state<string | null>(null);
  detail = $state<CustomerDetail | null>(null);
  /** the newest entry this person saved here, for Ctrl+Z */
  lastSaved = $state<LastSaved | null>(null);
  private lines = PAGE;

  async refresh(): Promise<void> {
    const r = await api.overview(this.query);
    if (r.ok) this.overview = r.value;
    else this.fail(r);
  }

  setQuery(q: Partial<CustomerQuery>): void {
    this.query = { ...this.query, ...q };
    void this.refresh();
  }

  /** openFind goes back to the name box. */
  openFind(): void {
    this.view = 'find';
    void this.refresh();
  }

  /** openAll shows every customer, optionally only those who owe. */
  openAll(dues = false): void {
    this.view = 'all';
    this.setQuery(dues ? { filter: 'dues', sort: 'amount' } : { filter: 'all', sort: 'name', text: '' });
  }

  /** openHistory shows the full khata, reloaded so Undo and Reverse
   * reflect the time now, not when the customer was opened. */
  openHistory(): void {
    if (!this.detail) return;
    this.view = 'history';
    void this.reload();
  }

  /** select opens a customer's entry step; null goes back to the name box. */
  async select(id: string | null): Promise<void> {
    this.view = id ? 'entry' : 'find';
    if (id === this.selectedId && this.detail) return;
    this.selectedId = id;
    this.lines = PAGE;
    if (!id) {
      this.detail = null;
      return;
    }
    await this.reload();
  }

  async reload(): Promise<void> {
    if (!this.selectedId) return;
    const r = await api.customer(this.selectedId, this.lines);
    if (r.ok) this.detail = r.value;
    else this.fail(r);
  }

  async showMore(): Promise<void> {
    this.lines += PAGE;
    await this.reload();
  }

  /** show puts a freshly saved customer on screen and in the list. */
  async show(d: CustomerDetail): Promise<void> {
    // An edit made in the full khata stays there; a new customer goes to the amount.
    if (this.view !== 'history' || this.selectedId !== d.row.id) this.view = 'entry';
    this.selectedId = d.row.id;
    this.detail = d;
    this.lines = PAGE;
    await this.refresh();
  }

  /**
   * record saves an entry for any customer (the pane or F2), shows the
   * toast with Undo, remembers it for Ctrl+Z and refreshes what's on
   * screen. Failures are toasted, except needs_confirm, which the caller
   * answers with a fresh review.
   */
  async record(f: EntryForm): Promise<Result<EntrySaved>> {
    const r = await api.addEntry(f);
    if (!r.ok) {
      if (!(r.code === 'rule' && r.rule === 'needs_confirm')) this.toastFailure(r);
      return r;
    }
    await this.applied(r.value);
    const s = r.value;
    const name = s.customer.row.name;
    const kind = f.kind;
    this.lastSaved = s.canUndo ? { customerId: f.customerId, entryId: s.entryId, kind, amount: s.amount, name, at: Date.now() } : null;
    const t = en.khata.toasts;
    const balance = t.balance(s.customer.row.balance, s.customer.row.state);
    toasts.show({
      tone: s.overLimit ? 'warning' : 'success',
      text: kind === 'udhaar' ? t.udhaar(s.amount, name) : t.received(s.amount, name),
      detail: [balance, s.overLimit ? t.overLimit : '', s.canUndo ? t.undoKey : ''].filter(Boolean).join(' · '),
      duration: UNDO_TOAST_MS,
      ...(s.canUndo ? { action: { label: en.feedback.undo, run: () => void this.undo(f.customerId, s.entryId) } } : {}),
      ...messageAction(s, 'second'),
    });
    return r;
  }

  /** undoLast takes back this person's last entry, after a confirm (Ctrl+Z). */
  async undoLast(): Promise<void> {
    const l = this.lastSaved;
    if (!l || Date.now() - l.at > UNDO_WINDOW_MS) {
      this.lastSaved = null;
      toasts.show({ tone: 'info', text: en.khata.undoDialog.nothing, detail: en.khata.undoDialog.nothingHint });
      return;
    }
    const d = en.khata.undoDialog;
    const a = await dialogs.ask({
      title: d.title,
      body: d.body,
      facts: [
        [d.customer, l.name],
        [d.entry, `${en.khata.ledger.kinds[l.kind] ?? l.kind} ${l.amount}`],
      ],
      confirm: d.confirm(l.amount),
      tone: 'danger',
    });
    if (!a.ok) return;
    await this.undo(l.customerId, l.entryId);
  }

  async undo(customerId: string, entryId: string): Promise<void> {
    const r = await api.undo(customerId, entryId);
    if (!r.ok) {
      this.toastFailure(r);
      // The 2 minutes ran out while the screen showed Undo: show Reverse.
      if (r.code === 'rule' && r.rule === 'undo_expired') await this.reload();
      return;
    }
    if (this.lastSaved?.entryId === entryId) this.lastSaved = null;
    await this.applied(r.value);
    toasts.show({ tone: 'info', text: en.khata.toasts.undone, detail: en.khata.toasts.balance(r.value.customer.row.balance, r.value.customer.row.state) });
  }

  /** reverse asks for a reason, then reverses the line. */
  async reverse(line: LedgerLine): Promise<void> {
    const d = this.detail;
    if (!d) return;
    const t = en.khata.reverseDialog;
    const result: { saved: EntrySaved | null } = { saved: null };
    const a = await dialogs.ask({
      title: t.title,
      body: t.body,
      facts: [
        [t.entry, `${en.khata.ledger.kinds[line.kind] ?? line.kind} ${line.amount}${line.note ? ` · ${line.note}` : ''}`],
        [t.date, formatWhen(line.at)],
        [t.balanceNow, en.khata.toasts.balance(d.row.balance, d.row.state)],
      ],
      confirm: t.confirm(line.amount),
      tone: 'danger',
      reason: { label: t.reason, placeholder: t.reasonPlaceholder },
      check: async (ans) => {
        const r = await api.reverse(d.row.id, line.id, ans.reason);
        if (r.ok) {
          result.saved = r.value;
          return null;
        }
        if (r.code === 'validation' && r.fields.reason) return en.feedback.reasonRequired;
        return failureMessage(r);
      },
    });
    const saved = result.saved;
    if (!a.ok || !saved) return;
    await this.applied(saved);
    toasts.show({
      tone: 'success',
      text: en.khata.toasts.reversed(line.amount),
      detail: en.khata.toasts.balance(saved.customer.row.balance, saved.customer.row.state),
      ...messageAction(saved, 'action'),
    });
  }

  async setActive(active: boolean): Promise<void> {
    const d = this.detail;
    if (!d) return;
    if (!active) {
      const t = en.khata.removeDialog;
      const a = await dialogs.ask({ title: t.title(d.row.name), body: t.body, confirm: t.confirm, tone: 'danger' });
      if (!a.ok) return;
    }
    const r = await api.setCustomerActive(d.row.id, active);
    if (!r.ok) {
      this.toastFailure(r);
      return;
    }
    this.detail = r.value;
    await this.refresh();
    await shop.load();
    toasts.success(active ? en.khata.toasts.customerRestored(d.row.name) : en.khata.toasts.customerRemoved(d.row.name));
  }

  /** applied shows the customer as Go returned them after a write. */
  private async applied(s: EntrySaved): Promise<void> {
    if (this.selectedId === s.customer.row.id) {
      this.detail = { ...s.customer, lines: s.customer.lines };
      if (this.lines > PAGE) await this.reload();
    }
    await this.refresh();
    await shop.load();
  }

  toastFailure(f: Failure): void {
    if (f.code === 'locked') return; // the lock screen says it
    if (f.code === 'validation') {
      const first = Object.values(f.fields)[0];
      toasts.error(en.errors.validation, first ? (en.fields[first] ?? '') : '');
      return;
    }
    toasts.error(failureMessage(f));
  }

  private fail(f: Failure): void {
    this.toastFailure(f);
  }

  get canEdit(): boolean {
    return me.isOwner;
  }
}

export const khata = new KhataStore();

/**
 * messageAction is the toast button that previews the entry's WhatsApp
 * message, offered only when the customer has a mobile number.
 */
export function messageAction(s: EntrySaved, slot: 'action' | 'second'): { action?: ToastAction; second?: ToastAction } {
  if (!s.customer.row.phone) return {};
  const a: ToastAction = { label: en.whatsapp.button, run: () => { whatsapp.preview(s.customer.row.id, s.entryId); } };
  return slot === 'action' ? { action: a } : { second: a };
}
