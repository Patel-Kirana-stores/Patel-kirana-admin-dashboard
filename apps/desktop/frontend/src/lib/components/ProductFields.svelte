<script lang="ts">
  import type { ProductForm } from '../api/catalog';
  import { en, fieldMessage } from '../i18n/en';
  import ChipsInput from './ChipsInput.svelte';
  import TextField from './TextField.svelte';

  interface Props {
    form: ProductForm;
    /** field → error code from Go */
    errors: Record<string, string>;
    nameInput?: HTMLInputElement;
  }

  let { form = $bindable(), errors, nameInput = $bindable() }: Props = $props();

  const err = (f: string): string => (errors[f] ? fieldMessage(errors[f]) : '');
</script>

<div class="fields">
  <TextField label={en.product.name} bind:value={form.name} bind:input={nameInput} error={err('name')} />
  <div class="pair">
    <TextField label={en.product.brand} bind:value={form.brand} error={err('brand')} optional />
    <TextField label={en.product.size} bind:value={form.size} error={err('size')} hint={en.product.sizeHint} optional />
  </div>
  <div class="trio">
    <TextField label={en.product.selling} bind:value={form.selling} error={err('selling')} prefix="₹" inputmode="decimal" />
    <TextField label={en.product.mrp} bind:value={form.mrp} error={err('mrp')} prefix="₹" inputmode="decimal" optional />
    <TextField
      label={en.product.purchase}
      bind:value={form.purchase}
      error={err('purchase')}
      prefix="₹"
      inputmode="decimal"
      optional
    />
  </div>
  <ChipsInput label={en.product.aliases} bind:values={form.aliases} hint={en.product.aliasesHint} error={err('aliases')} />
  <div class="pair">
    <TextField label={en.product.category} bind:value={form.category} error={err('category')} optional />
    <TextField label={en.product.supplier} bind:value={form.supplier} error={err('supplier')} optional />
  </div>
  <label class="check">
    <input type="checkbox" bind:checked={form.active} />
    {en.product.active}
  </label>
</div>

<style>
  .fields {
    display: grid;
    gap: var(--space-4);
  }

  .pair,
  .trio {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-3);
  }

  .trio {
    grid-template-columns: 1fr 1fr 1fr;
  }

  .check {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--target-min);
  }

  .check input {
    width: var(--icon-row);
    height: var(--icon-row);
    accent-color: var(--brand-900);
  }
</style>
