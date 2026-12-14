<script lang="ts">
  import { makeRecoveryKey } from '../api/access';
  import { failureMessage } from '../api/errors';
  import { fieldMessage } from '../i18n/en';
  import { settingsText } from '../i18n/settings';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import PasswordField from './PasswordField.svelte';

  interface Props {
    /** opened by the app itself because no key exists yet */
    nudge?: boolean;
    onclose: () => void;
    onmade: (key: string) => void;
  }

  let { nudge = false, onclose, onmade }: Props = $props();
  const t = settingsText.makeKey;
  let current = $state('');
  let error = $state('');
  let busy = $state(false);
  let input: HTMLInputElement | undefined = $state();

  async function make(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy || current === '') return;
    busy = true;
    const r = await makeRecoveryKey(current);
    busy = false;
    if (r.ok) {
      onmade(r.value);
      return;
    }
    if (r.code === 'locked') return;
    current = '';
    error = r.fields.current ? fieldMessage(r.fields.current) : failureMessage(r);
    input?.focus();
  }
</script>

<Dialog title={t.title} size="small" {onclose}>
  <form class="stack" onsubmit={(e) => void make(e)}>
    <p>{nudge ? t.nudge : t.intro}</p>
    <PasswordField label={t.current} bind:value={current} bind:input {error} autofocus />
    <div class="actions">
      <Button onclick={onclose}>{t.later}</Button>
      <Button type="submit" variant="primary" icon="key" disabled={busy || current === ''}>{t.make}</Button>
    </div>
  </form>
</Dialog>
