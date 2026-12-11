<script lang="ts">
  import type { Summary } from '../api/catalog';
  import { en } from '../i18n/en';
  import Metric from './Metric.svelte';

  interface Props {
    summary: Summary;
    pendingUploads: number;
    /** given for the owner: the stale figure opens the stale list */
    onstale?: () => void;
  }

  let { summary, pendingUploads, onstale }: Props = $props();
  const t = en.prices.metrics;
  const fmt = (n: number) => n.toLocaleString('en-IN');
</script>

<section class="strip" aria-label={t.label}>
  <Metric label={t.products} value={fmt(summary.products)} hint={t.productsHint(summary.inactive)} />
  <Metric
    label={t.stale}
    value={fmt(summary.stale)}
    hint={t.staleHint(summary.staleDays)}
    attention={summary.stale > 0}
    onclick={onstale}
  />
  <Metric label={t.changes} value={fmt(summary.changesWeek)} hint={t.changesHint} />
  <Metric label={t.uploads} value={fmt(pendingUploads)} hint={t.uploadsHint} />
</section>

<style>
  /* One bordered strip split by hairlines, not four floating cards. */
  .strip {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    overflow: hidden;
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
  }
</style>
