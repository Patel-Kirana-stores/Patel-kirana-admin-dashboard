<script lang="ts">
  import type { EntryKind } from '../api/khata';
  import { en, fieldMessage } from '../i18n/en';
  import { khata } from '../stores/khata.svelte';
  import Button from './Button.svelte';

  // DESIGN.md §6.4 quick entry: ₹ amount, Udhaar (primary) and Received,
  // ₹10/20/50/100 chips, optional note. Enter = Udhaar, Shift+Enter = Received.
  interface Props {
    focusRequest: number;
    disabled: boolean;
  }

  let { focusRequest, disabled }: Props = $props();
  const CHIPS = [10, 20, 50, 100];
  const id = $props.id();
  let amountInput: HTMLInputElement | undefined = $state();
  let showNote = $state(false);

  $effect(() => {
    if (focusRequest > 0 && amountInput && !disabled) amountInput.focus();
  });

  function chip(n: number): void {
    // A chip adds to what's typed, so ₹50 + ₹20 is two taps.
    const cur = Number(khata.amount.trim() || '0');
    khata.amount = Number.isFinite(cur) ? String(cur + n) : String(n);
    void khata.updatePreview();
    amountInput?.focus();
  }

  async function save(kind: EntryKind): Promise<void> {
    if (await khata.save(kind)) {
      showNote = false;
      amountInput?.focus();
    }
  }

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Enter') {
      e.preventDefault();
      void save(e.shiftKey ? 'received' : 'udhaar');
    }
  }

  const amountError = $derived(khata.entryErrors.amount ? fieldMessage(khata.entryErrors.amount) : '');
  const noteError = $derived(khata.entryErrors.note ? fieldMessage(khata.entryErrors.note) : '');
  const u = $derived(khata.previews.udhaar);
  const r = $derived(khata.previews.received);
</script>

<section class="entry" aria-label={en.khata.entry.heading}>
  {#if disabled}
    <p class="removed">{en.khata.entry.removed}</p>
  {:else}
    <div class="line">
      <div class="amount">
        <label for={id} class="sr">{en.khata.entry.amount}</label>
        <span class="rupee" aria-hidden="true">₹</span>
        <input
          {id}
          bind:this={amountInput}
          bind:value={khata.amount}
          inputmode="decimal"
          autocomplete="off"
          placeholder="0"
          aria-invalid={amountError ? 'true' : undefined}
          aria-describedby="{id}-hint"
          oninput={() => void khata.updatePreview()}
          {onkeydown}
        />
      </div>
      <Button variant="primary" disabled={khata.saving} onclick={() => void save('udhaar')}>{en.khata.entry.udhaar}</Button>
      <Button disabled={khata.saving} onclick={() => void save('received')}>{en.khata.entry.received}</Button>
    </div>
    <div class="chips" role="group" aria-label={en.khata.entry.chips}>
      {#each CHIPS as n (n)}
        <button type="button" class="chip" onclick={() => { chip(n); }}>{en.khata.entry.chip(n)}</button>
      {/each}
      {#if !showNote}
        <button type="button" class="link" onclick={() => { showNote = true; }}>{en.khata.entry.addNote}</button>
      {/if}
    </div>
    {#if showNote || khata.note}
      <!-- svelte-ignore a11y_autofocus -->
      <input
        class="note"
        bind:value={khata.note}
        aria-label={en.khata.entry.note}
        placeholder={en.khata.entry.notePlaceholder}
        maxlength="200"
        autocomplete="off"
        autofocus={showNote}
        aria-invalid={noteError ? 'true' : undefined}
        {onkeydown}
      />
    {/if}
    <div id="{id}-hint" class="preview" aria-live="polite">
      {#if amountError}
        <span class="error">{amountError}</span>
      {:else if noteError}
        <span class="error">{noteError}</span>
      {:else if u && r}
        <span><strong>{en.khata.entry.udhaar}:</strong> {en.khata.entry.after(u.balance, u.state)}{#if u.overLimit}<span class="warn"> · {en.khata.entry.overLimit(khata.detail?.row.limit ?? '')}</span>{/if}</span>
        <span><strong>{en.khata.entry.received}:</strong> {en.khata.entry.after(r.balance, r.state)}{#if r.advance}<span class="warn"> · {en.khata.entry.advanceWarn}</span>{/if}</span>
      {:else}
        <span class="hint">{en.khata.entry.hint}</span>
      {/if}
    </div>
  {/if}
</section>

<style>
  .entry {
    display: grid;
    gap: var(--space-3);
    padding: var(--space-4);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface-sunken);
  }

  .line {
    display: flex;
    gap: var(--space-2);
  }

  .amount {
    position: relative;
    flex: 0 1 var(--amount-width);
  }

  .rupee {
    position: absolute;
    left: var(--space-3);
    line-height: var(--control-height);
    color: var(--text-secondary);
    font-weight: var(--weight-medium);
  }

  .amount input {
    width: 100%;
    height: var(--control-height);
    padding: 0 var(--space-3) 0 calc(var(--space-3) + var(--space-4));
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface);
    font: var(--type-heading);
    font-variant-numeric: tabular-nums;
  }

  input[aria-invalid='true'] {
    border-color: var(--danger);
  }

  .chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }

  .chip {
    height: var(--chip-height);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius-full);
    background: var(--surface);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    font-variant-numeric: tabular-nums;
    cursor: pointer;
  }

  .chip:hover {
    background: var(--surface-hover);
  }

  .link {
    margin-left: auto;
    border: 0;
    background: none;
    color: var(--primary);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    cursor: pointer;
  }

  .note {
    height: var(--control-height);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface);
  }

  .preview {
    display: grid;
    gap: 2px;
    min-height: 36px;
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .warn {
    color: var(--warning);
    font-weight: var(--weight-medium);
  }

  .error {
    color: var(--danger);
  }

  .hint {
    color: var(--text-muted);
  }

  .removed {
    margin: 0;
    color: var(--text-secondary);
  }

  .sr {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
</style>
