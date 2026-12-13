<script lang="ts">
  import { changePassword } from '../api/access';
  import { failureMessage } from '../api/errors';
  import { en, fieldMessage } from '../i18n/en';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import PasswordField from './PasswordField.svelte';

  interface Props {
    onclose: () => void;
    onsaved: () => void;
  }

  let { onclose, onsaved }: Props = $props();
  const t = en.settings.passwordDialog;
  let current = $state('');
  let password = $state('');
  let confirm = $state('');
  let errors = $state<Record<string, string>>({});
  let problem = $state('');
  let busy = $state(false);
  let currentInput: HTMLInputElement | undefined = $state();

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const r = await changePassword(current, password, confirm);
    busy = false;
    if (r.ok) {
      onsaved();
      return;
    }
    if (r.code === 'locked') return;
    errors = r.fields;
    if (errors.current) {
      current = '';
      currentInput?.focus();
    }
    problem = r.code === 'validation' ? '' : failureMessage(r);
  }

  const err = (k: string): string => (errors[k] ? fieldMessage(errors[k]) : '');
</script>

<Dialog title={t.title} size="small" {onclose}>
  <form onsubmit={(e) => void save(e)}>
    <PasswordField label={t.current} bind:value={current} bind:input={currentInput} error={err('current')} autofocus />
    <PasswordField label={t.password} bind:value={password} error={err('password')} hint={t.passwordHint} autocomplete="new-password" />
    <PasswordField label={t.confirm} bind:value={confirm} error={err('confirm')} autocomplete="new-password" />
    {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
    <div class="buttons">
      <Button onclick={onclose}>{t.cancel}</Button>
      <Button type="submit" variant="primary" disabled={busy || current === '' || password === ''}>{t.save}</Button>
    </div>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: var(--space-4);
  }

  .problem {
    margin: 0;
    color: var(--danger);
    font: var(--type-label);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
