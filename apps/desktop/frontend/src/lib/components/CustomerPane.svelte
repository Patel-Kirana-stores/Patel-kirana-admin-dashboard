<script lang="ts">
  import type { CustomerDetail } from '../api/khata';
  import { formatWhen } from '../format';
  import { en } from '../i18n/en';
  import { khata } from '../stores/khata.svelte';
  import { me } from '../stores/me.svelte';
  import Button from './Button.svelte';
  import EntryBox from './EntryBox.svelte';
  import Icon from './Icon.svelte';
  import LedgerList from './LedgerList.svelte';

  interface Props {
    detail: CustomerDetail;
    focusRequest: number;
    onedit: () => void;
    onopening: () => void;
  }

  let { detail, focusRequest, onedit, onopening }: Props = $props();
  const row = $derived(detail.row);
  const stateLabel = $derived(row.state === 'due' ? en.khata.owes : row.state === 'advance' ? en.khata.advance : en.khata.settled);
</script>

<article class="pane" aria-label={row.name}>
  <header>
    <div class="who">
      <h2>{row.name}{#if !row.active}<span class="badge">{en.khata.removedBadge}</span>{/if}</h2>
      <p class="sub">
        {#if row.phone}<span class="phone"><Icon name="phone" />{row.phone}</span>{/if}
        {#if row.note}<span>{row.note}</span>{/if}
        <span>{en.khata.customerSince(formatWhen(detail.since))}</span>
      </p>
    </div>
    <div class="balance {row.state}">
      <span class="label">{en.khata.balanceLabel} · {stateLabel}</span>
      <span class="value">{row.state === 'clear' ? '₹0' : row.balance}</span>
      <span class="label">
        {#if row.state === 'due'}{en.khata.dueFor(row.dueDays)}{/if}
        {#if row.limit}<span class:warn={row.overLimit}> · {row.overLimit ? en.khata.overLimit : en.khata.limit(row.limit)}</span>{/if}
      </span>
    </div>
  </header>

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

  <EntryBox {focusRequest} disabled={!row.active} />
  <LedgerList lines={detail.lines} total={detail.totalLines} customerId={row.id} />
</article>

<style>
  .pane {
    display: grid;
    gap: var(--space-5);
    padding: var(--space-6);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
  }

  header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: var(--space-5);
  }

  h2 {
    margin: 0;
    font: var(--type-title);
  }

  .sub {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-4);
    margin: var(--space-1) 0 0;
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .phone {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }

  .balance {
    display: grid;
    justify-items: end;
    text-align: right;
  }

  .label {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .value {
    font: var(--type-balance);
    font-variant-numeric: tabular-nums;
  }

  .due .value {
    color: var(--danger);
  }

  .advance .value {
    color: var(--success);
  }

  .clear .value {
    color: var(--text-secondary);
  }

  .warn {
    color: var(--warning);
    font-weight: var(--weight-medium);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .badge {
    margin-left: var(--space-2);
    padding: 0 var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--surface-sunken);
    font: var(--type-label);
    color: var(--text-muted);
    vertical-align: middle;
  }
</style>
