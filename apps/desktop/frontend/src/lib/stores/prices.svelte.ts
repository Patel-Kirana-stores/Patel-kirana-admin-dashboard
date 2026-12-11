// UI state of the Prices screen: the query, what the list shows, which row
// is highlighted, and which panel or dialog is open. Results come from Go.
import { en } from '../i18n/en';
import { toasts } from '../feedback/toasts.svelte';
import * as api from '../api/catalog';
import type { ProductRow, SearchResult, StaleList, Summary } from '../api/catalog';
import type { ErrorCode } from '../i18n/en';
import { LookupTracker } from '../lookups';

export interface PanelTarget {
  /** '' to add a new product */
  id: string;
  name: string;
}

export class PricesState {
  query = $state('');
  result = $state<SearchResult | null>(null);
  highlight = $state(-1);
  mode = $state<'search' | 'stale'>('search');
  stale = $state<StaleList | null>(null);
  summary = $state<Summary | null>(null);
  panel = $state<PanelTarget | null>(null);
  importing = $state(false);
  failure = $state<ErrorCode | null>(null);

  readonly tracker = new LookupTracker((id) => {
    void api.lookup(id);
  });
  private seq = 0;

  constructor(private readonly owner: () => boolean) {}

  get rows(): ProductRow[] {
    return this.result?.rows ?? [];
  }

  /** current is the highlighted row, or the top row when none is. */
  get current(): ProductRow | null {
    return this.rows[this.highlight] ?? this.rows[0] ?? null;
  }

  /** search runs the query; answers to older queries are dropped. */
  async search(query: string): Promise<void> {
    const seq = ++this.seq;
    if (query.trim() !== '') this.mode = 'search';
    const r = await api.search(query);
    if (seq !== this.seq) return;
    if (r.ok) {
      this.result = r.value;
      this.highlight = -1;
      this.failure = null;
    } else {
      this.failure = r.code;
    }
  }

  navigate(key: 'ArrowUp' | 'ArrowDown' | 'Enter'): void {
    if (key === 'ArrowDown') this.highlight = Math.min(this.rows.length - 1, this.highlight + 1);
    else if (key === 'ArrowUp') this.highlight = Math.max(-1, this.highlight - 1);
    else if (this.current) this.pick(this.current);
  }

  /** pick is Enter or a click on a row: a lookup, and the panel for the owner. */
  pick(row: ProductRow): void {
    this.tracker.picked(row.id);
    if (this.owner()) this.panel = { id: row.id, name: row.name };
  }

  addProduct(): void {
    this.panel = { id: '', name: this.query.trim() };
  }

  /** refresh reloads the list, the figures and, in stale mode, the stale list after a change. */
  async refresh(): Promise<void> {
    await Promise.all([this.search(this.query), this.loadSummary(), this.mode === 'stale' ? this.loadStale() : Promise.resolve()]);
  }

  async loadSummary(): Promise<void> {
    const r = await api.summary();
    if (r.ok) this.summary = r.value;
  }

  /** openStale shows the stale list (owner). */
  async openStale(): Promise<void> {
    await this.loadStale();
    this.mode = 'stale';
  }

  async loadStale(): Promise<void> {
    const r = await api.stale();
    if (r.ok) this.stale = r.value;
  }

  async setStaleDays(days: number): Promise<void> {
    const r = await api.setStaleDays(days);
    if (r.ok) {
      this.stale = r.value;
      await this.loadSummary();
    } else {
      toasts.error(en.errors[r.code]);
    }
  }

  async markChecked(id: string): Promise<void> {
    const r = await api.markChecked(id);
    if (r.ok) {
      toasts.success(en.product.checkedToast(r.value.row.name));
      await this.refresh();
    } else {
      toasts.error(en.errors[r.code]);
    }
  }
}
