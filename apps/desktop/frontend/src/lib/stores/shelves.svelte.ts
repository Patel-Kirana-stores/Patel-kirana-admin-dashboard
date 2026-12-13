// The owner's categories and subcategories, with how many products sit in
// each. Go keeps them; this holds the last list it sent.
import { deleteCategory, saveCategory, shelves as fetchShelves, type Shelf } from '../api/catalog';
import type { Result } from '../api/result';

class Shelves {
  items = $state<Shelf[]>([]);

  /** load fetches the list afresh: counts change as products are sorted. */
  async load(): Promise<void> {
    const r = await fetchShelves();
    if (r.ok) this.items = r.value;
  }

  /** save adds (id '') or renames a category and keeps the new list. */
  async save(id: string, parent: string, name: string, nameMr: string): Promise<Result<Shelf[]>> {
    return this.keep(await saveCategory(id, parent, name, nameMr));
  }

  async remove(id: string): Promise<Result<Shelf[]>> {
    return this.keep(await deleteCategory(id));
  }

  private keep(r: Result<Shelf[]>): Result<Shelf[]> {
    if (r.ok) this.items = r.value;
    return r;
  }
}

export const shelves = new Shelves();
