<script lang="ts">
  import type { HistoryRow } from '../api/catalog';
  import { formatWhen } from '../format';
  import { en } from '../i18n/en';

  interface Props {
    rows: HistoryRow[];
  }

  let { rows }: Props = $props();

  function what(h: HistoryRow): string {
    const parts = [h.oldSelling ? en.product.changed(h.oldSelling, h.newSelling) : en.product.added(h.newSelling)];
    if (h.oldSelling && h.oldMrp !== h.newMrp) parts.push(en.product.mrpChanged(h.oldMrp || '–', h.newMrp || '–'));
    return parts.join(' · ');
  }

  function who(h: HistoryRow): string {
    const src = en.product.sources[h.source] ?? h.source;
    return h.by ? `${src} ${en.product.by(h.by)}` : src;
  }
</script>

<section aria-labelledby="price-history">
  <h3 id="price-history">{en.product.history}</h3>
  {#if rows.length === 0}
    <p class="none">{en.product.noHistory}</p>
  {:else}
    <ol>
      {#each rows as h, i (i)}
        <li>
          <span class="what">{what(h)}</span>
          <span class="meta">{formatWhen(h.at)} · {who(h)}</span>
        </li>
      {/each}
    </ol>
  {/if}
</section>

<style>
  h3 {
    margin: 0 0 var(--space-2);
    font: var(--type-heading);
  }

  ol {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: grid;
    padding: var(--space-2) 0;
    border-top: var(--border-width) solid var(--border);
  }

  .what {
    font-variant-numeric: tabular-nums;
  }

  .meta,
  .none {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
