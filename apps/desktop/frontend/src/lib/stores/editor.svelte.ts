// State of the product panel: the form being edited, its errors and
// whether it has unsaved changes. Go validates and saves; this only holds
// what the panel shows.
import { emptyForm, markChecked, product, save, type ProductDetail, type ProductForm } from '../api/catalog';
import { dialogs } from '../feedback/dialogs.svelte';
import { toasts } from '../feedback/toasts.svelte';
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
  busy = $state(false);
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
  }
}
