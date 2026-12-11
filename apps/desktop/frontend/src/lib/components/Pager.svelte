<script lang="ts">
  // The list's footer: which rows are shown, and Previous / Next.
  import { en } from '../i18n/en';
  import Button from './Button.svelte';

  interface Props {
    from: number;
    to: number;
    total: number;
    page: number;
    pages: number;
    onpage: (page: number) => void;
  }

  let { from, to, total, page, pages, onpage }: Props = $props();
</script>

<nav class="pager" aria-label={en.prices.pages}>
  <span class="range" aria-live="polite">{en.prices.range(from, to, total)}</span>
  {#if pages > 1}
    <span class="keys">{en.prices.pageKeys}</span>
    <div class="buttons">
      <Button
        small
        icon="chevronLeft"
        disabled={page <= 1}
        onclick={() => {
          onpage(page - 1);
        }}>{en.prices.previous}</Button
      >
      <span class="page">{en.prices.page(page, pages)}</span>
      <Button
        small
        disabled={page >= pages}
        onclick={() => {
          onpage(page + 1);
        }}>{en.prices.next}</Button
      >
    </div>
  {/if}
</nav>

<style>
  .pager {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-4);
    padding: var(--space-3) var(--space-6);
    border-top: var(--border-width) solid var(--border);
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .range {
    font-weight: var(--weight-medium);
    color: var(--text-primary);
  }

  .keys {
    margin-left: auto;
    color: var(--text-muted);
  }

  .buttons {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  .page {
    min-width: 7ch;
    text-align: center;
  }
</style>
