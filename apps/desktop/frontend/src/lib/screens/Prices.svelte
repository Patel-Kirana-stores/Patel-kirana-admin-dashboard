<script lang="ts">
  import { onDestroy } from 'svelte';
  import type { ProductRow } from '../api/catalog';
  import Button from '../components/Button.svelte';
  import Card from '../components/Card.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import ErrorBanner from '../components/ErrorBanner.svelte';
  import ImportDialog from '../components/ImportDialog.svelte';
  import PageHeader from '../components/PageHeader.svelte';
  import ProductPanel from '../components/ProductPanel.svelte';
  import ResultList from '../components/ResultList.svelte';
  import SearchBox from '../components/SearchBox.svelte';
  import StaleView from '../components/StaleView.svelte';
  import MetricStrip from '../components/MetricStrip.svelte';
  import { en } from '../i18n/en';
  import { me } from '../stores/me.svelte';
  import { nav } from '../stores/nav.svelte';
  import { PricesState } from '../stores/prices.svelte';
  import { shop } from '../stores/shop.svelte';

  const LIST_ID = 'price-results';
  const s = new PricesState(() => me.isOwner);

  $effect(() => {
    void s.search(s.query);
  });

  $effect(() => {
    void s.loadSummary();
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
  function onchanged(): void {
    void s.refresh();
    void shop.load();
  }

  function closePanel(): void {
    s.panel = null;
    nav.focusSearch();
  }
</script>

<div class="page">
  <PageHeader title={en.prices.title} subtitle={en.prices.subtitle}>
    {#snippet actions()}
      {#if me.isOwner}
        <Button icon="fileImport" onclick={() => (s.importing = true)}>{en.prices.importCsv}</Button>
        <Button variant="primary" icon="plus" onclick={() => { s.addProduct(); }}>{en.prices.addProduct}</Button>
      {/if}
    {/snippet}
  </PageHeader>

  {#if s.failure}<ErrorBanner message={en.errors[s.failure]} />{/if}

  {#if s.summary}
    <MetricStrip summary={s.summary} pendingUploads={shop.pendingUploads} onstale={me.isOwner ? () => s.openStale() : undefined} />
  {/if}

  <Card flush>
    <div class="top">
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
      {#if s.mode === 'search' && s.result && s.rows.length > 0}
        <p class="label">{s.result.mode === 'popular' ? en.prices.browse(s.rows.length, s.result.total) : en.prices.results(s.rows.length)}</p>
      {/if}
    </div>

    {#if s.mode === 'stale' && s.stale}
      <StaleView list={s.stale} {onmarkchecked} {ondays} onback={() => (s.mode = 'search')} />
    {:else if s.rows.length > 0}
      <ResultList id={LIST_ID} rows={s.rows} highlight={s.highlight} owner={me.isOwner} {onpick} />
    {:else if s.result?.mode === 'results'}
      <EmptyState text={en.prices.noMatch}>
        {#snippet action()}
          {#if me.isOwner}<Button variant="primary" icon="plus" onclick={() => { s.addProduct(); }}>{en.prices.addProduct}</Button>{/if}
        {/snippet}
      </EmptyState>
    {:else if s.result && s.result.total > 0}
      <EmptyState text={en.prices.typeToSearch(s.result.total)} />
    {:else}
      <EmptyState text={en.prices.empty} />
    {/if}
  </Card>
</div>

{#if s.panel}
  {#key s.panel.id}
    <ProductPanel id={s.panel.id} name={s.panel.name} onclose={closePanel} {onchanged} />
  {/key}
{/if}

{#if s.importing}
  <ImportDialog onclose={() => (s.importing = false)} onimported={onchanged} />
{/if}

<style>
  .page {
    display: grid;
    gap: var(--space-6);
  }

  .top {
    display: grid;
    gap: var(--space-3);
    padding: 0 var(--space-6) var(--space-4);
  }

  .label {
    margin: 0;
    font: var(--type-label);
    color: var(--text-secondary);
  }
</style>
