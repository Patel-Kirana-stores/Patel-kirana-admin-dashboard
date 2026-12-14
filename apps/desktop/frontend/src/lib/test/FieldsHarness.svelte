<script lang="ts">
  // Holds a ProductEditor, as the product page does, so tests can drive
  // ProductFields' two-way bindings and see the form it edits.
  import type { ProductForm } from '../api/catalog';
  import ProductFields from '../components/ProductFields.svelte';
  import { ProductEditor } from '../stores/editor.svelte';

  interface Props {
    initial: ProductForm;
    errors?: Record<string, string>;
    label?: string;
    offer?: { key: string; label: string } | null;
    onform?: (f: ProductForm) => void;
    onshelf?: () => void;
  }

  let { initial, errors = {}, label = '', offer = null, onform, onshelf = () => {} }: Props = $props();
  const ed = new ProductEditor(() => {});
  // svelte-ignore state_referenced_locally
  ed.form = structuredClone(initial);
  // svelte-ignore state_referenced_locally
  ed.errors = errors;
  // svelte-ignore state_referenced_locally
  ed.placeLabel = label;
  // svelte-ignore state_referenced_locally
  ed.offer = offer;

  $effect(() => {
    onform?.($state.snapshot(ed.form));
  });
</script>

<ProductFields {ed} {onshelf} />
