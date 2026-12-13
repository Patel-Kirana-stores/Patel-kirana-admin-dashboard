<script lang="ts">
  import { untrack } from 'svelte';
  import { updateAccount, type AccountView } from '../api/access';
  import { failureMessage } from '../api/errors';
  import { en, fieldMessage } from '../i18n/en';
  import { me } from '../stores/me.svelte';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import PasswordField from './PasswordField.svelte';
  import TextField from './TextField.svelte';

  interface Props {
    view: AccountView;
    onclose: () => void;
    onsaved: (v: AccountView) => void;
  }

  let { view, onclose, onsaved }: Props = $props();
  const t = en.settings.accountDialog;
  // Seeded once from the saved details; the dialog edits its own copy.
  const start = untrack(() => ({ ...view }));
  let name = $state(start.name);
  let login = $state(start.login);
  let email = $state(start.email);
  let current = $state('');
  let errors = $state<Record<string, string>>({});
  let problem = $state('');
  let busy = $state(false);
  let currentInput: HTMLInputElement | undefined = $state();

  async function save(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const r = await updateAccount(name, login, email, current);
    busy = false;
    if (r.ok) {
      me.set({ id: me.id, name: r.value.name, role: me.role });
      onsaved(r.value);
      return;
    }
    if (r.code === 'locked') return; // the session store shows sign in
    current = '';
    errors = r.fields;
    if (errors.current) currentInput?.focus();
    problem = r.code === 'validation' ? '' : failureMessage(r);
  }

  const err = (k: string): string => (errors[k] ? fieldMessage(errors[k]) : '');
</script>

<Dialog title={t.title} size="small" {onclose}>
  <form onsubmit={(e) => void save(e)}>
    <TextField label={t.name} bind:value={name} error={err('name')} autofocus maxlength={40} />
    <TextField label={t.login} bind:value={login} error={err('login')} hint={t.loginHint} maxlength={40} />
    <TextField label={t.email} bind:value={email} error={err('email')} hint={t.emailHint} optional maxlength={254} />
    <PasswordField label={t.current} bind:value={current} bind:input={currentInput} error={err('current')} hint={t.currentHint} />
    {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
    <div class="buttons">
      <Button onclick={onclose}>{t.cancel}</Button>
      <Button type="submit" variant="primary" disabled={busy || current === ''}>{t.save}</Button>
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
