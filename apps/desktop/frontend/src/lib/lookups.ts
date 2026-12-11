// Decides when a search counts as "looking up" a product, for the
// most-looked-up list. A product counts once per query: when it is picked
// (Enter or click), or when it has sat at the top of the results (or
// highlighted) for settleMs without the query changing.
export class LookupTracker {
  private timer: ReturnType<typeof setTimeout> | undefined;
  private readonly counted = new Set<string>();
  private query = '';

  constructor(
    private readonly record: (id: string) => void,
    private readonly settleMs = 1500,
  ) {}

  /** shown reports the query and the product currently at the top or highlighted. */
  shown(query: string, id: string | null): void {
    if (query !== this.query) {
      this.query = query;
      this.counted.clear();
    }
    clearTimeout(this.timer);
    if (!id || query.trim() === '') return;
    this.timer = setTimeout(() => {
      this.count(id);
    }, this.settleMs);
  }

  /** picked reports an explicit choice, counted at once. */
  picked(id: string): void {
    clearTimeout(this.timer);
    this.count(id);
  }

  dispose(): void {
    clearTimeout(this.timer);
  }

  private count(id: string): void {
    if (this.counted.has(id)) return;
    this.counted.add(id);
    this.record(id);
  }
}
