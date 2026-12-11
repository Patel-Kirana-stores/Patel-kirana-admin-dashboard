// Typed wrappers over the generated Catalog service bindings. Go sends
// nil slices as null; these wrappers always hand components arrays.
import { Catalog } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type * as M from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type ProductRow = M.ProductRow;
export type HistoryRow = M.HistoryRow;
export type ImportSummary = M.ImportSummary;
export type FieldIssue = M.FieldIssue;
export type Summary = M.Summary;
export type ShelfCount = M.ShelfCount;
export type Placement = M.Placement;
export type ListQuery = M.ListQuery;

export interface ProductForm extends Omit<M.ProductForm, 'aliases'> {
  aliases: string[];
}
export interface ProductDetail {
  row: ProductRow;
  form: ProductForm;
  place: Placement;
  history: HistoryRow[];
}
export interface ListPage extends Omit<M.ListPage, 'rows' | 'groups' | 'subs'> {
  rows: ProductRow[];
  groups: ShelfCount[];
  subs: ShelfCount[];
}
export interface Shelf {
  key: string;
  label: string;
  subs: ShelfCount[];
}
/** UNSORTED is the shelf key Go uses for products without a category. */
export const UNSORTED = 'none';
export interface StaleList {
  days: number;
  total: number;
  rows: ProductRow[];
}
export interface ImportRow extends Omit<M.ImportRow, 'errors'> {
  errors: FieldIssue[];
}
export interface ImportPreview extends Omit<M.ImportPreview, 'rows' | 'ignoredColumns'> {
  rows: ImportRow[];
  ignoredColumns: string[];
}

/** emptyForm is a new product's starting values. */
export function emptyForm(name = ''): ProductForm {
  return { name, brand: '', size: '', category: '', supplier: '', aliases: [], selling: '', mrp: '', purchase: '', active: true };
}

function detail(d: M.ProductDetail): ProductDetail {
  return { row: d.row, form: { ...d.form, aliases: d.form.aliases ?? [] }, place: d.place, history: d.history ?? [] };
}

/** list returns one page of the Prices list, with the shelf chips' counts. */
export function list(q: ListQuery): Promise<Result<ListPage>> {
  return call(async () => {
    const r = await Catalog.List(q);
    return { ...r, rows: r.rows ?? [], groups: r.groups ?? [], subs: r.subs ?? [] };
  });
}

/** shelves returns the built-in categories and their subcategories. */
export function shelves(): Promise<Result<Shelf[]>> {
  return call(async () => ((await Catalog.Shelves()) ?? []).map((s) => ({ ...s, subs: s.subs ?? [] })));
}

/** suggest guesses a product's shelf from its name, brand and local names. */
export function suggest(name: string, brand: string, aliases: string[]): Promise<Result<Placement>> {
  return call(() => Catalog.Suggest(name, brand, aliases));
}

export function lookup(id: string): Promise<Result<void>> {
  return call(() => Catalog.Lookup(id));
}

export function product(id: string): Promise<Result<ProductDetail>> {
  return call(async () => detail(await Catalog.Product(id)));
}

/** save adds a product (id '') or edits one. */
export function save(id: string, form: ProductForm): Promise<Result<ProductDetail>> {
  return call(async () => detail(await Catalog.Save(id, form)));
}

export function markChecked(id: string): Promise<Result<ProductDetail>> {
  return call(async () => detail(await Catalog.MarkChecked(id)));
}

export function summary(): Promise<Result<Summary>> {
  return call(() => Catalog.Summary());
}

function staleList(s: M.StaleList): StaleList {
  return { days: s.days, total: s.total, rows: s.rows ?? [] };
}

export function stale(): Promise<Result<StaleList>> {
  return call(async () => staleList(await Catalog.Stale()));
}

export function setStaleDays(days: number): Promise<Result<StaleList>> {
  return call(async () => staleList(await Catalog.SetStaleDays(days)));
}

export function previewImport(text: string): Promise<Result<ImportPreview>> {
  return call(async () => {
    const p = await Catalog.PreviewImport(text);
    return {
      ...p,
      ignoredColumns: p.ignoredColumns ?? [],
      rows: (p.rows ?? []).map((r) => ({ ...r, errors: r.errors ?? [] })),
    };
  });
}

export function importProducts(text: string): Promise<Result<ImportSummary>> {
  return call(() => Catalog.Import(text));
}
