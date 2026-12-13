<script lang="ts">
  import type { LedgerLine } from '../api/khata';
  import { formatWhen } from '../format';
  import { en } from '../i18n/en';

  // Under the amount step: the last few entries, so the person at the
  // counter can see what was just written, and the way to the full khata.
  interface Props {
    lines: LedgerLine[];
    total: number;
    onmore: () => void;
  }

  let { lines, total, onmore }: Props = $props();
  const t = en.khata.counter;
  const shown = $derived(lines.slice(0, 3));
</script>

<section class="recent" aria-label={t.recent}>
  <div class="head">
    <h3>{t.recent}</h3>
    <button type="button" class="link" onclick={onmore}>{t.fullKhata(total)}</button>
  </div>
  {#if shown.length === 0}
    <p class="empty">{t.noEntries}</p>
  {:else}
    <ol>
      {#each shown as l (l.id)}
        <li class:reversed={l.reversed}>
          <span class="when">{formatWhen(l.at)}</span>
          <span class="kind">{en.khata.ledger.kinds[l.kind] ?? l.kind}{#if l.method}&nbsp;· {en.khata.methods[l.method]}{/if}{#if l.note}<span class="note">&nbsp;· {l.note}</span>{/if}</span>
          <span class="amount" class:up={l.increase}>{l.increase ? '+' : '−'}{l.amount}</span>
        </li>
      {/each}
    </ol>
  {/if}
</section>

<style>
  .recent {
    display: grid;
    gap: var(--space-2);
    margin-top: var(--space-4);
    padding-top: var(--space-4);
    border-top: var(--border-width) solid var(--border);
  }

  .head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
  }

  h3 {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .link {
    padding: 0;
    border: 0;
    background: none;
    color: var(--text-primary);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    text-decoration: underline;
    cursor: pointer;
  }

  .empty {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  ol {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: grid;
    grid-template-columns: minmax(96px, auto) minmax(0, 1fr) auto;
    gap: var(--space-3);
    padding: var(--space-1) 0;
    font: var(--type-label);
  }

  .reversed {
    color: var(--text-muted);
    text-decoration: line-through;
  }

  .when,
  .note {
    color: var(--text-secondary);
  }

  .amount {
    font-variant-numeric: tabular-nums;
    color: var(--success);
  }

  .amount.up {
    color: var(--danger);
  }
</style>
