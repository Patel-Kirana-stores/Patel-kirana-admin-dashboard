<script lang="ts">
  import type { EntrySaved } from '../api/khata';
  import { en } from '../i18n/en';
  import type { EntryDraft } from '../stores/entry.svelte';
  import { rupeesInWords } from '../words';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import EntryWarnings from './EntryWarnings.svelte';

  // DESIGN.md §6.4, the second Enter: who, which way, how much (in figures
  // and words) and the balance before → after, all as Go read them. Enter
  // saves; an entry with warnings needs Ctrl+Enter, so a reflex double
  // Enter can't push a mistake through. Esc goes back with nothing lost.
  interface Props {
    draft: EntryDraft;
    onsaved: (s: EntrySaved) => void;
    onback: () => void;
  }

  let { draft, onsaved, onback }: Props = $props();
  const t = en.khata.review;
  const e = en.khata.entry;
  const rv = $derived(draft.review);
  const risky = $derived((rv?.warnings.length ?? 0) > 0);

  async function save(force: boolean): Promise<void> {
    const s = await draft.confirm(force);
    if (s) onsaved(s);
  }

  function back(): void {
    draft.closeReview();
    onback();
  }

  function onkeydown(ev: KeyboardEvent): void {
    // C and U choose how a payment came in, from anywhere in the check.
    if (rv?.kind === 'received' && !ev.ctrlKey && !ev.metaKey && !ev.altKey) {
      const key = ev.key.toLowerCase();
      if (key === 'c' || key === 'u') {
        ev.preventDefault();
        draft.method = key === 'c' ? 'cash' : 'upi';
        return;
      }
    }
    if (ev.key !== 'Enter') return;
    // Enter on Back means Back; everywhere else it means save.
    if ((ev.target as HTMLElement).dataset.back !== undefined) return;
    ev.preventDefault();
    if (ev.repeat) return;
    void save(ev.ctrlKey || ev.metaKey);
  }

  function sub(): string {
    const c = rv?.customer;
    return c ? [c.note, c.phone].filter(Boolean).join(' · ') : '';
  }
</script>

{#if rv}
  <Dialog title={t.title} size="small" onclose={back} {onkeydown}>
    <div class="who">
      <span class="avatar" aria-hidden="true">{rv.customer.name.charAt(0).toUpperCase()}</span>
      <div>
        <p class="name">{rv.customer.name}</p>
        {#if sub()}<p class="sub">{sub()}</p>{/if}
      </div>
    </div>
    <div class="what {rv.kind}">
      <p class="kind">{rv.kind === 'udhaar' ? t.udhaar : t.received}</p>
      <p class="amount">{rv.amount}</p>
      <p class="words">{rupeesInWords(rv.paise)}</p>
    </div>
    {#if rv.kind === 'received'}
      <fieldset class="method">
        <legend>{t.paidBy}</legend>
        {#each ['cash', 'upi'] as const as m (m)}
          <label class:on={draft.method === m}>
            <input type="radio" name="method" value={m} bind:group={draft.method} />
            {en.khata.methods[m]}<kbd aria-hidden="true">{m === 'cash' ? 'C' : 'U'}</kbd>
          </label>
        {/each}
      </fieldset>
    {/if}
    <dl class="facts">
      <dt>{t.balance}</dt>
      <dd>{e.balanceNow(rv.before, rv.beforeState)} → <strong class={rv.afterState}>{e.balanceNow(rv.after, rv.afterState)}</strong></dd>
      {#if rv.note}<dt>{t.note}</dt><dd>{rv.note}</dd>{/if}
    </dl>
    {#if risky}
      <div class="warn" role="alert">
        <p class="wtitle">{t.warningsTitle(rv.warnings.length)}</p>
        <EntryWarnings warnings={rv.warnings} />
        {#key draft.nudge}{#if draft.nudge > 0}<p class="nudge">{t.nudge}</p>{/if}{/key}
      </div>
    {/if}
    <div class="actions">
      <Button data-back onclick={back}>{t.back}<kbd>{t.esc}</kbd></Button>
      <Button variant={risky ? 'danger' : 'primary'} autofocus disabled={draft.busy} onclick={() => void save(true)}>
        {draft.busy ? t.saving : risky ? t.saveAnyway : t.save(rv.kind)}<kbd>{risky ? t.ctrlEnter : t.enter}</kbd>
      </Button>
    </div>
  </Dialog>
{/if}

<style>
  .who {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding-bottom: var(--space-3);
    border-bottom: var(--border-width) solid var(--border);
  }

  .avatar {
    display: grid;
    flex: none;
    place-items: center;
    width: var(--target-min);
    height: var(--target-min);
    border-radius: var(--radius-full);
    background: var(--primary);
    color: var(--text-on-brand);
    font-weight: var(--weight-strong);
  }

  p {
    margin: 0;
  }

  .name {
    font: var(--type-title);
  }

  .sub {
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .what {
    display: grid;
    gap: var(--space-1);
    margin: var(--space-4) 0;
    padding: var(--space-3) var(--space-4);
    border-left: 3px solid var(--primary);
    border-radius: var(--radius-sm);
    background: var(--brand-50);
  }

  .what.received {
    border-left-color: var(--success);
    background: var(--success-bg);
  }

  .kind {
    font: var(--type-label);
    font-weight: var(--weight-strong);
    color: var(--primary);
  }

  .received .kind {
    color: var(--success);
  }

  .amount {
    font: var(--type-balance);
    font-variant-numeric: tabular-nums;
  }

  .words {
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .method {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-2);
    margin: 0 0 var(--space-4);
    padding: 0;
    border: 0;
  }

  legend {
    padding: 0 0 var(--space-1);
    font: var(--type-label);
    font-weight: var(--weight-strong);
    color: var(--text-secondary);
  }

  label {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    height: var(--control-height);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    cursor: pointer;
  }

  label.on {
    border-color: var(--success);
    background: var(--success-bg);
    font-weight: var(--weight-strong);
  }

  label input {
    margin: 0;
    accent-color: var(--success);
  }

  label kbd {
    margin-left: auto;
  }

  .facts {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-2) var(--space-4);
    margin: 0;
    font-variant-numeric: tabular-nums;
  }

  dt {
    color: var(--text-secondary);
  }

  dd {
    margin: 0;
  }

  .due {
    color: var(--danger);
  }

  .advance {
    color: var(--success);
  }

  .warn {
    display: grid;
    gap: var(--space-2);
    margin-top: var(--space-4);
    padding: var(--space-3);
    border-radius: var(--radius-sm);
    background: var(--warning-bg);
  }

  .wtitle {
    font-weight: var(--weight-strong);
    color: var(--warning);
  }

  .nudge {
    font: var(--type-label);
    font-weight: var(--weight-strong);
    color: var(--danger);
    animation: shake 300ms var(--ease-out);
  }

  @keyframes shake {
    25% { transform: translateX(-4px); }
    75% { transform: translateX(4px); }
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-5);
  }

  kbd {
    margin-left: var(--space-2);
    padding: 0 var(--space-1);
    border: var(--border-width) solid currentColor;
    border-radius: var(--radius-sm);
    font: var(--type-label);
    opacity: 0.75;
  }
</style>
