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

export interface ProductForm extends Omit<M.ProductForm, 'aliases'> {
  aliases: string[];
}
export interface ProductDetail {
  row: ProductRow;
  form: ProductForm;
  history: HistoryRow[];
}
export interface SearchResult {
  mode: 'results' | 'popular';
  rows: ProductRow[];
  total: number;
}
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
  return { row: d.row, form: { ...d.form, aliases: d.form.aliases ?? [] }, history: d.history ?? [] };
}

export async function search(query: string): Promise<Result<SearchResult>> {
  return call(async () => {
    const r = await Catalog.Search(query);
    return { mode: r.mode === 'popular' ? 'popular' : 'results', rows: r.rows ?? [], total: r.total };
  });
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
