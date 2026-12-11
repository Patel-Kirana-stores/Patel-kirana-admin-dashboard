<script lang="ts">
  // Under the product name: which shelf the product goes on, where that
  // came from, and a way to change it.
  import { en } from '../i18n/en';
  import type { PlaceSource } from '../stores/editor.svelte';
  import Button from './Button.svelte';
  import Icon from './Icon.svelte';

  interface Props {
    label: string;
    source: PlaceSource;
    /** Go's guess for a saved product without a shelf */
    offer: string;
    error?: string;
    onchange: () => void;
    onuse: () => void;
  }

  let { label, source, offer, error = '', onchange, onuse }: Props = $props();
</script>

<div class="shelf" class:unset={label === ''} class:invalid={error !== ''}>
  <Icon name="tag" />
  <div class="what">
    <span class="caption">{en.product.shelf}</span>
    {#if label}
      <strong>{label}</strong>
      {#if source === 'suggested'}<span class="note">{en.product.suggested}</span>{/if}
    {:else if offer}
      <span>{en.product.notSorted} · {en.product.offer(offer)}</span>
    {:else}
      <span>{en.product.notSorted}</span>
    {/if}
    {#if error}<span class="error">{error}</span>{/if}
  </div>
  {#if offer && !label}<Button small onclick={onuse}>{en.product.useOffer}</Button>{/if}
  <Button small variant={label ? 'ghost' : 'secondary'} onclick={onchange}>{label ? en.product.change : en.product.choose}</Button>
</div>

<style>
  .shelf {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius);
    background: var(--surface-sunken);
    color: var(--text-secondary);
  }

  .unset {
    background: var(--warning-bg);
  }

  .invalid {
    background: var(--danger-bg);
  }

  .what {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-1) var(--space-2);
    min-width: 0;
  }

  .caption {
    font: var(--type-label);
    color: var(--text-muted);
  }

  strong {
    font-weight: var(--weight-strong);
    color: var(--text-primary);
  }

  .note {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .error {
    flex-basis: 100%;
    font: var(--type-label);
    color: var(--danger);
  }
</style>
