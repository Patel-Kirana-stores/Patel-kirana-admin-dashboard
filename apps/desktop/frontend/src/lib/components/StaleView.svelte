<script lang="ts">
  import type { StaleList } from '../api/catalog';
  import { en } from '../i18n/en';
  import Button from './Button.svelte';
  import EmptyState from './EmptyState.svelte';
  import ProductHeader from './ProductHeader.svelte';
  import ProductLine from './ProductLine.svelte';

  interface Props {
    list: StaleList;
    onmarkchecked: (id: string) => void;
    ondays: (days: number) => void;
    onback: () => void;
  }

  let { list, onmarkchecked, ondays, onback }: Props = $props();

  const CHOICES = [7, 14, 30, 60, 90];
  const choices = $derived(CHOICES.includes(list.days) ? CHOICES : [...CHOICES, list.days].sort((a, b) => a - b));
</script>

<div class="head">
  <label>
    {en.stale.heading}
    <select
      aria-label={en.stale.daysLabel}
      value={list.days}
      onchange={(e) => {
        ondays(Number(e.currentTarget.value));
      }}
    >
      {#each choices as d (d)}<option value={d}>{d}</option>{/each}
    </select>
    {en.stale.days} · {en.stale.count(list.total)}
  </label>
  <Button variant="ghost" onclick={onback}>{en.stale.back}</Button>
</div>

{#if list.rows.length === 0}
  <EmptyState text={en.stale.none} />
{:else}
  <ProductHeader />
  <ul>
    {#each list.rows as row (row.id)}
      <li>
        <ProductLine {row} />
        <Button
          small
          aria-label={en.stale.markCheckedLabel(row.name)}
          onclick={() => {
            onmarkchecked(row.id);
          }}>{en.stale.markChecked}</Button
        >
      </li>
    {/each}
  </ul>
{/if}

<style>
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    padding: 0 var(--space-6) var(--space-4);
    color: var(--text-secondary);
  }

  select {
    height: var(--target-min);
    margin: 0 var(--space-1);
    padding: 0 var(--space-2);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface);
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: grid;
    grid-template-columns: var(--table-columns);
    align-items: center;
    gap: var(--space-4);
    min-height: var(--row-min-height);
    padding: var(--space-2) var(--space-6);
    border-bottom: var(--border-width) solid var(--border);
  }

  li:last-child {
    border-bottom: 0;
  }
</style>
