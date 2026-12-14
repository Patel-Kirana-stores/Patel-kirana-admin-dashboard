<script lang="ts">
  import type { CustomerDetail } from '../api/khata';
  import { formatWhen } from '../format';
  import { en } from '../i18n/en';
  import { khata } from '../stores/khata.svelte';
  import { me } from '../stores/me.svelte';
  import Button from './Button.svelte';
  import CounterHeader from './CounterHeader.svelte';
  import LedgerList from './LedgerList.svelte';

  // The full khata of one customer (DESIGN.md §6.4): every entry with Undo
  // and Reverse, and the owner's customer actions. Reached from the amount
  // step; Back returns there.
  interface Props {
    detail: CustomerDetail;
    onedit: () => void;
    onopening: () => void;
    onback: () => void;
  }

  let { detail, onedit, onopening, onback }: Props = $props();
  const row = $derived(detail.row);

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Escape' && !e.defaultPrevented && !document.querySelector('dialog[open]')) {
      e.preventDefault();
      onback();
    }
  }
</script>

<svelte:window {onkeydown} />

<article class="pane" aria-label={row.name}>
  <CounterHeader {row} onleave={onback} />
  <p class="since">{en.khata.customerSince(formatWhen(detail.since))}</p>

  {#if me.isOwner}
    <div class="actions">
      <Button small icon="pencil" onclick={onedit}>{en.khata.edit}</Button>
      {#if !detail.hasOpening && row.active}
        <Button small icon="notebook" onclick={onopening}>{en.khata.opening}</Button>
      {/if}
      {#if row.active}
        <Button small variant="ghost" icon="trash" onclick={() => void khata.setActive(false)}>{en.khata.remove}</Button>
      {:else}
        <Button small icon="undo" onclick={() => void khata.setActive(true)}>{en.khata.restore}</Button>
      {/if}
    </div>
  {/if}

  <LedgerList lines={detail.lines} total={detail.totalLines} customerId={row.id} hasPhone={row.phone !== ''} />
</article>

<style>
  .pane {
    display: grid;
    gap: var(--space-4);
  }

  .since {
    margin: calc(-1 * var(--space-2)) 0 0;
    padding-left: calc(var(--control-height) + var(--space-3));
    font: var(--type-label);
    color: var(--text-muted);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
</style>
