// UI state of the Prices screen: the search text, the chosen category and
// page, which row is highlighted, and whether the product page, the stale
// list or the import dialog is open. Rows and counts come from Go.
import { en } from '../i18n/en';
import { toasts } from '../feedback/toasts.svelte';
import * as api from '../api/catalog';
import type { ListPage, ProductRow, StaleList, Summary } from '../api/catalog';
import type { ErrorCode } from '../i18n/en';
import { LookupTracker } from '../lookups';

export interface ProductTarget {
  /** '' to add a new product */
  id: string;
  /** a new product's starting name, e.g. what was searched for */
  name: string;
  /** a new product's starting shelf: the one being browsed */
  category: string;
}

export type ListKey = 'ArrowUp' | 'ArrowDown' | 'Enter' | 'PageUp' | 'PageDown';

export class PricesState {
  query = $state('');
  group = $state('');
  sub = $state('');
  page = $state(1);
  list = $state<ListPage | null>(null);
  highlight = $state(-1);
  mode = $state<'list' | 'stale'>('list');
  stale = $state<StaleList | null>(null);
  summary = $state<Summary | null>(null);
  editing = $state<ProductTarget | null>(null);
  importing = $state(false);
  failure = $state<ErrorCode | null>(null);

  readonly tracker = new LookupTracker((id) => {
    void api.lookup(id);
  });
  private seq = 0;

  constructor(private readonly owner: () => boolean) {}

  get rows(): ProductRow[] {
    return this.list?.rows ?? [];
  }

  /** current is the highlighted row, or the top row when none is. */
  get current(): ProductRow | null {
    return this.rows[this.highlight] ?? this.rows[0] ?? null;
  }

  /** load fetches the page for the current text, shelf and page; answers to older asks are dropped. */
  async load(): Promise<void> {
    const seq = ++this.seq;
    const r = await api.list({ text: this.query, group: this.group, sub: this.sub, page: this.page });
    if (seq !== this.seq) return;
    if (r.ok) {
      this.list = r.value;
      this.page = r.value.page;
      this.highlight = -1;
      this.failure = null;
    } else {
      this.failure = r.code;
    }
  }

  /** typed is a change in the search box: back to page 1 of the list. */
  typed(): void {
    this.page = 1;
    if (this.query.trim() !== '') this.mode = 'list';
    void this.load();
  }

  /** setGroup picks a shelf ('' for all); its subcategory filter starts over. */
  setGroup(key: string): void {
    this.group = key;
    this.sub = '';
    this.page = 1;
    void this.load();
  }

  /** categoriesChanged drops a filter on a deleted category and reloads. */
  async categoriesChanged(shelves: api.Shelf[]): Promise<void> {
    const group = shelves.find((g) => g.key === this.group);
    if (this.group !== '' && this.group !== api.UNSORTED && !group) this.group = this.sub = '';
    else if (this.sub !== '' && !group?.subs.some((x) => x.key === this.sub)) this.sub = '';
    this.page = 1;
    await this.refresh();
  }

  setSub(key: string): void {
    this.sub = key;
    this.page = 1;
    void this.load();
  }

  goTo(page: number): void {
    const pages = this.list?.pages ?? 1;
    const next = Math.min(Math.max(page, 1), pages);
    if (next === this.page) return;
    this.page = next;
    void this.load();
  }

  navigate(key: ListKey): void {
    if (key === 'ArrowDown') this.highlight = Math.min(this.rows.length - 1, this.highlight + 1);
    else if (key === 'ArrowUp') this.highlight = Math.max(-1, this.highlight - 1);
    else if (key === 'PageDown') this.goTo(this.page + 1);
    else if (key === 'PageUp') this.goTo(this.page - 1);
    else if (this.current) this.pick(this.current);
  }

  /** pick is Enter or a click on a row: a lookup, and the product page for the owner. */
  pick(row: ProductRow): void {
    this.tracker.picked(row.id);
    if (this.owner()) this.editing = { id: row.id, name: row.name, category: '' };
  }

  /** addProduct opens a new product, named from the search and on the shelf being browsed. */
  addProduct(): void {
    let category = '';
    if (this.group !== '' && this.group !== api.UNSORTED) category = this.sub || this.group;
    this.editing = { id: '', name: this.query.trim(), category };
  }

  /** refresh reloads the list, the figures and, in stale mode, the stale list after a change. */
  async refresh(): Promise<void> {
    await Promise.all([this.load(), this.loadSummary(), this.mode === 'stale' ? this.loadStale() : Promise.resolve()]);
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
