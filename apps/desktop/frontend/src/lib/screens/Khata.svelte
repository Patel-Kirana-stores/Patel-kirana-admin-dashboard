<script lang="ts">
  import { untrack } from 'svelte';
  import Button from '../components/Button.svelte';
  import CustomerDialog from '../components/CustomerDialog.svelte';
  import CustomerList from '../components/CustomerList.svelte';
  import CustomerPane from '../components/CustomerPane.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import Metric from '../components/Metric.svelte';
  import MetricRow from '../components/MetricRow.svelte';
  import OpeningDialog from '../components/OpeningDialog.svelte';
  import PageHeader from '../components/PageHeader.svelte';
  import type { CustomerDetail } from '../api/khata';
  import { en } from '../i18n/en';
  import { khata } from '../stores/khata.svelte';
  import { session } from '../stores/session.svelte';

  type Open = { kind: 'add'; name: string } | { kind: 'edit' } | { kind: 'opening' } | null;
  let open = $state<Open>(null);
  let entryFocus = $state(0);

  // Reload when someone unlocks; untracked so the store's own reads
  // (query, selection) don't make this run again.
  let seen = -1;
  $effect(() => {
    const generation = session.generation;
    if (generation === seen) return;
    seen = generation;
    untrack(() => {
      void khata.refresh();
      void khata.reload();
    });
  });

  // Picking a customer puts the cursor in the amount box.
  $effect(() => {
    if (khata.selectedId) untrack(() => (entryFocus += 1));
  });

  const m = $derived(khata.overview?.metrics);
</script>

<div class="page">
  <PageHeader title={en.khata.title} subtitle={en.khata.subtitle}>
    {#snippet actions()}
      <Button variant="primary" icon="userPlus" onclick={() => { open = { kind: 'add', name: '' }; }}>{en.khata.addCustomer}</Button>
    {/snippet}
  </PageHeader>

  {#if m}
    <MetricRow label={en.khata.metrics.label}>
      <Metric
        label={en.khata.metrics.due}
        value={m.due}
        hint={en.khata.metrics.dueHint(m.owing)}
        attention={m.owing > 0}
        onclick={() => { khata.setQuery({ filter: 'dues', sort: 'amount' }); }}
      />
      <Metric label={en.khata.metrics.given} value={m.givenToday} hint={en.khata.metrics.givenHint(m.givenCount)} />
      <Metric label={en.khata.metrics.received} value={m.receivedToday} hint={en.khata.metrics.receivedHint(m.receivedCount)} />
      <Metric label={en.khata.metrics.customers} value={String(m.customers)} hint={en.khata.metrics.customersHint(m.overLimit)} attention={m.overLimit > 0} />
    </MetricRow>
  {/if}

  <div class="columns">
    <CustomerList onadd={(name: string) => { open = { kind: 'add', name }; }} />
    {#if khata.detail}
      <CustomerPane
        detail={khata.detail}
        focusRequest={entryFocus}
        onedit={() => { open = { kind: 'edit' }; }}
        onopening={() => { open = { kind: 'opening' }; }}
      />
    {:else}
      <div class="placeholder">
        <EmptyState text={en.khata.pickCustomer} />
        <p class="hint">{en.khata.pickHint}</p>
      </div>
    {/if}
  </div>
</div>

{#if open?.kind === 'add'}
  <CustomerDialog name={open.name} onclose={() => { open = null; }} onsaved={(d: CustomerDetail) => void khata.show(d)} />
{:else if open?.kind === 'edit' && khata.detail}
  <CustomerDialog
    editing={{ id: khata.detail.row.id, form: khata.detail.form }}
    onclose={() => { open = null; }}
    onsaved={(d: CustomerDetail) => void khata.show(d)}
  />
{:else if open?.kind === 'opening' && khata.detail}
  <OpeningDialog customerId={khata.detail.row.id} name={khata.detail.row.name} onclose={() => { open = null; }} />
{/if}

<style>
  .page {
    display: grid;
    gap: var(--space-6);
  }

  .columns {
    display: grid;
    grid-template-columns: var(--khata-list-width) minmax(0, 1fr);
    gap: var(--space-6);
    align-items: start;
  }

  .placeholder {
    display: grid;
    justify-items: center;
    padding: var(--space-7);
    border: var(--border-width) dashed var(--border-strong);
    border-radius: var(--radius);
  }

  .hint {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
