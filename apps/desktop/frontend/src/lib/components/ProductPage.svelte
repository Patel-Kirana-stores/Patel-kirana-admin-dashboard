<script lang="ts">
  // Adding or editing one product: a calm page in place of the list, one
  // column, the important fields first (DESIGN.md §6.3).
  import { onMount, untrack } from 'svelte';
  import { dialogs } from '../feedback/dialogs.svelte';
  import { en } from '../i18n/en';
  import { ProductEditor } from '../stores/editor.svelte';
  import { shelves } from '../stores/shelves.svelte';
  import Button from './Button.svelte';
  import CategoryManager from './CategoryManager.svelte';
  import CategoryPicker from './CategoryPicker.svelte';
  import Icon from './Icon.svelte';
  import PriceHistory from './PriceHistory.svelte';
  import ProductFields from './ProductFields.svelte';

  interface Props {
    /** '' to add a new product */
    id: string;
    name?: string;
    /** a new product's starting shelf key and its label */
    category?: string;
    categoryLabel?: string;
    onclose: () => void;
    onchanged: () => void;
  }

  let { id, name = '', category = '', categoryLabel = '', onclose, onchanged }: Props = $props();

  const ed = new ProductEditor(() => {
    onchanged();
  });
  let nameInput: HTMLInputElement | undefined = $state();
  let picking = $state(false);
  let managing = $state(false);
  let history = $state(false);

  onMount(() => {
    void shelves.load();
    void ed.open(id, name, category, categoryLabel).then(() => nameInput?.focus());
  });

  // Guess the shelf again whenever what identifies the product changes.
  // untrack: the effect follows these fields, not everything suggest reads.
  $effect(() => {
    const identity = [ed.form.name, ed.form.brand, ...ed.form.aliases, shelves.items.length].join('\n');
    untrack(() => {
      ed.suggestOnChange(identity);
    });
  });

  function pick(key: string, label: string): void {
    ed.choose(key, label);
  }

  async function close(): Promise<void> {
    if (await ed.requestClose()) onclose();
  }

  async function saveAndClose(): Promise<void> {
    if (await ed.save()) onclose();
  }

  function onkeydown(e: KeyboardEvent): void {
    if (dialogs.current || picking || managing) return; // the open dialog owns its keys
    if (e.key === 'Escape') {
      e.preventDefault();
      void close();
    } else if (e.ctrlKey && e.key.toLowerCase() === 's') {
      e.preventDefault();
      void saveAndClose();
    }
  }
</script>

<svelte:window {onkeydown} />

<div class="page">
  <button type="button" class="back" title={en.product.backTitle} onclick={() => void close()}>
    <Icon name="arrowLeft" />{en.product.back}
  </button>
  <header>
    <h1>{ed.id ? en.product.editTitle : en.product.newTitle}</h1>
    {#if ed.detail}
      <span class="checked" class:stale={ed.detail.row.stale}>{en.product.checked(ed.detail.row.checkedDays, ed.detail.row.stale)}</span>
    {/if}
  </header>

  <section class="card">
    <ProductFields {ed} bind:nameInput onshelf={() => (picking = true)} />
  </section>

  <footer>
    <Button variant="primary" disabled={ed.busy} onclick={() => void saveAndClose()}>{en.product.save}</Button>
    <Button disabled={ed.busy} onclick={() => void close()}>{en.product.cancel}</Button>
    {#if ed.id}
      <Button variant="ghost" disabled={ed.busy} onclick={() => ed.markChecked()}>{en.product.markChecked}</Button>
    {/if}
    <span class="hint">{en.product.saveHint}</span>
  </footer>

  {#if ed.detail && ed.detail.history.length > 0}
    <button type="button" class="link" aria-expanded={history} onclick={() => (history = !history)}>
      {history ? en.product.hideHistory : en.product.showHistory(ed.detail.history.length)}
    </button>
    {#if history}<section class="card"><PriceHistory rows={ed.detail.history} /></section>{/if}
  {/if}
</div>

{#if picking}
  <CategoryPicker
    shelves={shelves.items}
    current={ed.form.category}
    onpick={pick}
    onmanage={() => {
      picking = false;
      managing = true;
    }}
    onclose={() => {
      picking = false;
      if (!managing) nameInput?.focus();
    }}
  />
{/if}

{#if managing}
  <CategoryManager
    {onchanged}
    onclose={() => {
      managing = false;
      // A category the product was on may be gone.
      if (ed.form.category && !shelves.items.some((g) => g.key === ed.form.category || g.subs.some((x) => x.key === ed.form.category))) {
        ed.choose('', '');
      }
      picking = true;
    }}
  />
{/if}

<style>
  .page {
    display: grid;
    gap: var(--space-5);
    width: 100%;
    max-width: var(--product-page-width);
    margin: 0 auto;
  }

  .back,
  .link {
    display: inline-flex;
    justify-self: start;
    align-items: center;
    gap: var(--space-2);
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    font: var(--type-label);
    font-weight: var(--weight-medium);
    color: var(--text-secondary);
    cursor: pointer;
  }

  .back:hover,
  .link:hover {
    color: var(--text-primary);
  }

  .back:focus-visible,
  .link:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  header {
    display: flex;
    align-items: baseline;
    gap: var(--space-3);
  }

  h1 {
    margin: 0;
    font: var(--type-page-title);
  }

  .checked {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .checked.stale {
    color: var(--warning);
  }

  .card {
    padding: var(--space-7);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface);
  }

  footer {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }

  .hint {
    margin-left: auto;
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
