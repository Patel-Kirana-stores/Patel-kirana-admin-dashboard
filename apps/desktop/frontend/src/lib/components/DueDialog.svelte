<script lang="ts">
  // Customers who have owed for 30 days or more, longest first, each with
  // a Remind button that opens the reminder's preview.
  import { onMount } from 'svelte';
  import { due, type DueRow } from '../api/messages';
  import { failureMessage } from '../api/errors';
  import { formatWhen } from '../format';
  import { en } from '../i18n/en';
  import { whatsapp } from '../stores/whatsapp.svelte';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';

  interface Props {
    onclose: () => void;
  }

  let { onclose }: Props = $props();
  const t = en.whatsapp.due;

  let rows = $state<DueRow[] | null>(null);
  let failed = $state('');

  async function load(): Promise<void> {
    const r = await due();
    if (r.ok) {
      rows = r.value;
      failed = '';
    } else {
      failed = failureMessage(r);
    }
  }

  onMount(() => {
    void load();
  });

  // A reminder opened from this list shows as "Reminded today" at once.
  let seen = whatsapp.sent;
  $effect(() => {
    if (whatsapp.sent !== seen) {
      seen = whatsapp.sent;
      void load();
    }
  });
</script>

<Dialog title={t.title} {onclose}>
  {#if failed}<p class="failed" role="alert">{failed}</p>{/if}
  {#if rows}
    <p class="intro">{t.intro}</p>
    {#if rows.length === 0}
      <p class="none">{t.none}</p>
    {:else}
      <ul>
        {#each rows as r (r.customer.id)}
          <li>
            <div class="who">
              <strong>{r.customer.name}</strong>
              <span class="sub">{t.days(r.customer.dueDays)} · {r.lastReminded ? t.reminded(formatWhen(r.lastReminded)) : t.never}</span>
            </div>
            <span class="amount">{r.customer.balance}</span>
            {#if r.customer.phone}
              <Button small icon="message" onclick={() => { whatsapp.preview(r.customer.id, ''); }}>{t.remind}</Button>
            {:else}
              <span class="sub nophone">{t.noPhone}</span>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</Dialog>

<style>
  .intro,
  .none,
  .failed {
    margin: 0 0 var(--space-3);
  }

  .intro,
  .none {
    color: var(--text-secondary);
  }

  .failed {
    color: var(--danger);
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto var(--due-action-width);
    align-items: center;
    gap: var(--space-4);
    padding: var(--space-3) 0;
    border-top: var(--border-width) solid var(--border);
  }

  .who {
    display: grid;
    min-width: 0;
  }

  .who strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sub {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .nophone {
    text-align: right;
  }

  .amount {
    color: var(--danger);
    font-weight: var(--weight-strong);
    font-variant-numeric: tabular-nums;
  }
</style>
