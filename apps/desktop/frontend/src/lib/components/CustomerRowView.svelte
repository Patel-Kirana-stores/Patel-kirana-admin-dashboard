<script lang="ts">
  import type { CustomerRow } from '../api/khata';
  import { en } from '../i18n/en';

  interface Props {
    row: CustomerRow;
    id: string;
    selected: boolean;
    highlighted: boolean;
    onselect: () => void;
  }

  let { row, id, selected, highlighted, onselect }: Props = $props();

  const sub = $derived(
    [row.note, row.phone].filter(Boolean).join(' · '),
  );
</script>

<!-- svelte-ignore a11y_click_events_have_key_events (the search box drives the list with ↑/↓/Enter) -->
<li {id} role="option" aria-selected={selected} class:selected class:highlighted onclick={onselect}>
  <span class="avatar" aria-hidden="true">{row.name.slice(0, 1).toUpperCase()}</span>
  <span class="who">
    <span class="name">{row.name}{#if !row.active}<span class="badge">{en.khata.removedBadge}</span>{/if}</span>
    {#if sub}<span class="sub">{sub}</span>{/if}
  </span>
  <span class="money {row.state}">
    <span class="amount">{row.state === 'clear' ? '—' : row.balance}</span>
    <span class="sub">
      {#if row.state === 'due'}{en.khata.dueFor(row.dueDays)}{:else if row.state === 'advance'}{en.khata.advance}{:else}{en.khata.settled}{/if}
      {#if row.overLimit}<span class="limit">&nbsp;· {en.khata.overLimit}</span>{/if}
    </span>
  </span>
</li>

<style>
  li {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--row-min-height);
    padding: var(--space-2) var(--space-4);
    border-bottom: var(--border-width) solid var(--border);
    cursor: pointer;
  }

  li:hover,
  li.highlighted {
    background: var(--surface-hover);
  }

  li.selected {
    background: var(--brand-50);
    box-shadow: inset var(--nav-marker) 0 0 var(--primary);
  }

  .avatar {
    display: grid;
    place-items: center;
    width: var(--avatar-size);
    height: var(--avatar-size);
    border-radius: var(--radius-full);
    background: var(--surface-selected);
    color: var(--text-secondary);
    font: var(--type-label);
    font-weight: var(--weight-strong);
  }

  .selected .avatar {
    background: var(--primary);
    color: var(--text-on-brand);
  }

  .who,
  .money {
    display: grid;
    min-width: 0;
  }

  .money {
    justify-items: end;
    text-align: right;
  }

  .name {
    overflow: hidden;
    font-weight: var(--weight-medium);
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .sub {
    overflow: hidden;
    font: var(--type-label);
    color: var(--text-muted);
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .amount {
    font-weight: var(--weight-strong);
    font-variant-numeric: tabular-nums;
  }

  .due .amount {
    color: var(--danger);
  }

  .advance .amount {
    color: var(--success);
  }

  .clear .amount {
    color: var(--text-muted);
  }

  .limit {
    color: var(--warning);
    font-weight: var(--weight-medium);
  }

  .badge {
    margin-left: var(--space-2);
    padding: 0 var(--space-1);
    border-radius: var(--radius-sm);
    background: var(--surface-sunken);
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
