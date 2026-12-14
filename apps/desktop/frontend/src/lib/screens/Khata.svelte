<script lang="ts">
  import { untrack } from 'svelte';
  import Button from '../components/Button.svelte';
  import CounterEntry from '../components/CounterEntry.svelte';
  import CustomerDialog from '../components/CustomerDialog.svelte';
  import CustomerFinder from '../components/CustomerFinder.svelte';
  import CustomerList from '../components/CustomerList.svelte';
  import CustomerPane from '../components/CustomerPane.svelte';
  import DayDialog from '../components/DayDialog.svelte';
  import Icon from '../components/Icon.svelte';
  import OpeningDialog from '../components/OpeningDialog.svelte';
  import PageHeader from '../components/PageHeader.svelte';
  import RecentLines from '../components/RecentLines.svelte';
  import type { CustomerDetail, CustomerRow } from '../api/khata';
  import { en } from '../i18n/en';
  import { EntryDraft } from '../stores/entry.svelte';
  import { khata } from '../stores/khata.svelte';
  import { nav } from '../stores/nav.svelte';
  import { session } from '../stores/session.svelte';
  import { voice } from '../stores/voice.svelte';
  import type { VoiceResult } from '../api/voice';
  import { whatsapp } from '../stores/whatsapp.svelte';

  // DESIGN.md §6.4: one column, one step at a time. Type a name → the
  // customer's amount step → check → saved, back to the name box. The full
  // khata and the list of every customer are their own steps, not columns.
  type Open = { kind: 'add'; name: string } | { kind: 'edit' } | { kind: 'opening' } | { kind: 'day' } | null;
  let open = $state<Open>(null);
  let entryFocus = $state(0);
  let findFocus = $state(0);
  const draft = new EntryDraft();
  const f = en.khata.find;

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

  // A message opened in WhatsApp marks its line as sent.
  let sentSeen = whatsapp.sent;
  $effect(() => {
    const n = whatsapp.sent;
    if (n === sentSeen) return;
    sentSeen = n;
    untrack(() => void khata.reload());
  });

  // Ctrl+N from any screen lands here and opens Add customer.
  $effect(() => {
    if (nav.newCustomerPending) {
      untrack(() => {
        nav.newCustomerPending = false;
        open = { kind: 'add', name: '' };
      });
    }
  });

  // Ctrl+K or / goes back to the name box from any step.
  let searchSeen = nav.focusSearchRequest;
  $effect(() => {
    const n = nav.focusSearchRequest;
    if (n === searchSeen) return;
    searchSeen = n;
    untrack(() => { toFind(); });
  });

  // A customer's amount step starts fresh, with the cursor in the amount box.
  $effect(() => {
    const id = khata.view === 'entry' ? khata.selectedId : null;
    untrack(() => {
      draft.setCustomer(id);
      if (id) entryFocus += 1;
    });
  });

  // Voice entry (ADR 0011): once the heard customer's amount step is open,
  // fill it in and go to the check. The person still presses Enter.
  $effect(() => {
    const p = voice.pending;
    if (!p || khata.view !== 'entry' || khata.selectedId !== p.customerId || draft.customerId !== p.customerId) return;
    untrack(() => void fill(voice.take()));
  });

  async function fill(v: VoiceResult | null): Promise<void> {
    if (!v) return;
    if (v.amount) draft.setAmount(v.amount);
    if (v.kind === 'udhaar' || v.kind === 'received') draft.setKind(v.kind);
    entryFocus += 1;
    if (!v.amount || !v.kind) return;
    if ((await draft.openReview()) && (v.method === 'cash' || v.method === 'upi')) draft.method = v.method;
  }

  function toFind(): void {
    khata.openFind();
    findFocus += 1;
  }

  const m = $derived(khata.overview?.metrics);
  const detail = $derived(khata.detail && khata.detail.row.id === khata.selectedId ? khata.detail : null);
</script>

<div class="page">
  <PageHeader title={en.khata.title} subtitle={en.khata.subtitle}>
    {#snippet actions()}
      <Button icon="mic" onclick={() => { nav.voice(); }} title="{en.voice.speak} ({en.voice.speakKey})">{en.voice.speak}</Button>
      <Button icon="bell" onclick={() => { whatsapp.dueOpen = true; }}>{en.whatsapp.due.open}</Button>
      <Button icon="notebook" onclick={() => { open = { kind: 'day' }; }}>{en.day.open}</Button>
      <Button icon="userPlus" onclick={() => { open = { kind: 'add', name: '' }; }}>{en.khata.addCustomer}</Button>
    {/snippet}
  </PageHeader>

  {#if khata.view === 'entry' && detail}
    <div class="column">
      <CounterEntry row={detail.row} {draft} focusRequest={entryFocus} onsaved={toFind} onleave={toFind}>
        <RecentLines lines={detail.lines} total={detail.totalLines} onmore={() => { khata.openHistory(); }} />
      </CounterEntry>
    </div>
  {:else if khata.view === 'history' && detail}
    <div class="column wide">
      <CustomerPane
        {detail}
        onedit={() => { open = { kind: 'edit' }; }}
        onopening={() => { open = { kind: 'opening' }; }}
        onback={() => void khata.select(detail.row.id)}
      />
    </div>
  {:else if khata.view === 'all'}
    <div class="column wide">
      <button type="button" class="back" onclick={toFind}><Icon name="arrowLeft" />{en.khata.backToSearch}</button>
      <CustomerList onadd={(name: string) => { open = { kind: 'add', name }; }} />
    </div>
  {:else}
    <div class="column">
      <CustomerFinder
        label={f.label}
        placeholder={f.placeholder}
        focusRequest={findFocus}
        onchoose={(r: CustomerRow) => void khata.select(r.id)}
        onadd={(name: string) => { open = { kind: 'add', name }; }}
        seed={{ text: voice.query, version: voice.queryVersion }}
      />
      <p class="keys">{f.keys}</p>
      {#if m}
        <div class="links">
          {#if m.owing > 0}
            <button type="button" class="link" onclick={() => { khata.openAll(true); }}>{f.collect(m.due, m.owing)}</button>
          {/if}
          <button type="button" class="link" onclick={() => { khata.openAll(); }}>{f.all(m.customers)}</button>
        </div>
      {/if}
    </div>
  {/if}
</div>

{#if open?.kind === 'day'}
  <DayDialog onclose={() => { open = null; findFocus += 1; }} />
{:else if open?.kind === 'add'}
  <CustomerDialog
    name={open.name}
    onclose={() => { open = null; }}
    onsaved={(d: CustomerDetail) => void khata.show(d)}
    onopen={(id: string) => void khata.select(id)}
  />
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

  .column {
    display: grid;
    gap: var(--space-3);
    width: 100%;
    max-width: var(--counter-width);
    margin: 0 auto;
  }

  .column.wide {
    max-width: var(--khata-wide);
  }

  .keys {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .links {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2) var(--space-5);
    margin-top: var(--space-4);
    padding-top: var(--space-4);
    border-top: var(--border-width) solid var(--border);
  }

  .link,
  .back {
    padding: 0;
    border: 0;
    background: none;
    color: var(--text-primary);
    font: var(--type-body);
    font-weight: var(--weight-medium);
    text-decoration: underline;
    cursor: pointer;
  }

  .back {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    justify-self: start;
    text-decoration: none;
    color: var(--text-secondary);
  }

  .back:hover {
    color: var(--text-primary);
  }
</style>
