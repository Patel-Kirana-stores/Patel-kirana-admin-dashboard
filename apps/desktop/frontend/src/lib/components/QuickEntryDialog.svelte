<script lang="ts">
  import { pick, type CustomerRow, type EntryKind } from '../api/khata';
  import { en, fieldMessage } from '../i18n/en';
  import { khata } from '../stores/khata.svelte';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';

  // DESIGN.md §6.4: F2 from anywhere: customer type-ahead → amount → U/R.
  interface Props {
    onclose: () => void;
  }

  let { onclose }: Props = $props();
  const t = en.quick;
  const id = $props.id();
  let text = $state('');
  let rows = $state<CustomerRow[]>([]);
  let active = $state(0);
  let chosen = $state<CustomerRow | null>(null);
  let amount = $state('');
  let note = $state('');
  let error = $state('');
  let busy = $state(false);
  let amountInput: HTMLInputElement | undefined = $state();
  let seq = 0;

  async function search(q: string): Promise<void> {
    const n = ++seq;
    const r = await pick(q);
    if (n !== seq || !r.ok) return;
    rows = r.value;
    active = 0;
  }

  $effect(() => {
    void search(text);
  });

  function choose(r: CustomerRow): void {
    chosen = r;
    error = '';
    queueMicrotask(() => amountInput?.focus());
  }

  function onSearchKey(e: KeyboardEvent): void {
    if (e.key === 'ArrowDown') active = Math.min(active + 1, rows.length - 1);
    else if (e.key === 'ArrowUp') active = Math.max(active - 1, 0);
    else if (e.key === 'Enter') {
      const r = rows[active];
      if (r) choose(r);
    } else return;
    e.preventDefault();
  }

  async function save(kind: EntryKind): Promise<void> {
    if (!chosen) {
      error = t.pick;
      return;
    }
    if (busy) return;
    busy = true;
    const f = await khata.record(chosen.id, kind, amount, note);
    busy = false;
    if (!f) {
      onclose();
      return;
    }
    const code = f.fields.amount ?? f.fields.note;
    error = code ? fieldMessage(code) : '';
  }

  function onAmountKey(e: KeyboardEvent): void {
    const k = e.key.toLowerCase();
    if (k === 'u' || (k === 'enter' && !e.shiftKey)) {
      e.preventDefault();
      void save('udhaar');
    } else if (k === 'r' || (k === 'enter' && e.shiftKey)) {
      e.preventDefault();
      void save('received');
    } else if (k === 'backspace' && amount === '') {
      chosen = null;
    }
  }

  const activeId = $derived.by(() => {
    const r = rows[active];
    return r ? `${id}-${r.id}` : undefined;
  });

  const balanceText = (r: CustomerRow): string =>
    r.state === 'due' ? t.owes(r.balance) : r.state === 'advance' ? t.advance(r.balance) : t.settled;
</script>

<Dialog title={t.title} size="small" {onclose}>
  <div class="quick">
    {#if !chosen}
      <label for={id} class="label">{t.customer}</label>
      <!-- svelte-ignore a11y_autofocus -->
      <input
        {id}
        class="input"
        bind:value={text}
        placeholder={t.customerPlaceholder}
        autocomplete="off"
        autofocus
        role="combobox"
        aria-expanded={rows.length > 0}
        aria-controls="{id}-list"
        aria-activedescendant={activeId}
        onkeydown={onSearchKey}
      />
      {#if rows.length === 0}
        <p class="muted">{t.noMatch}</p>
      {:else}
        <ul id="{id}-list" role="listbox" aria-label={t.customer}>
          {#each rows as r, i (r.id)}
            <!-- svelte-ignore a11y_click_events_have_key_events (the combobox handles keys) -->
            <li id="{id}-{r.id}" role="option" aria-selected={i === active} class:on={i === active} onclick={() => { choose(r); }}>
              <span>{r.name}{#if r.note}<span class="muted"> · {r.note}</span>{/if}</span>
              <span class="bal {r.state}">{balanceText(r)}</span>
            </li>
          {/each}
        </ul>
      {/if}
    {:else}
      <button type="button" class="chosen" onclick={() => { chosen = null; }}>
        <span>{chosen.name}</span>
        <span class="bal {chosen.state}">{balanceText(chosen)}</span>
      </button>
      <div class="amount">
        <span aria-hidden="true">₹</span>
        <input
          bind:this={amountInput}
          bind:value={amount}
          class="input"
          inputmode="decimal"
          autocomplete="off"
          aria-label={en.khata.entry.amount}
          aria-invalid={error ? 'true' : undefined}
          onkeydown={onAmountKey}
        />
      </div>
      <input class="input" bind:value={note} placeholder={en.khata.entry.notePlaceholder} aria-label={en.khata.entry.note} maxlength="200" />
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <div class="buttons">
        <Button variant="primary" disabled={busy} onclick={() => void save('udhaar')}>{en.khata.entry.udhaar} (U)</Button>
        <Button disabled={busy} onclick={() => void save('received')}>{en.khata.entry.received} (R)</Button>
      </div>
    {/if}
    <p class="muted keys">{t.keys}</p>
  </div>
</Dialog>

<style>
  .quick {
    display: grid;
    gap: var(--space-3);
  }

  .label {
    font: var(--type-label);
    font-weight: var(--weight-strong);
    color: var(--text-secondary);
  }

  .input {
    width: 100%;
    height: var(--control-height);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
  }

  ul {
    max-height: 320px;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
  }

  li,
  .chosen {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    min-height: var(--target-min);
    padding: var(--space-2) var(--space-3);
    cursor: pointer;
  }

  li.on {
    background: var(--surface-hover);
  }

  .chosen {
    border: var(--border-width) solid var(--primary);
    border-radius: var(--radius);
    background: var(--brand-50);
    font-weight: var(--weight-medium);
  }

  .amount {
    position: relative;
  }

  .amount span {
    position: absolute;
    left: var(--space-3);
    line-height: var(--control-height);
    color: var(--text-secondary);
  }

  .amount .input {
    padding-left: calc(var(--space-3) + var(--space-4));
    font: var(--type-heading);
  }

  .bal {
    font: var(--type-label);
    font-variant-numeric: tabular-nums;
  }

  .bal.due {
    color: var(--danger);
  }

  .bal.advance {
    color: var(--success);
  }

  .muted {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .error {
    margin: 0;
    font: var(--type-label);
    color: var(--danger);
  }

  .buttons {
    display: flex;
    gap: var(--space-2);
  }

  .keys {
    text-align: center;
  }
</style>
