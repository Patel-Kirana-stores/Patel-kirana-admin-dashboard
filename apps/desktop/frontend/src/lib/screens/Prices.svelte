<script lang="ts">
  import { onDestroy } from 'svelte';
  import type { ProductRow } from '../api/catalog';
  import Button from '../components/Button.svelte';
  import Card from '../components/Card.svelte';
  import CategoryManager from '../components/CategoryManager.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import ErrorBanner from '../components/ErrorBanner.svelte';
  import ImportDialog from '../components/ImportDialog.svelte';
  import PageHeader from '../components/PageHeader.svelte';
  import Pager from '../components/Pager.svelte';
  import ResultList from '../components/ResultList.svelte';
  import SearchBox from '../components/SearchBox.svelte';
  import ShelfChips from '../components/ShelfChips.svelte';
  import StaleNotice from '../components/StaleNotice.svelte';
  import StaleView from '../components/StaleView.svelte';
  import { en } from '../i18n/en';
  import { me } from '../stores/me.svelte';
  import { nav } from '../stores/nav.svelte';
  import { PricesState, type ListKey } from '../stores/prices.svelte';
  import { shelves } from '../stores/shelves.svelte';
  import { shop } from '../stores/shop.svelte';

  const LIST_ID = 'price-results';
  // The product page and its category picker are not on the first view: load them when opened (AGENTS.md §6.3).
  const loadProductPage = () => import('../components/ProductPage.svelte');
  const s = new PricesState(() => me.isOwner);
  let managing = $state(false);

  $effect(() => {
    void s.loadSummary();
    void s.load();
  });

  $effect(() => {
    s.tracker.shown(s.query, s.query.trim() !== '' ? (s.current?.id ?? null) : null);
  });

  onDestroy(() => {
    s.tracker.dispose();
  });

  const active = $derived.by(() => {
    const row = s.highlight >= 0 ? s.rows[s.highlight] : undefined;
    return row ? `${LIST_ID}-${row.id}` : undefined;
  });
  const groupLabel = $derived(s.list?.groups.find((g) => g.key === s.group)?.label ?? '');
  const subLabel = $derived(s.list?.subs.find((g) => g.key === s.sub)?.label ?? '');
  const shelfLabel = $derived(subLabel ? `${groupLabel} › ${subLabel}` : groupLabel);
  const list = $derived(s.list);
  const groupCount = $derived(s.list?.groups.find((g) => g.key === s.group)?.count ?? 0);

  // Typed handlers: inline arrows in the markup lose their parameter types.
  function onnavigate(key: ListKey): void {
    s.navigate(key);
  }
  function onpick(row: ProductRow): void {
    s.pick(row);
  }
  function onchanged(): void {
    void s.refresh();
    void shop.load();
  }
  function onmarkchecked(id: string): void {
    void s.markChecked(id);
  }
  function ondays(days: number): void {
    void s.setStaleDays(days);
  }
  function manageCategories(): void {
    void shelves.load();
    managing = true;
  }
  function categoriesChanged(): void {
    void s.categoriesChanged(shelves.items);
    void shop.load();
  }
  function selectGroup(key: string): void {
    s.setGroup(key);
  }
  function selectSub(key: string): void {
    s.setSub(key);
  }
  function turn(page: number): void {
    s.goTo(page);
  }
  function closeProduct(): void {
    s.editing = null;
    nav.focusSearch();
  }
</script>

{#if s.editing}
  {#await loadProductPage() then m}
    <m.default
      id={s.editing.id}
      name={s.editing.name}
      category={s.editing.category}
      categoryLabel={s.editing.category ? shelfLabel : ''}
      onclose={closeProduct}
      {onchanged}
    />
  {/await}
{:else}
  <div class="page">
    <PageHeader title={en.prices.title} subtitle={en.prices.subtitle}>
      {#snippet actions()}
        {#if me.isOwner}
          <Button icon="tag" onclick={manageCategories}>{en.prices.categories}</Button>
          <Button icon="fileImport" onclick={() => (s.importing = true)}>{en.prices.importCsv}</Button>
          <Button variant="primary" icon="plus" onclick={() => { s.addProduct(); }}>{en.prices.addProduct}</Button>
        {/if}
      {/snippet}
    </PageHeader>

    {#if s.failure}<ErrorBanner message={en.errors[s.failure]} />{/if}
    {#if s.summary && s.summary.stale > 0 && s.mode === 'list'}
      <StaleNotice count={s.summary.stale} days={s.summary.staleDays} onreview={me.isOwner ? () => s.openStale() : undefined} />
    {/if}

    <Card flush>
      {#if s.mode === 'stale' && s.stale}
        <StaleView list={s.stale} {onmarkchecked} {ondays} onback={() => (s.mode = 'list')} />
      {:else}
        <div class="top">
          <SearchBox
            bind:value={s.query}
            size="large"
            label={en.prices.searchLabel}
            placeholder={shelfLabel ? en.prices.searchIn(shelfLabel) : en.prices.searchPlaceholder}
            focusRequest={nav.focusSearchRequest}
            autofocus
            oninput={() => { s.typed(); }}
            {onnavigate}
            pageKeys
            controls={LIST_ID}
            activeDescendant={active}
          />
          {#if list && (list.groups.length > 0 || s.group)}
            <ShelfChips label={en.prices.shelves} allLabel={en.prices.all} allCount={list.all} items={list.groups} selected={s.group} onselect={selectGroup} />
          {/if}
          {#if list && s.group && list.subs.length > 0}
            <ShelfChips level="sub" label={en.prices.subs(groupLabel)} allLabel={en.prices.allIn(groupLabel)} allCount={groupCount} items={list.subs} selected={s.sub} onselect={selectSub} />
          {/if}
        </div>
        {#if list && list.rows.length > 0}
          <ResultList id={LIST_ID} rows={list.rows} highlight={s.highlight} owner={me.isOwner} {onpick} />
          <Pager from={list.from} to={list.to} total={list.total} page={list.page} pages={list.pages} onpage={turn} />
        {:else if list && list.catalog === 0}
          <EmptyState text={en.prices.empty} />
        {:else if list && s.query.trim() !== ''}
          <EmptyState text={s.group && list.all > 0 ? en.prices.noMatchIn(shelfLabel) : en.prices.noMatch}>
            {#snippet action()}
              {#if s.group && list.all > 0}<Button onclick={() => { s.setGroup(''); }}>{en.prices.searchAll}</Button>{/if}
              {#if me.isOwner}<Button variant="primary" icon="plus" onclick={() => { s.addProduct(); }}>{en.prices.addProduct}</Button>{/if}
            {/snippet}
          </EmptyState>
        {:else if list}
          <EmptyState text={en.prices.emptyShelf} />
        {/if}
      {/if}
    </Card>
  </div>
{/if}

{#if managing}
  <CategoryManager onchanged={categoriesChanged} onclose={() => { managing = false; nav.focusSearch(); }} />
{/if}

{#if s.importing}
  <ImportDialog onclose={() => (s.importing = false)} onimported={onchanged} />
{/if}

<style>
  .page {
    display: grid;
    gap: var(--space-5);
  }

  .top {
    display: grid;
    gap: var(--space-3);
    padding: 0 var(--space-6) var(--space-4);
  }
</style>
