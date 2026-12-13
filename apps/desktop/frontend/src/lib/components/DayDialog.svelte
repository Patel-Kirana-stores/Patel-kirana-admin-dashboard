<script lang="ts">
  // Closing the shop: what went out on udhaar, what came in and how, and
  // who is new. Go adds it up; earlier days are one click away for a close
  // done the next morning.
  import { onMount } from 'svelte';
  import { day, type DayClose } from '../api/khata';
  import { failureMessage } from '../api/errors';
  import { formatDay } from '../format';
  import { en } from '../i18n/en';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';

  interface Props {
    onclose: () => void;
  }

  let { onclose }: Props = $props();
  const t = en.day;

  let report = $state<DayClose | null>(null);
  let failed = $state('');
  let asked = 0;

  async function show(back: number): Promise<void> {
    asked = back;
    const r = await day(back);
    if (back !== asked) return; // an older answer
    if (r.ok) {
      report = r.value;
      failed = '';
    } else {
      failed = failureMessage(r);
    }
  }

  onMount(() => {
    void show(0);
  });

  const title = $derived.by(() => {
    if (!report) return t.open;
    const date = formatDay(report.date);
    return report.back === 0 ? t.today(date) : report.back === 1 ? t.yesterday(date) : date;
  });
</script>

<Dialog {title} size="small" {onclose}>
  {#if failed}<p class="failed" role="alert">{failed}</p>{/if}
  {#if report}
    <dl>
      <div class="total">
        <dt>{t.given}<span class="count">{t.entries(report.givenCount)}</span></dt>
        <dd class="given">{report.given}</dd>
      </div>
      <div class="total">
        <dt>{t.received}<span class="count">{t.entries(report.receivedCount)}</span></dt>
        <dd class="received">{report.received}</dd>
      </div>
      <div class="part"><dt>{t.cash}</dt><dd>{report.cash}</dd></div>
      <div class="part"><dt>{t.upi}</dt><dd>{report.upi}</dd></div>
      {#if report.receivedOther}<div class="part"><dt>{t.other}</dt><dd>{report.receivedOther}</dd></div>{/if}
      <div class="total">
        <dt>{t.newCustomers}</dt>
        <dd>{report.newCustomers.length}</dd>
      </div>
    </dl>
    <p class="names">{report.newCustomers.join(', ') || t.none}</p>
    <p class="note">{t.note}</p>
    <div class="days">
      <Button small variant="ghost" icon="chevronLeft" onclick={() => void show((report?.back ?? 0) + 1)}>{t.previous}</Button>
      <Button small variant="ghost" disabled={report.back === 0} onclick={() => void show((report?.back ?? 1) - 1)}>{t.next}</Button>
    </div>
  {/if}
</Dialog>

<style>
  dl {
    margin: 0;
    font-variant-numeric: tabular-nums;
  }

  dl > div {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: var(--space-4);
  }

  .total {
    padding: var(--space-3) 0 var(--space-2);
    border-top: var(--border-width) solid var(--border);
    font-weight: var(--weight-strong);
  }

  .total dd {
    font: var(--type-title);
  }

  .part {
    padding: var(--space-1) 0 var(--space-1) var(--space-4);
    color: var(--text-secondary);
  }

  dd {
    margin: 0;
  }

  .count {
    margin-left: var(--space-2);
    font: var(--type-label);
    color: var(--text-muted);
  }

  .given {
    color: var(--danger);
  }

  .received {
    color: var(--success);
  }

  .names,
  .note {
    margin: 0;
  }

  .names {
    color: var(--text-secondary);
  }

  .note {
    margin-top: var(--space-4);
    font: var(--type-label);
    color: var(--text-muted);
  }

  .failed {
    margin: 0;
    color: var(--danger);
  }

  .days {
    display: flex;
    justify-content: space-between;
    margin-top: var(--space-4);
  }
</style>
