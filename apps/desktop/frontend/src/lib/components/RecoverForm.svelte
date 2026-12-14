<script lang="ts">
  import { failureMessage } from '../api/errors';
  import { en, fieldMessage } from '../i18n/en';
  import { session } from '../stores/session.svelte';
  import Button from './Button.svelte';
  import PasswordField from './PasswordField.svelte';
  import TextField from './TextField.svelte';

  // "Forgot the password?" with a recovery key (ADR 0014).
  interface Props {
    onback: () => void;
    /** too many wrong tries: the sign-in screen counts down */
    onlocked: (seconds: number) => void;
  }

  let { onback, onlocked }: Props = $props();
  const t = en.signIn;
  let key = $state('');
  let password = $state('');
  let confirm = $state('');
  let errors = $state<Record<string, string>>({});
  let problem = $state('');
  let busy = $state(false);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const f = await session.recover(key, password, confirm);
    busy = false;
    if (!f) return;
    if (f.code === 'too_many_tries') {
      onlocked(f.wait);
      return;
    }
    errors = f.fields;
    problem = f.code === 'validation' ? '' : failureMessage(f);
  }

  const err = (k: string): string => (errors[k] ? fieldMessage(errors[k]) : '');
</script>

<form class="form" onsubmit={(e) => void submit(e)} aria-labelledby="recover-title">
  <div class="head">
    <h1 id="recover-title">{t.recoverTitle}</h1>
    <p>{t.recoverIntro}</p>
  </div>
  <TextField label={t.key} bind:value={key} error={err('key')} placeholder={t.keyPlaceholder} autofocus maxlength={40} />
  <PasswordField label={t.newPassword} bind:value={password} error={err('password')} hint={en.setup.passwordHint} autocomplete="new-password" />
  <PasswordField label={t.confirm} bind:value={confirm} error={err('confirm')} autocomplete="new-password" />
  {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
  <Button type="submit" variant="primary" icon="key" disabled={busy || key.trim() === '' || password === ''}>{t.recoverSubmit}</Button>
  <Button variant="ghost" icon="arrowLeft" onclick={onback}>{t.back}</Button>
</form>
