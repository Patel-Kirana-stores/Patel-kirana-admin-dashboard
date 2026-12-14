<script lang="ts">
  // The product form, in the order a shopkeeper thinks of a product: what
  // it is, where it sits, what it costs. Rarely needed fields wait behind
  // "More details" (DESIGN.md §6.3).
  import { en, fieldMessage } from '../i18n/en';
  import type { ProductEditor } from '../stores/editor.svelte';
  import ChipsInput from './ChipsInput.svelte';
  import Icon from './Icon.svelte';
  import ShelfLine from './ShelfLine.svelte';
  import TextField from './TextField.svelte';

  interface Props {
    ed: ProductEditor;
    nameInput?: HTMLInputElement;
    /** opens the shelf picker */
    onshelf: () => void;
  }

  let { ed, nameInput = $bindable(), onshelf }: Props = $props();

  const id = $props.id();
  const err = (f: string): string => (ed.errors[f] ? fieldMessage(ed.errors[f]) : '');
  const DETAIL_FIELDS = ['purchase', 'aliases', 'supplier'];
  let more = $state(false);

  // A problem in a hidden field must not stay hidden.
  $effect(() => {
    if (DETAIL_FIELDS.some((f) => ed.errors[f])) more = true;
  });
</script>

<div class="fields">
  <TextField label={en.product.name} bind:value={ed.form.name} bind:input={nameInput} placeholder={en.product.namePlaceholder} error={err('name')} />
  <TextField label={en.product.nameMr} bind:value={ed.form.nameMr} error={err('nameMr')} hint={en.product.nameMrHint} optional />
  <ShelfLine
    label={ed.placeLabel}
    source={ed.placeSource}
    offer={ed.offer?.label ?? ''}
    error={err('category')}
    onchange={onshelf}
    onuse={() => {
      ed.useOffer();
    }}
  />
  <div class="pair">
    <TextField label={en.product.brand} bind:value={ed.form.brand} error={err('brand')} optional />
    <TextField label={en.product.size} bind:value={ed.form.size} error={err('size')} hint={en.product.sizeHint} optional />
  </div>
  <div class="pair">
    <TextField label={en.product.selling} bind:value={ed.form.selling} error={err('selling')} prefix="₹" inputmode="decimal" />
    <TextField
      label={en.product.mrp}
      bind:value={ed.form.mrp}
      error={err('mrp')}
      hint={en.product.mrpHint}
      prefix="₹"
      inputmode="decimal"
      optional
    />
  </div>
  <details bind:open={more}>
    <summary>
      <span class="chevron"><Icon name="chevron" /></span>
      <span class="title">{en.product.more}</span>
      <span class="hint">{en.product.moreHint}</span>
    </summary>
    <div class="more">
      <div class="pair">
        <TextField
          label={en.product.purchase}
          bind:value={ed.form.purchase}
          error={err('purchase')}
          hint={en.product.purchaseHint}
          prefix="₹"
          inputmode="decimal"
          optional
        />
        <TextField label={en.product.supplier} bind:value={ed.form.supplier} error={err('supplier')} optional />
      </div>
      <ChipsInput label={en.product.aliases} bind:values={ed.form.aliases} hint={en.product.aliasesHint} error={err('aliases')} />
      <div>
        <label class="check">
          <input type="checkbox" bind:checked={ed.form.active} aria-describedby="{id}-active" />
          {en.product.active}
        </label>
        <span class="hint indent" id="{id}-active">{en.product.activeHint}</span>
      </div>
    </div>
  </details>
</div>

<style>
  .fields,
  .more {
    display: grid;
    gap: var(--space-5);
  }

  .more {
    padding-top: var(--space-4);
  }

  .pair {
    display: grid;
    grid-template-columns: 1fr 1fr;
    align-items: start; /* a hint under one field must not push the other's input down */
    gap: var(--space-4);
  }

  details {
    border-top: var(--border-width) solid var(--border);
    padding-top: var(--space-4);
  }

  summary {
    display: flex;
    list-style: none;
    align-items: baseline;
    gap: var(--space-3);
    border-radius: var(--radius-sm);
    cursor: pointer;
  }

  summary::-webkit-details-marker {
    display: none;
  }

  .chevron {
    display: inline-flex;
    align-self: center;
    color: var(--text-secondary);
    transition: transform var(--motion-fast) var(--ease-out);
  }

  details[open] .chevron {
    transform: rotate(90deg);
  }

  summary:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .title {
    font: var(--type-heading);
  }

  .hint {
    display: block;
    font: var(--type-label);
    color: var(--text-muted);
  }

  summary .hint {
    display: inline;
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
    margin: 0;
    accent-color: var(--primary);
  }

  .indent {
    padding-left: calc(var(--icon-row) + var(--space-2));
  }
</style>
