<script lang="ts">
  import { dialogs, type Request } from '../feedback/dialogs.svelte';
  import { en } from '../i18n/en';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';

  // One dialog at a time, from the shared queue (feedback/dialogs).
  interface Props {
    req: Request;
  }

  let { req }: Props = $props();
  const id = $props.id();
  let reason = $state('');
  let pin = $state('');
  let touched = $state(false);
  let busy = $state(false);
  let problem = $state('');
  const missingReason = $derived(req.reason !== undefined && reason.trim() === '');
  const missingPin = $derived(req.pin !== undefined && pin.trim() === '');

  async function confirm(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    touched = true;
    if (missingReason || missingPin || busy) return;
    const answer = { ok: true, reason: reason.trim(), pin: pin.trim() };
    if (req.check) {
      busy = true;
      problem = (await req.check(answer)) ?? '';
      busy = false;
      if (problem) {
        pin = '';
        return;
      }
    }
    dialogs.answer(answer);
  }
</script>

<Dialog title={req.title} size="small" onclose={() => { dialogs.cancel(); }}>
  <form onsubmit={(e) => { void confirm(e); }}>
    {#if req.body}<p class="body">{req.body}</p>{/if}
    {#if req.facts && req.facts.length > 0}
      <dl class="facts">
        {#each req.facts as [k, v] (k)}<dt>{k}</dt><dd>{v}</dd>{/each}
      </dl>
    {/if}
    {#if req.reason}
      <div class="field">
        <label for="{id}-reason">{req.reason.label}</label>
        <!-- svelte-ignore a11y_autofocus -->
        <input
          id="{id}-reason"
          aria-describedby={touched && missingReason ? `${id}-reason-error` : undefined}
          bind:value={reason}
          autofocus
          placeholder={req.reason.placeholder ?? ''}
          maxlength="200"
          aria-invalid={touched && missingReason}
          autocomplete="off"
        />
        {#if touched && missingReason}<span id="{id}-reason-error" class="error">{en.feedback.reasonRequired}</span>{/if}
      </div>
    {/if}
    {#if req.pin}
      <div class="field">
        <label for="{id}-pin">{req.pin.label}</label>
        <!-- svelte-ignore a11y_autofocus -->
        <input
          id="{id}-pin"
          aria-describedby={touched && missingPin ? `${id}-pin-error` : undefined}
          bind:value={pin}
          autofocus={!req.reason}
          type="password"
          inputmode="numeric"
          maxlength="6"
          autocomplete="off"
          aria-invalid={touched && missingPin}
        />
        {#if touched && missingPin}<span id="{id}-pin-error" class="error">{en.feedback.pinRequired}</span>{/if}
      </div>
    {/if}
    {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
    <div class="buttons">
      {#if !req.alert}
        <Button type="button" onclick={() => { dialogs.cancel(); }}>{req.cancel ?? en.feedback.cancel}</Button>
      {/if}
      <Button type="submit" variant={req.tone === 'danger' ? 'danger' : 'primary'} autofocus={!req.reason && !req.pin} disabled={busy}>
        {req.confirm}
      </Button>
    </div>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: var(--space-4);
  }

  .body {
    margin: 0;
    color: var(--text-secondary);
  }

  .facts {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-1) var(--space-4);
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface-sunken);
  }

  dt {
    color: var(--text-secondary);
  }

  dd {
    margin: 0;
    font-weight: var(--weight-medium);
    font-variant-numeric: tabular-nums;
  }

  .field {
    display: grid;
    gap: var(--space-1);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    color: var(--text-secondary);
  }

  input {
    height: var(--control-height);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    font: var(--type-body);
    color: var(--text-primary);
  }

  input[aria-invalid='true'] {
    border-color: var(--danger);
  }

  .error {
    font-weight: var(--weight-regular);
    color: var(--danger);
  }

  .problem {
    margin: 0;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-sm);
    background: var(--danger-bg);
    color: var(--danger);
    font: var(--type-label);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    padding-top: var(--space-2);
  }
</style>
