<script lang="ts">
  import { untrack } from 'svelte';
  import { addPerson, roleName, updatePerson, type PersonRow, type RoleName } from '../api/people';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import TextField from './TextField.svelte';

  // Add a person with a PIN, or rename one / change their role.
  interface Props {
    editing?: PersonRow;
    onclose: () => void;
    onsaved: (rows: PersonRow[]) => void;
  }

  let { editing, onclose, onsaved }: Props = $props();
  const t = en.settings.personDialog;
  // The form starts from the props once; later prop changes don't reset it.
  let name = $state(untrack(() => editing?.name ?? ''));
  let role = $state<RoleName>(untrack(() => (editing ? roleName(editing.role) : 'helper')));
  let pin = $state('');
  let confirm = $state('');
  let errors = $state<Record<string, string>>({});
  let busy = $state(false);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const r = editing ? await updatePerson(editing.id, name, role) : await addPerson(name, role, pin, confirm);
    busy = false;
    if (!r.ok) {
      errors = r.fields;
      if (r.code !== 'validation') toasts.error(failureMessage(r));
      return;
    }
    toasts.success(editing ? en.settings.toasts.personSaved(name.trim()) : en.settings.toasts.personAdded(name.trim()));
    onsaved(r.value);
    onclose();
  }

  const err = (k: string): string => (errors[k] ? fieldMessage(errors[k]) : '');
</script>

<Dialog title={editing ? t.editTitle : t.addTitle} size="small" {onclose}>
  <form onsubmit={(e) => void submit(e)}>
    <TextField label={t.name} bind:value={name} error={err('name')} maxlength={40} autofocus />
    <fieldset>
      <legend>{t.role}</legend>
      <div class="roles">
        <label><input type="radio" name="role" checked={role === 'helper'} onchange={() => { role = 'helper'; }} /> {en.settings.roles.helper}</label>
        <label><input type="radio" name="role" checked={role === 'owner'} onchange={() => { role = 'owner'; }} /> {en.settings.roles.owner}</label>
      </div>
      <p class="hint">{t.roleHint}</p>
      {#if err('role')}<p class="error">{err('role')}</p>{/if}
    </fieldset>
    {#if !editing}
      <TextField label={t.pin} bind:value={pin} error={err('pin')} hint={t.pinHint} type="password" inputmode="numeric" maxlength={6} />
      <TextField label={t.confirm} bind:value={confirm} error={err('confirm')} type="password" inputmode="numeric" maxlength={6} />
    {/if}
    <div class="buttons">
      <Button onclick={onclose}>{t.cancel}</Button>
      <Button type="submit" variant="primary" disabled={busy}>{editing ? t.save : t.add}</Button>
    </div>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: var(--space-4);
  }

  fieldset {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    border: 0;
  }

  legend {
    margin-bottom: var(--space-1);
    font: var(--type-label);
    font-weight: var(--weight-strong);
    color: var(--text-secondary);
  }

  .roles {
    display: flex;
    gap: var(--space-5);
  }

  label {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .hint,
  .error {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .error {
    color: var(--danger);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    padding-top: var(--space-2);
  }
</style>
