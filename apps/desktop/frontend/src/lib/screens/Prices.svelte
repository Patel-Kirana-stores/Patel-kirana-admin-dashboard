<script lang="ts">
  import { onDestroy } from 'svelte';
  import Button from '../components/Button.svelte';
  import Card from '../components/Card.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import ErrorBanner from '../components/ErrorBanner.svelte';
  import ImportDialog from '../components/ImportDialog.svelte';
  import ProductPanel from '../components/ProductPanel.svelte';
  import ResultList from '../components/ResultList.svelte';
  import SearchBox from '../components/SearchBox.svelte';
  import StaleView from '../components/StaleView.svelte';
  import type { ProductRow } from '../api/catalog';
  import { en } from '../i18n/en';
  import { me } from '../stores/me.svelte';
  import { nav } from '../stores/nav.svelte';
  import { PricesState } from '../stores/prices.svelte';

  const LIST_ID = 'price-results';
  const s = new PricesState(() => me.isOwner);

  $effect(() => {
    void s.search(s.query);
  });

  $effect(() => {
    if (me.isOwner) void s.loadStale();
  });

  $effect(() => {
    s.tracker.shown(s.query, s.result?.mode === 'results' ? (s.current?.id ?? null) : null);
  });

  onDestroy(() => {
    s.tracker.dispose();
  });

  const active = $derived.by(() => {
    const row = s.highlight >= 0 ? s.rows[s.highlight] : undefined;
    return row ? `${LIST_ID}-${row.id}` : undefined;
  });

  // Typed handlers: inline arrows in the markup lose their parameter types.
  function onnavigate(key: 'ArrowUp' | 'ArrowDown' | 'Enter'): void {
    s.navigate(key);
  }
  function onpick(row: ProductRow): void {
    s.pick(row);
  }
  function onmarkchecked(id: string): void {
    void s.markChecked(id);
  }
  function ondays(days: number): void {
    void s.setStaleDays(days);
  }

  function closePanel(): void {
    s.panel = null;
    nav.focusSearch();
  }
</script>

<Card>
  <SearchBox
    bind:value={s.query}
    size="large"
    label={en.prices.searchLabel}
    placeholder={en.prices.searchPlaceholder}
    focusRequest={nav.focusSearchRequest}
    autofocus
    {onnavigate}
    controls={LIST_ID}
    activeDescendant={active}
  />

  {#if s.failure}<ErrorBanner message={en.errors[s.failure]} />{/if}

  <div class="bar">
    <span class="label">
      {#if s.mode === 'search' && s.result && s.rows.length > 0}
        {s.result.mode === 'popular' ? en.prices.popular : en.prices.results(s.rows.length)}
      {/if}
    </span>
    {#if me.isOwner}
      {#if s.stale && s.stale.total > 0 && s.mode === 'search'}
        <Button variant="ghost" onclick={() => (s.mode = 'stale')}>{en.prices.staleButton(s.stale.total)}</Button>
      {/if}
      <Button variant="ghost" onclick={() => (s.importing = true)}>{en.prices.importCsv}</Button>
      <Button onclick={() => { s.addProduct(); }}>{en.prices.addProduct}</Button>
    {/if}
  </div>

  {#if s.mode === 'stale' && s.stale}
    <StaleView
      list={s.stale}
      {onmarkchecked}
      {ondays}
      onback={() => (s.mode = 'search')}
    />
  {:else if s.rows.length > 0}
    <ResultList id={LIST_ID} rows={s.rows} highlight={s.highlight} owner={me.isOwner} {onpick} />
  {:else if s.result?.mode === 'results'}
    <EmptyState text={en.prices.noMatch}>
      {#snippet action()}
        {#if me.isOwner}<Button variant="primary" onclick={() => { s.addProduct(); }}>{en.prices.addProduct}</Button>{/if}
      {/snippet}
    </EmptyState>
  {:else if s.result && s.result.total > 0}
    <EmptyState text={en.prices.typeToSearch(s.result.total)} />
  {:else}
    <EmptyState text={en.prices.empty} />
  {/if}
</Card>

{#if s.panel}
  {#key s.panel.id}
    <ProductPanel id={s.panel.id} name={s.panel.name} onclose={closePanel} onchanged={() => s.refresh()} />
  {/key}
{/if}

{#if s.importing}
  <ImportDialog onclose={() => (s.importing = false)} onimported={() => s.refresh()} />
{/if}

<style>
  .bar {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--target-min);
  }

  .label {
    flex: 1;
    font: var(--type-label);
    color: var(--text-secondary);
  }
</style>
