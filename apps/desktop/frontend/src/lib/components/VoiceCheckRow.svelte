<script lang="ts">
  import type { CustomerRow } from '../api/khata';
  import { en } from '../i18n/en';
  import type { CheckRow, VoiceCheck } from '../voice/check.svelte';
  import Button from './Button.svelte';
  import CustomerFinder from './CustomerFinder.svelte';
  import EntryWarnings from './EntryWarnings.svelte';
  import TextField from './TextField.svelte';

  // One spoken entry in the check list: who, how much, udhaar or payment.
  interface Props {
    list: VoiceCheck;
    row: CheckRow;
  }

  let { list, row }: Props = $props();
  const t = en.voice.check;
  let finding = $state(false);

  const balance = (c: CustomerRow): string =>
    c.state === 'due' ? en.quick.owes(c.balance) : c.state === 'advance' ? en.quick.advance(c.balance) : en.quick.settled;
  const phone = (c: CustomerRow): string => (c.phone ? ` · …${c.phone.slice(-4)}` : '');

  function choose(c: CustomerRow): void {
    finding = false;
    list.edit(row, { customer: c });
  }
</script>

<li class="row">
  <div class="who">
    {#if row.customer}
      <div><strong>{row.customer.name}</strong> <span class="muted">{balance(row.customer)}</span></div>
      <Button variant="ghost" small onclick={() => { list.edit(row, { customer: null }); finding = true; }}>{t.change}</Button>
    {:else if row.choices.length > 0 && !finding}
      <div>{t.which(row.query)}</div>
      <div class="opts">
        {#each row.choices as c, i (c.id)}
          <Button small onclick={() => { choose(c); }}><kbd>{i + 1}</kbd> {c.name}{phone(c)} · {balance(c)}</Button>
        {/each}
        <Button variant="ghost" small onclick={() => { finding = true; }}>{t.find}</Button>
      </div>
    {:else if finding}
      <CustomerFinder label={t.find} placeholder={row.query} size="normal" limit={3} seed={{ text: row.query, version: 1 }} onchoose={choose} />
    {:else}
      <div>{t.none(row.query)}</div>
      <div class="opts">
        {#if row.query}<Button small icon="userPlus" onclick={() => void list.addNew(row)}>{t.add(row.query)}</Button>{/if}
        <Button variant="ghost" small onclick={() => { finding = true; }}>{t.find}</Button>
      </div>
    {/if}
  </div>
  <div class="what">
    <TextField label={t.amount} prefix="₹" inputmode="decimal" bind:value={() => row.amount, (v: string) => { list.edit(row, { amount: v }); }} />
    <div class="opts" role="group" aria-label={t.needKind}>
      <Button small variant={row.kind === 'udhaar' ? 'primary' : 'secondary'} aria-pressed={row.kind === 'udhaar'} onclick={() => { list.edit(row, { kind: 'udhaar' }); }}>{t.udhaar}</Button>
      <Button small variant={row.kind === 'received' ? 'primary' : 'secondary'} aria-pressed={row.kind === 'received'} onclick={() => { list.edit(row, { kind: 'received' }); }}>{t.received}</Button>
      {#if row.kind === 'received'}
        <Button small variant={row.method === 'cash' ? 'primary' : 'ghost'} aria-pressed={row.method === 'cash'} onclick={() => { list.edit(row, { method: 'cash' }); }}>{t.cash}</Button>
        <Button small variant={row.method === 'upi' ? 'primary' : 'ghost'} aria-pressed={row.method === 'upi'} onclick={() => { list.edit(row, { method: 'upi' }); }}>{t.upi}</Button>
      {/if}
    </div>
  </div>
  <Button variant="ghost" small icon="x" aria-label={t.remove} title={t.remove} onclick={() => { list.remove(row); }} />
  {#if row.warnings.length > 0}<div class="full"><EntryWarnings warnings={row.warnings} /></div>{/if}
  {#if row.error}<div class="full error" role="alert">{row.error}</div>{/if}
</li>

<style>
  .row {
    display: grid;
    grid-template-columns: 1fr auto auto;
    gap: var(--space-3);
    align-items: start;
    padding: var(--space-3) 0;
    border-bottom: 1px solid var(--border);
  }

  .who {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
  }

  .muted {
    color: var(--text-secondary);
  }

  .opts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .what {
    display: grid;
    gap: var(--space-2);
    width: 15rem;
  }

  .full {
    grid-column: 1 / -1;
  }

  .error {
    color: var(--danger);
  }
</style>
