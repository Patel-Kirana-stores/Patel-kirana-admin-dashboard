// The built-in shelves (categories and their parts), loaded from Go once:
// they are the same in every shop and never change while the app runs.
import { shelves as fetchShelves, type Shelf } from '../api/catalog';

class Shelves {
  items = $state<Shelf[]>([]);
  private loading: Promise<void> | null = null;

  /** load fetches the shelves the first time; later calls reuse them. */
  load(): Promise<void> {
    this.loading ??= fetchShelves().then((r) => {
      if (r.ok) this.items = r.value;
      else this.loading = null; // try again next time
    });
    return this.loading;
  }
}

export const shelves = new Shelves();
