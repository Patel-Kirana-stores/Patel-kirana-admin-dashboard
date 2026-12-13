<script lang="ts">
  import type { CustomerRow } from '../api/khata';
  import { en } from '../i18n/en';
  import Icon from './Icon.svelte';

  // The customer at the top of every khata step: a way back, who it is,
  // and what they owe, large.
  interface Props {
    row: CustomerRow;
    onleave: () => void;
    backLabel?: string;
  }

  let { row, onleave, backLabel = en.khata.counter.back }: Props = $props();
  const stateLabel = $derived(row.state === 'due' ? en.khata.owes : row.state === 'advance' ? en.khata.advance : en.khata.settled);
</script>

<header>
  <button type="button" class="back" title={backLabel} onclick={onleave}><Icon name="arrowLeft" label={backLabel} /></button>
  <div class="who">
    <h2>{row.name}{#if !row.active}<span class="badge">{en.khata.removedBadge}</span>{/if}</h2>
    {#if row.note || row.phone}<p class="sub">{[row.note, row.phone].filter(Boolean).join(' · ')}</p>{/if}
  </div>
  <div class="balance {row.state}">
    <span class="label">{stateLabel}{#if row.state === 'due'}&nbsp;· {en.khata.dueFor(row.dueDays)}{/if}</span>
    <span class="value">{row.state === 'clear' ? '₹0' : row.balance}</span>
    {#if row.limit}<span class="label" class:warn={row.overLimit}>{row.overLimit ? en.khata.overLimit : en.khata.limit(row.limit)}</span>{/if}
  </div>
</header>

<style>
  header {
    display: flex;
    align-items: flex-start;
    gap: var(--space-3);
  }

  .back {
    display: inline-grid;
    flex: none;
    place-items: center;
    width: var(--control-height);
    height: var(--control-height);
    padding: 0;
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
    color: var(--text-secondary);
    cursor: pointer;
  }

  .back:hover {
    background: var(--surface-hover);
    color: var(--text-primary);
  }

  .back:focus-visible {
    box-shadow: var(--focus-ring);
  }

  .who {
    flex: 1;
    min-width: 0;
  }

  h2 {
    margin: 0;
    font: var(--type-page-title);
  }

  .sub {
    margin: 0;
    font: var(--type-label);
    color: var(--text-secondary);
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
