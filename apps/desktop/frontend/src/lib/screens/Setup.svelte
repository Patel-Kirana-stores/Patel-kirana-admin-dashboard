<script lang="ts">
  import { failureMessage } from '../api/errors';
  import BrandPanel from '../components/BrandPanel.svelte';
  import Button from '../components/Button.svelte';
  import PasswordField from '../components/PasswordField.svelte';
  import TextField from '../components/TextField.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import { session } from '../stores/session.svelte';

  // First run (PRD F5): the owner names themself and picks a login.
  const t = en.setup;
  let name = $state('');
  let login = $state('');
  let email = $state('');
  let password = $state('');
  let confirm = $state('');
  let errors = $state<Record<string, string>>({});
  let problem = $state('');
  let busy = $state(false);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const f = await session.setup({ name, login, email, password, confirm });
    busy = false;
    if (!f) return;
    errors = f.fields;
    problem = f.code === 'validation' ? '' : failureMessage(f);
  }

  const err = (k: string): string => (errors[k] ? fieldMessage(errors[k]) : '');
</script>

<div class="page">
  <BrandPanel />
  <main class="side">
    <form class="form" onsubmit={(e) => void submit(e)} aria-labelledby="setup-title">
      <div class="head">
        <h1 id="setup-title">{t.title}</h1>
        <p>{t.intro}</p>
      </div>
      <TextField label={t.name} bind:value={name} error={err('name')} placeholder={t.namePlaceholder} autofocus maxlength={40} />
      <TextField label={t.login} bind:value={login} error={err('login')} hint={t.loginHint} maxlength={40} />
      <TextField label={t.email} bind:value={email} error={err('email')} hint={t.emailHint} optional maxlength={254} />
      <PasswordField label={t.password} bind:value={password} error={err('password')} hint={t.passwordHint} autocomplete="new-password" />
      <PasswordField label={t.confirm} bind:value={confirm} error={err('confirm')} autocomplete="new-password" />
      {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
      <Button type="submit" variant="primary" disabled={busy}>{t.start}</Button>
    </form>
  </main>
</div>

<style>
  .page {
    display: grid;
    grid-template-columns: var(--signin-panel-width) minmax(0, 1fr);
    min-height: 100vh;
  }

  .side {
    display: grid;
    place-items: center;
    padding: var(--space-8);
    overflow-y: auto;
  }

  .form {
    display: grid;
    gap: var(--space-4);
    width: min(var(--unlock-width), 100%);
  }

  .head {
    display: grid;
    gap: var(--space-1);
  }

  h1 {
    margin: 0;
    font: var(--type-page-title);
  }

  .head p {
    margin: 0;
    color: var(--text-secondary);
  }

  .problem {
    margin: 0;
    color: var(--danger);
    font: var(--type-label);
  }

  .form :global(.btn) {
    width: 100%;
  }
</style>
