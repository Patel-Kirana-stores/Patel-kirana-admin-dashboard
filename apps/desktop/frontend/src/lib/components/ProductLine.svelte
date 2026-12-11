<script lang="ts">
  import type { ProductRow } from '../api/catalog';
  import { checkedLabel } from '../format';
  import { en } from '../i18n/en';

  interface Props {
    row: ProductRow;
  }

  let { row }: Props = $props();
</script>

<div class="line" class:inactive={!row.active}>
  <div class="what">
    <span class="name">{row.name}{#if row.size}<span class="size"> {row.size}</span>{/if}</span>
    <span class="meta">
      {#if row.brand}{row.brand} · {/if}<span class:stale={row.stale}>{checkedLabel(row.checkedDays, row.stale)}</span>
      {#if !row.active}· {en.prices.inactive}{/if}
    </span>
  </div>
  <div class="price">
    {#if row.mrp}<s class="mrp" aria-label={en.prices.mrp(row.mrp)}>{row.mrp}</s>{/if}
    <span class="selling">{row.price}</span>
  </div>
</div>

<style>
  .line {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-4);
    min-width: 0;
  }

  .what {
    display: grid;
    flex: 1;
    min-width: 0;
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .size {
    color: var(--text-secondary);
  }

  .meta {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .stale {
    color: var(--warning);
  }

  .inactive .name {
    color: var(--text-muted);
  }

  .price {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    font-family: var(--font-num);
    font-variant-numeric: tabular-nums;
    text-align: right;
  }

  .mrp {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .selling {
    font-weight: var(--weight-strong);
  }
</style>
