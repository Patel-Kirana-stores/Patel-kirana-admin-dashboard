<script lang="ts">
  import { setAutoLock } from '../api/settings';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import { session } from '../stores/session.svelte';
  import Button from './Button.svelte';
  import Card from './Card.svelte';

  interface Props {
    autoLock: number;
    staleDays: number;
  }

  let { autoLock, staleDays }: Props = $props();
  const t = en.settings;
  const CHOICES = [1, 2, 5, 10, 15, 30, 60, 120];
  const id = $props.id();
  // The select edits a local copy; a new saved value from props resets it.
  let minutes = $derived(autoLock);
  let error = $state('');
  let busy = $state(false);

  async function save(): Promise<void> {
    busy = true;
    const r = await setAutoLock(minutes);
    busy = false;
    if (!r.ok) {
      error = r.fields.autoLock ? fieldMessage(r.fields.autoLock) : failureMessage(r);
      return;
    }
    error = '';
    session.setAutoLock(r.value.autoLock);
    toasts.success(t.toasts.autoLock(r.value.autoLock));
  }
</script>

<Card heading={t.security}>
  <div class="row">
    <label for={id}>{t.autoLock}</label>
    <select {id} bind:value={minutes} aria-describedby="{id}-hint">
      {#each CHOICES as m (m)}<option value={m}>{m} {t.minutes}</option>{/each}
    </select>
    <Button small disabled={busy || minutes === autoLock} onclick={() => void save()}>{t.saveAutoLock}</Button>
  </div>
  <p id="{id}-hint" class="hint">{t.autoLockHint}</p>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="row">
    <span class="label">{t.staleDays}</span>
    <span class="value">{staleDays} {t.days}</span>
  </div>
  <p class="hint">{t.staleHint}</p>
</Card>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  label,
  .label {
    min-width: 200px;
    font-weight: var(--weight-medium);
  }

  select {
    height: var(--target-min);
    padding: 0 var(--space-2);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: var(--surface);
  }

  .value {
    font-variant-numeric: tabular-nums;
  }

  .hint,
  .error {
    margin: calc(-1 * var(--space-2)) 0 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .error {
    color: var(--danger);
  }
</style>
