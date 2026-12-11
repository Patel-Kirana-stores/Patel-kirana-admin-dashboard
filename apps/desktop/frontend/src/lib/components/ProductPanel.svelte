<script lang="ts">
  import { onMount } from 'svelte';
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

  function close(): void {
    if (ed.requestClose()) onclose();
  }

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Escape') {
      e.preventDefault();
      if (ed.confirmDiscard) ed.confirmDiscard = false;
      else close();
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
    <Button variant="ghost" aria-label={en.product.close} onclick={close}>×</Button>
  </header>
  <div class="body">
    <ProductFields bind:form={ed.form} errors={ed.errors} bind:nameInput />
    {#if ed.detail}<PriceHistory rows={ed.detail.history} />{/if}
  </div>
  <footer>
    {#if ed.confirmDiscard}
      <span class="question">{en.product.discardQuestion}</span>
      <Button variant="danger" onclick={onclose}>{en.product.discard}</Button>
      <Button onclick={() => (ed.confirmDiscard = false)}>{en.product.keepEditing}</Button>
    {:else}
      <Button variant="primary" disabled={ed.busy} onclick={() => ed.save()}>{en.product.save}</Button>
      {#if ed.id}
        <Button disabled={ed.busy} onclick={() => ed.markChecked()}>{en.product.markChecked}</Button>
      {/if}
    {/if}
    <p class="status" aria-live="polite">{ed.status}</p>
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

  .question {
    font-weight: var(--weight-strong);
  }

  .status {
    flex-basis: 100%;
    min-height: var(--space-5);
    margin: 0;
    font: var(--type-label);
    color: var(--text-secondary);
  }
</style>
