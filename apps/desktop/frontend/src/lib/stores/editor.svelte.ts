// State of the product panel: the form being edited, its errors and
// whether it has unsaved changes. Go validates and saves; this only holds
// what the panel shows.
import { emptyForm, markChecked, product, save, type ProductDetail, type ProductForm } from '../api/catalog';
import { en } from '../i18n/en';

function copy(f: ProductForm): ProductForm {
  return { ...f, aliases: [...f.aliases] };
}

export class ProductEditor {
  /** '' while adding a new product */
  id = $state('');
  form = $state<ProductForm>(emptyForm());
  detail = $state<ProductDetail | null>(null);
  errors = $state<Record<string, string>>({});
  status = $state('');
  busy = $state(false);
  confirmDiscard = $state(false);
  private snapshot = $state(JSON.stringify(emptyForm()));

  constructor(private readonly onchanged: () => void) {}

  get dirty(): boolean {
    return JSON.stringify(this.form) !== this.snapshot;
  }

  async open(id: string, name = ''): Promise<void> {
    this.id = id;
    if (id === '') {
      this.form = emptyForm(name);
      this.snapshot = JSON.stringify(this.form);
      return;
    }
    const r = await product(id);
    if (r.ok) this.loaded(r.value);
    else this.status = en.errors[r.code];
  }

  async save(): Promise<void> {
    if (this.busy) return;
    this.busy = true;
    const r = await save(this.id, copy($state.snapshot(this.form)));
    this.busy = false;
    if (r.ok) {
      this.loaded(r.value);
      this.status = en.product.saved;
      this.onchanged();
    } else {
      this.errors = r.fields;
      this.status = en.errors[r.code];
    }
  }

  async markChecked(): Promise<void> {
    if (this.busy || this.id === '') return;
    this.busy = true;
    const r = await markChecked(this.id);
    this.busy = false;
    if (r.ok) {
      this.detail = r.value;
      this.status = en.product.checked;
      this.onchanged();
    } else {
      this.status = en.errors[r.code];
    }
  }

  /** requestClose returns true when the panel may close now. */
  requestClose(): boolean {
    if (!this.dirty) return true;
    this.confirmDiscard = true;
    return false;
  }

  private loaded(d: ProductDetail): void {
    this.detail = d;
    this.id = d.row.id;
    this.form = copy(d.form);
    this.snapshot = JSON.stringify(this.form);
    this.errors = {};
    this.confirmDiscard = false;
  }
}
