<script lang="ts">
  import { onMount } from 'svelte';
  import { dialogs } from '../feedback/dialogs.svelte';
  import { en } from '../i18n/en';
  import { ProductEditor } from '../stores/editor.svelte';
  import Button from './Button.svelte';
  import PriceHistory from './PriceHistory.svelte';
  import ProductFields from './ProductFields.svelte';

  interface Props {
    /** '' to add a new product */
    id: string;
    /** a new product's starting name, e.g. what was searched for */
    name?: string;
    onclose: () => void;
    onchanged: () => void;
  }

  let { id, name = '', onclose, onchanged }: Props = $props();

  const ed = new ProductEditor(() => {
    onchanged();
  });
  let nameInput: HTMLInputElement | undefined = $state();
  const titleId = $props.id();

  onMount(() => {
    void ed.open(id, name).then(() => nameInput?.focus());
  });

  async function close(): Promise<void> {
    if (await ed.requestClose()) onclose();
  }

  function onkeydown(e: KeyboardEvent): void {
    if (dialogs.current) return; // the dialog owns Esc while it is open
    if (e.key === 'Escape') {
      e.preventDefault();
      void close();
    } else if (e.ctrlKey && e.key.toLowerCase() === 's') {
      e.preventDefault();
      void ed.save();
    }
  }
</script>

<svelte:window {onkeydown} />

<aside class="panel" aria-labelledby={titleId}>
  <header>
    <h2 id={titleId}>{ed.id ? en.product.editTitle : en.product.newTitle}</h2>
    <Button variant="ghost" aria-label={en.product.close} onclick={() => void close()}>×</Button>
  </header>
  <div class="body">
    <ProductFields bind:form={ed.form} errors={ed.errors} bind:nameInput />
    {#if ed.detail}<PriceHistory rows={ed.detail.history} />{/if}
  </div>
  <footer>
    <Button variant="primary" disabled={ed.busy} onclick={() => ed.save()}>{en.product.save}</Button>
    {#if ed.id}
      <Button disabled={ed.busy} onclick={() => ed.markChecked()}>{en.product.markChecked}</Button>
    {/if}
    <span class="hint">{en.product.saveHint}</span>
  </footer>
</aside>

<style>
  .panel {
    position: fixed;
    top: 0;
    right: 0;
    bottom: 0;
    z-index: 1;
    display: flex;
    flex-direction: column;
    width: var(--panel-width);
    border-left: var(--border-width) solid var(--border);
    background: var(--surface);
    box-shadow: var(--shadow-panel);
    animation: slide-in var(--motion) var(--ease-out);
  }

  @keyframes slide-in {
    from {
      opacity: 0;
      transform: translateX(var(--space-4));
    }
  }

  header,
  footer {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-4) var(--space-6);
  }

  header {
    justify-content: space-between;
    border-bottom: var(--border-width) solid var(--border);
  }

  h2 {
    margin: 0;
    font: var(--type-heading);
  }

  .body {
    display: grid;
    flex: 1;
    align-content: start;
    gap: var(--space-6);
    padding: var(--space-6);
    overflow-y: auto;
  }

  footer {
    border-top: var(--border-width) solid var(--border);
  }

  .hint {
    margin-left: auto;
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
