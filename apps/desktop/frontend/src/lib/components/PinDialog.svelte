<script lang="ts">
  import { changePin, type PersonRow } from '../api/people';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import TextField from './TextField.svelte';

  // Change a PIN: your own needs the current one; the owner resets others.
  interface Props {
    person: PersonRow;
    onclose: () => void;
  }

  let { person, onclose }: Props = $props();
  const t = en.settings.pinDialog;
  let current = $state('');
  let pin = $state('');
  let confirm = $state('');
  let errors = $state<Record<string, string>>({});
  let busy = $state(false);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const r = await changePin(person.id, current, pin, confirm);
    busy = false;
    if (!r.ok) {
      errors = r.fields;
      current = '';
      if (r.code !== 'validation') toasts.error(failureMessage(r));
      return;
    }
    toasts.success(en.settings.toasts.pinChanged(person.name));
    onclose();
  }

  const err = (k: string): string => (errors[k] ? fieldMessage(errors[k]) : '');
</script>

<Dialog title={t.title(person.name)} size="small" {onclose}>
  <form onsubmit={(e) => void submit(e)}>
    {#if person.isMe && person.hasPin}
      <TextField label={t.current} bind:value={current} error={err('current')} type="password" inputmode="numeric" maxlength={6} autofocus />
    {/if}
    <TextField label={t.pin} bind:value={pin} error={err('pin')} hint={en.settings.personDialog.pinHint} type="password" inputmode="numeric" maxlength={6} autofocus={!person.isMe} />
    <TextField label={t.confirm} bind:value={confirm} error={err('confirm')} type="password" inputmode="numeric" maxlength={6} />
    <div class="buttons">
      <Button onclick={onclose}>{t.cancel}</Button>
      <Button type="submit" variant="primary" disabled={busy}>{t.save}</Button>
    </div>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: var(--space-4);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    padding-top: var(--space-2);
  }
</style>
