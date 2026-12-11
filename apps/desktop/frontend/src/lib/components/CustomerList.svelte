<script lang="ts">
  import { untrack } from 'svelte';
  import type { CustomerFilter, CustomerSort } from '../api/khata';
  import { en } from '../i18n/en';
  import { khata } from '../stores/khata.svelte';
  import { nav } from '../stores/nav.svelte';
  import Button from './Button.svelte';
  import CustomerRowView from './CustomerRowView.svelte';
  import EmptyState from './EmptyState.svelte';
  import SearchBox from './SearchBox.svelte';

  // DESIGN.md §6.4: search, Dues filter, sort; ↑/↓ moves, Enter opens.
  interface Props {
    onadd: (name: string) => void;
  }

  let { onadd }: Props = $props();
  const listId = $props.id();
  let text = $state(khata.query.text);
  let active = $state(0);

  const FILTERS: CustomerFilter[] = ['all', 'dues', 'removed'];
  const SORTS: CustomerSort[] = ['name', 'amount', 'oldest', 'recent'];
  const rows = $derived(khata.overview?.rows ?? []);
  const counts = $derived(khata.overview?.counts);
  const activeId = $derived.by(() => {
    const r = rows[active];
    return r ? `${listId}-${r.id}` : undefined;
  });

  $effect(() => {
    const t = text;
    untrack(() => {
      if (t === khata.query.text) return;
      khata.setQuery({ text: t });
      active = 0;
    });
  });

  function navigate(key: 'ArrowUp' | 'ArrowDown' | 'Enter'): void {
    if (rows.length === 0) {
      if (key === 'Enter' && text.trim() !== '' && khata.query.filter !== 'removed') onadd(text.trim());
      return;
    }
    if (key === 'ArrowDown') active = Math.min(active + 1, rows.length - 1);
    else if (key === 'ArrowUp') active = Math.max(active - 1, 0);
    else {
      const r = rows[active];
      if (r) void khata.select(r.id);
    }
  }

  function emptyText(): string {
    if (khata.query.text.trim() !== '') return en.khata.noMatch;
    if (khata.query.filter === 'dues') return en.khata.noDues;
    if (khata.query.filter === 'removed') return en.khata.noRemoved;
    return en.khata.noCustomers;
  }
</script>

<div class="list-card">
  <div class="tools">
    <SearchBox
      bind:value={text}
      label={en.khata.searchLabel}
      placeholder={en.khata.searchPlaceholder}
      focusRequest={nav.focusSearchRequest}
      onnavigate={navigate}
      controls={listId}
      activeDescendant={activeId}
    />
    <div class="row">
      <div class="tabs" role="tablist" aria-label={en.khata.filterLabel}>
        {#each FILTERS as f (f)}
          <button
            type="button"
            role="tab"
            aria-selected={khata.query.filter === f}
            class="tab"
            class:on={khata.query.filter === f}
            onclick={() => {
              khata.setQuery({ filter: f, sort: f === 'dues' && khata.query.sort === 'name' ? 'amount' : khata.query.sort });
              active = 0;
            }}
          >
            {en.khata.filters[f]}{#if counts}<span class="count">{counts[f]}</span>{/if}
          </button>
        {/each}
      </div>
      <label class="sort">
        <span class="sr">{en.khata.sortLabel}</span>
        <select value={khata.query.sort} onchange={(e) => { khata.setQuery({ sort: e.currentTarget.value as CustomerSort }); }}>
          {#each SORTS as s (s)}<option value={s}>{en.khata.sorts[s]}</option>{/each}
        </select>
      </label>
    </div>
  </div>
  {#if rows.length === 0}
    <EmptyState text={emptyText()}>
      {#snippet action()}
        {#if khata.query.filter !== 'removed'}
          <Button icon="userPlus" onclick={() => { onadd(text.trim()); }}>
            {text.trim() ? en.khata.addNamed(text.trim()) : en.khata.addCustomer}
          </Button>
        {/if}
      {/snippet}
    </EmptyState>
  {:else}
    <ul id={listId} role="listbox" aria-label={en.khata.customersHeading}>
      {#each rows as r, i (r.id)}
        <CustomerRowView
          row={r}
          id="{listId}-{r.id}"
          selected={r.id === khata.selectedId}
          highlighted={i === active}
          onselect={() => { active = i; void khata.select(r.id); }}
        />
      {/each}
    </ul>
  {/if}
</div>

<style>
  .list-card {
    display: flex;
    flex-direction: column;
    min-width: 0;
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
    overflow: hidden;
  }

  .tools {
    display: grid;
    /* minmax(0, …) lets the tabs-and-sort row shrink instead of pushing past the card */
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-3);
    padding: var(--space-4);
    border-bottom: var(--border-width) solid var(--border);
  }

  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
  }

  .tabs {
    display: flex;
    gap: 2px;
    padding: 2px;
    border-radius: var(--radius);
    background: var(--surface-sunken);
  }

  .tab {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    height: var(--chip-height);
    padding: 0 var(--space-2);
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--text-secondary);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    cursor: pointer;
  }

  .tab.on {
    background: var(--surface);
    color: var(--text-primary);
    box-shadow: 0 0 0 var(--border-width) var(--border);
  }

  .count {
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }

  select {
    min-width: 0;
    height: var(--chip-height);
    padding: 0 var(--space-2);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: var(--surface);
    font: var(--type-label);
  }

  .sr {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }


  ul {
    max-height: calc(100vh - 340px);
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }
</style>
