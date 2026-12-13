// State of the product page: the form being edited, its errors, its shelf
// and whether it has unsaved changes. Go validates, saves and suggests the
// shelf; this only holds what the page shows.
import { emptyForm, markChecked, product, save, suggest, type ProductDetail, type ProductForm } from '../api/catalog';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
import { en } from '../i18n/en';

function copy(f: ProductForm): ProductForm {
  return { ...f, aliases: [...f.aliases] };
}

/** Where the shelf shown came from: saved with the product, guessed by Go, or picked by the owner. */
export type PlaceSource = 'saved' | 'suggested' | 'chosen';

export class ProductEditor {
  /** '' while adding a new product */
  id = $state('');
  form = $state<ProductForm>(emptyForm());
  detail = $state<ProductDetail | null>(null);
  errors = $state<Record<string, string>>({});
  busy = $state(false);
  /** label of form.category, e.g. "Staples › Rice and poha"; '' when not sorted */
  placeLabel = $state('');
  placeSource = $state<PlaceSource>('saved');
  /** Go's guess for a saved product that has no shelf yet, offered with "Use it" */
  offer = $state<{ key: string; label: string } | null>(null);
  private snapshot = $state(JSON.stringify(emptyForm()));
  /** the shelf a new product started on (the one being browsed), which suggestions only refine */
  private base = '';
  private baseLabel = '';
  private suggestSeq = 0;
  private identity = '';

  constructor(private readonly onchanged: () => void) {}

  get dirty(): boolean {
    return JSON.stringify(this.form) !== this.snapshot;
  }

  /** open loads a product, or starts a new one named name on shelf category (label given). */
  async open(id: string, name = '', category = '', label = ''): Promise<void> {
    this.id = id;
    if (id === '') {
      this.form = { ...emptyForm(name), category };
      this.base = category;
      this.baseLabel = label;
      this.placeLabel = label;
      // Browsing a subcategory is a choice; a whole category may still be refined.
      this.placeSource = label.includes('›') ? 'chosen' : 'saved';
      this.snapshot = JSON.stringify(this.form);
      return;
    }
    const r = await product(id);
    if (r.ok) this.loaded(r.value);
    else toasts.error(en.errors[r.code]);
  }

  /** save returns true when Go saved the product. */
  async save(): Promise<boolean> {
    if (this.busy) return false;
    this.busy = true;
    const r = await save(this.id, copy($state.snapshot(this.form)));
    this.busy = false;
    if (r.ok) {
      const added = this.id === '';
      this.loaded(r.value);
      toasts.success(added ? en.product.addedToast(r.value.row.name) : en.product.savedToast(r.value.row.name), r.value.row.price);
      this.onchanged();
      return true;
    }
    this.errors = r.fields;
    toasts.error(en.errors[r.code], r.code === 'validation' ? en.product.fixFields : '');
    return false;
  }

  async markChecked(): Promise<void> {
    if (this.busy || this.id === '') return;
    this.busy = true;
    const r = await markChecked(this.id);
    this.busy = false;
    if (r.ok) {
      this.detail = r.value;
      toasts.success(en.product.checkedToast(r.value.row.name));
      this.onchanged();
    } else {
      toasts.error(en.errors[r.code]);
    }
  }

  /** choose sets the shelf the owner picked; suggestions stop for this product. */
  choose(key: string, label: string): void {
    this.suggestSeq++; // drop a guess still on its way
    this.form.category = key;
    this.placeLabel = label;
    this.placeSource = 'chosen';
    this.offer = null;
  }

  /** useOffer takes Go's guess for a saved product without a shelf. */
  useOffer(): void {
    if (this.offer) this.choose(this.offer.key, this.offer.label);
  }

  /** suggestOnChange suggests again when identity (name, brand, local names) has changed. */
  suggestOnChange(identity: string): void {
    if (identity === this.identity) return;
    this.identity = identity;
    void this.suggest();
  }

  /**
   * suggest asks Go where the product goes, after the name, brand or local
   * names change. A new product takes the guess (inside the shelf it
   * started on) until the owner picks one; a saved product without a shelf
   * is only offered it.
   */
  async suggest(): Promise<void> {
    if (this.placeSource === 'chosen' || (this.id !== '' && this.form.category !== '')) {
      this.offer = null;
      return;
    }
    const seq = ++this.suggestSeq;
    const r = await suggest(this.form.name, this.form.brand, $state.snapshot(this.form.aliases));
    if (seq !== this.suggestSeq || !r.ok) return; // choose() also moves seq on
    const fits = r.value.key !== '' && (this.base === '' || r.value.key === this.base || r.value.group === this.base);
    if (this.id !== '') {
      this.offer = r.value.key === '' ? null : r.value;
    } else if (fits) {
      this.form.category = r.value.key;
      this.placeLabel = r.value.label;
      this.placeSource = 'suggested';
    } else if (this.placeSource === 'suggested') {
      this.form.category = this.base; // the guess no longer holds: back to where it started
      this.placeLabel = this.baseLabel;
      this.placeSource = 'saved';
    }
  }

  /** requestClose resolves true when the panel may close: nothing unsaved, or the owner chose to discard. */
  async requestClose(): Promise<boolean> {
    if (!this.dirty) return true;
    const a = await dialogs.ask({
      title: en.product.discardTitle,
      body: en.product.discardBody,
      confirm: en.product.discard,
      cancel: en.product.keepEditing,
      tone: 'danger',
    });
    return a.ok;
  }

  private loaded(d: ProductDetail): void {
    this.detail = d;
    this.id = d.row.id;
    this.form = copy(d.form);
    this.snapshot = JSON.stringify(this.form);
    this.errors = {};
    this.placeLabel = d.place.label;
    this.placeSource = 'saved';
    this.offer = null;
  }
}
