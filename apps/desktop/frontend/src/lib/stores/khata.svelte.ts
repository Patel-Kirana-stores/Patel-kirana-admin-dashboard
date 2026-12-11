// The Khata screen's state: the customer list, the open customer and the
// entry being typed. Balances and previews always come from Go.
import * as api from '../api/khata';
import type { CustomerDetail, CustomerQuery, EntryKind, EntryPreview, EntrySaved, LedgerLine, Overview } from '../api/khata';
import { failureMessage } from '../api/errors';
import type { Failure } from '../api/result';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
import { formatWhen } from '../format';
import { en } from '../i18n/en';
import { me } from './me.svelte';
import { shop } from './shop.svelte';

/** How many ledger lines one "Show older entries" adds. */
export const PAGE = 100;

/** How long the Undo button stays on a saved-entry toast, in ms. */
export const UNDO_TOAST_MS = 8000;

export class KhataStore {
  query = $state<CustomerQuery>({ text: '', filter: 'all', sort: 'name' });
  overview = $state<Overview | null>(null);
  selectedId = $state<string | null>(null);
  detail = $state<CustomerDetail | null>(null);
  amount = $state('');
  note = $state('');
  previews = $state<Record<EntryKind, EntryPreview | null>>({ udhaar: null, received: null });
  saving = $state(false);
  /** field → error code for the entry form */
  entryErrors = $state<Record<string, string>>({});
  private lines = PAGE;
  private previewSeq = 0;

  async refresh(): Promise<void> {
    const r = await api.overview(this.query);
    if (r.ok) this.overview = r.value;
    else this.fail(r);
  }

  setQuery(q: Partial<CustomerQuery>): void {
    this.query = { ...this.query, ...q };
    void this.refresh();
  }

  async select(id: string | null): Promise<void> {
    if (id === this.selectedId && this.detail) return;
    this.selectedId = id;
    this.lines = PAGE;
    this.clearEntry();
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
    this.selectedId = d.row.id;
    this.detail = d;
    this.lines = PAGE;
    await this.refresh();
  }

  clearEntry(): void {
    this.amount = '';
    this.note = '';
    this.entryErrors = {};
    this.previews = { udhaar: null, received: null };
  }

  /** updatePreview asks Go what each kind of entry would leave owing. */
  async updatePreview(): Promise<void> {
    const id = this.selectedId;
    const seq = ++this.previewSeq;
    this.entryErrors = {};
    if (!id || this.amount.trim() === '') {
      this.previews = { udhaar: null, received: null };
      return;
    }
    const [u, r] = await Promise.all([api.preview(id, 'udhaar', this.amount), api.preview(id, 'received', this.amount)]);
    if (seq !== this.previewSeq) return; // a newer keystroke won
    this.previews = {
      udhaar: u.ok && u.value.valid ? u.value : null,
      received: r.ok && r.value.valid ? r.value : null,
    };
  }

  /** save records the typed entry for the open customer. */
  async save(kind: EntryKind): Promise<boolean> {
    if (!this.selectedId || this.saving) return false;
    this.saving = true;
    const f = await this.record(this.selectedId, kind, this.amount, this.note);
    this.saving = false;
    if (f) {
      this.entryErrors = f.fields;
      return false;
    }
    this.clearEntry();
    return true;
  }

  /**
   * record saves an entry for any customer (the pane or F2), shows the
   * toast with Undo, and refreshes what's on screen. It returns the
   * failure, already toasted, or null.
   */
  async record(customerId: string, kind: EntryKind, amount: string, note: string): Promise<Failure | null> {
    const r = await api.addEntry(customerId, kind, amount, note);
    if (!r.ok) {
      this.toastFailure(r);
      return r;
    }
    await this.applied(r.value);
    const s = r.value;
    const name = s.customer.row.name;
    const text = kind === 'udhaar' ? en.khata.toasts.udhaar(s.amount, name) : en.khata.toasts.received(s.amount, name);
    const detail = s.overLimit
      ? `${en.khata.toasts.balance(s.customer.row.balance, s.customer.row.state)} · ${en.khata.toasts.overLimit}`
      : en.khata.toasts.balance(s.customer.row.balance, s.customer.row.state);
    toasts.show({
      tone: s.overLimit ? 'warning' : 'success',
      text,
      detail,
      duration: UNDO_TOAST_MS,
      ...(s.canUndo ? { action: { label: en.feedback.undo, run: () => void this.undo(customerId, s.entryId) } } : {}),
    });
    return null;
  }

  async undo(customerId: string, entryId: string): Promise<void> {
    const r = await api.undo(customerId, entryId);
    if (!r.ok) {
      this.toastFailure(r);
      return;
    }
    await this.applied(r.value);
    toasts.show({ tone: 'info', text: en.khata.toasts.undone, detail: en.khata.toasts.balance(r.value.customer.row.balance, r.value.customer.row.state) });
  }

  /** reverse asks for a reason and an owner PIN, then reverses the line. */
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
      pin: { label: t.pin },
      check: async (ans) => {
        const r = await api.reverse(d.row.id, line.id, ans.reason, ans.pin);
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
    toasts.show({ tone: 'success', text: en.khata.toasts.reversed(line.amount), detail: en.khata.toasts.balance(saved.customer.row.balance, saved.customer.row.state) });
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
