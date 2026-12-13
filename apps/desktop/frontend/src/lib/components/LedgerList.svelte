<script lang="ts">
  import type { LedgerLine } from '../api/khata';
  import { formatWhen } from '../format';
  import { en } from '../i18n/en';
  import { khata } from '../stores/khata.svelte';
  import { whatsapp } from '../stores/whatsapp.svelte';
  import Button from './Button.svelte';
  import Icon from './Icon.svelte';

  // DESIGN.md §6.4: time · type · note, signed amount, sync icon; Reverse
  // in the row (owner PIN asked in the dialog), Undo for a fresh entry.
  interface Props {
    lines: LedgerLine[];
    total: number;
    customerId: string;
    /** the customer has a mobile number, so lines offer WhatsApp */
    hasPhone: boolean;
  }

  let { lines, total, customerId, hasPhone }: Props = $props();
  const w = en.whatsapp;

  function meta(l: LedgerLine): string {
    const note = l.note || (l.kind === 'reversal' ? en.khata.ledger.reverses : '');
    return [note, en.khata.ledger.by(l.by || '—')].filter(Boolean).join(' · ');
  }
</script>

<section class="ledger" aria-label={en.khata.ledger.heading}>
  <h3>{en.khata.ledger.heading}</h3>
  {#if lines.length === 0}
    <p class="empty">{en.khata.ledger.empty}</p>
  {:else}
    <ol>
      {#each lines as l (l.id)}
        <li class:reversed={l.reversed} class:reversal={l.kind === 'reversal'}>
          <span class="when">{formatWhen(l.at)}</span>
          <span class="what">
            <span class="kind {l.kind}">{en.khata.ledger.kinds[l.kind] ?? l.kind}{#if l.method}&nbsp;· {en.khata.methods[l.method]}{/if}</span>
            {#if l.reversed}<span class="tag">{en.khata.ledger.reversed}</span>{/if}
            <span class="meta">{meta(l)}</span>
          </span>
          <span class="amount" class:up={l.increase}>{l.increase ? '+' : '−'}{l.amount}</span>
          <span class="bal">{en.khata.ledger.balanceAfter(l.state === 'advance' ? `−${l.balance}` : l.balance)}</span>
          <span class="sync" title={l.inCloud ? en.khata.ledger.inCloud : en.khata.ledger.onLaptop}>
            <Icon name={l.inCloud ? 'cloudCheck' : 'laptop'} label={l.inCloud ? en.khata.ledger.inCloud : en.khata.ledger.onLaptop} />
          </span>
          <span class="wa">
            {#if hasPhone}
              {@const what = `${en.khata.ledger.kinds[l.kind] ?? l.kind} ${l.amount}`}
              <button
                type="button"
                class:sent={l.messaged}
                title={l.messaged ? `${w.sent} · ${w.sendLine(what)}` : w.sendLine(what)}
                aria-label={l.messaged ? `${w.sent}. ${w.sendLine(what)}` : w.sendLine(what)}
                onclick={() => { whatsapp.preview(customerId, l.id); }}
              ><Icon name="message" /></button>
            {/if}
          </span>
          <span class="acts">
            {#if l.canUndo}
              <Button small variant="ghost" icon="undo" onclick={() => void khata.undo(customerId, l.id)}>{en.khata.ledger.undo}</Button>
            {:else if l.canReverse}
              <Button small variant="ghost" onclick={() => void khata.reverse(l)}>{en.khata.ledger.reverse}</Button>
            {/if}
          </span>
        </li>
      {/each}
    </ol>
    {#if lines.length < total}
      <Button small variant="ghost" onclick={() => void khata.showMore()}>{en.khata.ledger.showMore(lines.length, total)}</Button>
    {/if}
  {/if}
</section>

<style>
  .ledger {
    display: grid;
    gap: var(--space-2);
  }

  h3 {
    margin: 0;
    font: var(--type-heading);
  }

  .empty {
    margin: 0;
    padding: var(--space-5) 0;
    color: var(--text-secondary);
  }

  ol {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: grid;
    grid-template-columns: 84px minmax(0, 1fr) 96px 96px 24px var(--icon-button) 84px;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--row-min-height);
    border-bottom: var(--border-width) solid var(--border);
  }

  .when,
  .meta,
  .bal {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .what {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0 var(--space-2);
    min-width: 0;
  }

  .kind {
    font-weight: var(--weight-medium);
  }

  .meta {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .tag {
    padding: 0 var(--space-1);
    border-radius: var(--radius-sm);
    background: var(--danger-bg);
    color: var(--danger);
    font: var(--type-label);
  }

  .amount {
    font-weight: var(--weight-strong);
    font-variant-numeric: tabular-nums;
    text-align: right;
    color: var(--success);
  }

  .amount.up {
    color: var(--danger);
  }

  .bal {
    font-variant-numeric: tabular-nums;
    text-align: right;
  }

  .sync {
    display: grid;
    place-items: center;
    color: var(--text-muted);
  }

  .acts {
    display: flex;
    justify-content: flex-end;
  }

  .wa button {
    display: grid;
    place-items: center;
    width: var(--icon-button);
    height: var(--icon-button);
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--text-muted);
    cursor: pointer;
  }

  .wa button:hover {
    background: var(--surface-hover);
    color: var(--text-primary);
  }

  .wa button:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .wa button.sent {
    color: var(--success);
  }

  .reversed .amount,
  .reversed .kind {
    text-decoration: line-through;
    color: var(--text-muted);
  }

  .reversal .kind {
    color: var(--danger);
  }
</style>
