<script lang="ts">
  import type { Summary } from '../api/catalog';
  import { en } from '../i18n/en';
  import StatTile from './StatTile.svelte';

  interface Props {
    summary: Summary;
    pendingUploads: number;
    /** given for the owner: the stale tile opens the stale list */
    onstale?: () => void;
  }

  let { summary, pendingUploads, onstale }: Props = $props();
  const t = en.prices.tiles;
  const fmt = (n: number) => n.toLocaleString('en-IN');
</script>

<section class="tiles" aria-label={t.label}>
  <StatTile icon="package" label={t.products} value={fmt(summary.products)} hint={t.productsHint(summary.inactive)} />
  <StatTile
    icon="alert"
    tone={summary.stale > 0 ? 'warning' : 'brand'}
    label={t.stale}
    value={fmt(summary.stale)}
    hint={t.staleHint(summary.staleDays)}
    onclick={onstale}
  />
  <StatTile icon="trending" tone="accent" label={t.changes} value={fmt(summary.changesWeek)} hint={t.changesHint} />
  <StatTile icon="upload" tone="info" label={t.uploads} value={fmt(pendingUploads)} hint={t.uploadsHint} />
</section>

<style>
  .tiles {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: var(--space-4);
  }
</style>
