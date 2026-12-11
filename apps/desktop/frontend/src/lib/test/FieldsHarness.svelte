<script lang="ts">
  // Holds a product form in reactive state, as the product panel does, so
  // tests can drive ProductFields' two-way bindings.
  import type { ProductForm } from '../api/catalog';
  import ProductFields from '../components/ProductFields.svelte';

  interface Props {
    initial: ProductForm;
    errors?: Record<string, string>;
    onform?: (f: ProductForm) => void;
  }

  let { initial, errors = {}, onform }: Props = $props();
  // svelte-ignore state_referenced_locally
  let form = $state(structuredClone(initial));

  $effect(() => {
    onform?.($state.snapshot(form));
  });
</script>

<ProductFields bind:form {errors} />
