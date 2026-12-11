<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { CustomerRow, EntryKind, EntrySaved } from '../api/khata';
  import { en, fieldMessage } from '../i18n/en';
  import { BUMP, BUMP_BIG, paiseOf, type EntryDraft } from '../stores/entry.svelte';
  import { rupeesInWords } from '../words';
  import CounterHeader from './CounterHeader.svelte';
  import EntryReview from './EntryReview.svelte';

  // DESIGN.md §6.4, step 2: the amount, then the button for what happened.
  // U or R (or a click) opens the check; nothing saves until Enter there.
  // Enter alone asks which one, so a quick double Enter can never save.
  interface Props {
    row: CustomerRow;
    draft: EntryDraft;
    /** bumped to put the cursor in the amount box */
    focusRequest: number;
    onsaved: (s: EntrySaved) => void;
    /** Back, or Esc on an empty amount */
    onleave: () => void;
    children?: Snippet;
  }

  let { row, draft, focusRequest, onsaved, onleave, children }: Props = $props();
  const t = en.khata.counter;
  const id = $props.id();
  let amountEl: HTMLInputElement | undefined = $state();
  let asking = $state(0);

  $effect(() => {
    if (focusRequest > 0 && amountEl) amountEl.focus();
  });

  function focusAmount(): void {
    amountEl?.focus();
  }

  async function choose(kind: EntryKind): Promise<void> {
    asking = 0;
    draft.setKind(kind);
    if (!(await draft.openReview())) focusAmount();
  }

  function onAmountKey(e: KeyboardEvent): void {
    if (e.ctrlKey || e.altKey || e.metaKey) return;
    const key = e.key.length === 1 ? e.key.toLowerCase() : e.key;
    if (key === 'ArrowUp' || key === 'ArrowDown') draft.bump((key === 'ArrowUp' ? 1 : -1) * (e.shiftKey ? BUMP_BIG : BUMP));
    else if ((key === 'u' || key === 'r') && !e.repeat) void choose(key === 'u' ? 'udhaar' : 'received');
    else if (key === 'Enter') asking += 1;
    else if (key === 'Escape') {
      if (draft.amount === '' && draft.note === '') onleave();
      else draft.reset();
    } else return;
    e.preventDefault();
  }

  function onNoteKey(e: KeyboardEvent): void {
    if (e.key === 'Enter') asking += 1;
    else if (e.key === 'Escape') focusAmount();
    else return;
    e.preventDefault();
  }

  const error = $derived(draft.errors.amount ? fieldMessage(draft.errors.amount) : draft.errors.note ? fieldMessage(draft.errors.note) : '');
  const paise = $derived(paiseOf(draft.amount));
  const words = $derived(paise ? rupeesInWords(paise) : t.words);
</script>

<section class="counter" aria-label={row.name}>
  <CounterHeader {row} {onleave} />

  {#if !row.active}
    <p class="removed">{en.khata.entry.removed}</p>
  {:else}
    <div class="amount" class:invalid={error}>
      <label for={id} class="sr">{t.amount}</label>
      <span class="rupee" aria-hidden="true">₹</span>
      <input
        {id}
        bind:this={amountEl}
        value={draft.amount}
        inputmode="decimal"
        autocomplete="off"
        placeholder="0"
        aria-invalid={error ? 'true' : undefined}
        aria-describedby="{id}-words"
        oninput={(e) => { asking = 0; draft.setAmount(e.currentTarget.value); e.currentTarget.value = draft.amount; }}
        onkeydown={onAmountKey}
      />
    </div>
    <p id="{id}-words" class="words" class:error aria-live="polite">{error || words}</p>
    <p class="hint">{t.bump}</p>

    <input
      class="note"
      value={draft.note}
      aria-label={t.note}
      placeholder={t.notePlaceholder}
      maxlength="200"
      autocomplete="off"
      oninput={(e) => { draft.setNote(e.currentTarget.value); }}
      onkeydown={onNoteKey}
    />

    {#key asking}
      {#if asking > 0}<p class="ask" role="alert">{t.choose}</p>{/if}
    {/key}
    <div class="actions">
      <button type="button" class="act udhaar" disabled={draft.busy} onclick={() => void choose('udhaar')}>
        {t.udhaar}<kbd>U</kbd>
      </button>
      <button type="button" class="act received" disabled={draft.busy} onclick={() => void choose('received')}>
        {t.received}<kbd>R</kbd>
      </button>
    </div>
  {/if}

  {@render children?.()}
</section>

{#if draft.review}
  <EntryReview {draft} {onsaved} onback={focusAmount} />
{/if}

<style>
  .counter {
    display: grid;
    gap: var(--space-3);
  }

  .removed {
    margin: 0;
    color: var(--text-secondary);
  }

  .amount {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    height: var(--counter-amount-height);
    margin-top: var(--space-2);
    padding: 0 var(--space-4);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface);
  }

  .amount:focus-within {
    border-color: var(--primary);
    box-shadow: var(--focus-ring-field);
  }

  .amount.invalid {
    border-color: var(--danger);
  }

  .rupee {
    font: var(--type-counter-amount);
    color: var(--text-muted);
  }

  .amount input {
    width: 100%;
    min-width: 0;
    border: 0;
    background: none;
    font: var(--type-counter-amount);
    font-variant-numeric: tabular-nums;
  }

  .amount input:focus-visible {
    box-shadow: none;
  }

  .words,
  .hint,
  .ask {
    margin: 0;
    font: var(--type-label);
  }

  .words {
    color: var(--text-primary);
  }

  .words.error,
  .ask {
    color: var(--danger);
  }

  .ask {
    animation: shake 300ms var(--ease-out);
  }

  .hint {
    color: var(--text-muted);
  }

  .note {
    height: var(--control-height);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
  }

  .actions {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-3);
  }

  .act {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-3);
    height: var(--counter-button-height);
    border: var(--border-width) solid transparent;
    border-radius: var(--radius);
    font: var(--type-title);
    cursor: pointer;
  }

  .act:focus-visible {
    box-shadow: var(--focus-ring);
  }

  .act:disabled {
    cursor: progress;
    opacity: 0.7;
  }

  .udhaar {
    background: var(--primary);
    color: var(--text-on-brand);
  }

  .udhaar:hover {
    background: var(--primary-hover);
  }

  .received {
    border-color: var(--success);
    background: var(--success-bg);
    color: var(--success);
  }

  .received:hover {
    background: var(--surface);
  }

  kbd {
    padding: 0 var(--space-2);
    border: var(--border-width) solid currentColor;
    border-radius: var(--radius-sm);
    font: var(--type-label);
    opacity: 0.8;
  }

  .sr {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }

  @keyframes shake {
    25% { transform: translateX(-4px); }
    75% { transform: translateX(4px); }
  }

  @media (prefers-reduced-motion: reduce) {
    .ask {
      animation: none;
    }
  }
</style>
