<script lang="ts">
  // One product as table cells; the parent row is the grid (--table-columns).
  import type { ProductRow } from '../api/catalog';
  import { checkedLabel } from '../format';
  import { en } from '../i18n/en';

  interface Props {
    row: ProductRow;
  }

  let { row }: Props = $props();
</script>

<div class="line" class:inactive={!row.active}>
  <div class="product">
    <span class="what">
      <span class="name">{row.name}</span>
      {#if row.nameMr}<span class="name-mr" lang="mr">{row.nameMr}</span>{/if}
      <span class="meta">
        <span class="where">{[row.brand, row.shelf].filter(Boolean).join(' · ') || '—'}</span>
        {#if !row.active}<span class="pill muted">{en.prices.inactive}</span>{/if}
      </span>
    </span>
  </div>
  <div class="size">{row.size}</div>
  <div class="checked">
    {#if row.stale}
      <span class="pill warning">{checkedLabel(row.checkedDays, row.stale)}</span>
    {:else}
      <span class="fresh">{checkedLabel(row.checkedDays, row.stale)}</span>
    {/if}
  </div>
  <div class="price">
    <span class="selling">{row.price}</span>
    {#if row.mrp}<s class="mrp" aria-label={en.prices.mrp(row.mrp)}>{row.mrp}</s>{/if}
  </div>
</div>

<style>
  .line {
    display: contents;
  }

  .product {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-width: 0;
  }

  .what {
    display: grid;
    min-width: 0;
  }

  .name {
    overflow: hidden;
    font-weight: var(--weight-medium);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .name-mr {
    overflow: hidden;
    color: var(--text-secondary);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .meta {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    font: var(--type-label);
    color: var(--text-muted);
  }

  .where {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .size {
    color: var(--text-secondary);
  }

  .fresh {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .pill {
    display: inline-flex;
    align-items: center;
    padding: 0 var(--space-2);
    border-radius: var(--radius-sm);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    white-space: nowrap;
  }

  .warning {
    background: var(--warning-bg);
    color: var(--warning);
  }

  .muted {
    background: var(--surface-sunken);
    color: var(--text-secondary);
  }

  .inactive .name,
  .inactive .name-mr {
    opacity: 0.6;
  }

  .price {
    display: grid;
    justify-items: end;
    font-family: var(--font-num);
    font-variant-numeric: tabular-nums;
  }

  .selling {
    font-weight: var(--weight-medium);
  }

  .mrp {
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
