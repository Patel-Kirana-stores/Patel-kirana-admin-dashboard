<script lang="ts">
  import { onDestroy } from 'svelte';
  import { failureMessage } from '../api/errors';
  import BrandPanel from '../components/BrandPanel.svelte';
  import Button from '../components/Button.svelte';
  import PasswordField from '../components/PasswordField.svelte';
  import TextField from '../components/TextField.svelte';
  import { en } from '../i18n/en';
  import { session } from '../stores/session.svelte';

  // DESIGN.md §6.1: brown brand panel, white form; login ID and password.
  const t = en.signIn;
  let login = $state('');
  let password = $state('');
  let error = $state('');
  let wait = $state(0);
  let busy = $state(false);
  let help = $state(false);
  let recovering = $state(false);
  // Rarely needed, so not part of the first view's code (AGENTS.md §6.3).
  const loadRecover = () => import('../components/RecoverForm.svelte');
  let passwordInput: HTMLInputElement | undefined = $state();
  let timer: ReturnType<typeof setInterval> | undefined;

  function countdown(seconds: number): void {
    wait = seconds;
    error = t.tooMany(wait);
    clearInterval(timer);
    timer = setInterval(() => {
      wait -= 1;
      if (wait <= 0) {
        clearInterval(timer);
        error = '';
        passwordInput?.focus();
      } else {
        error = t.tooMany(wait);
      }
    }, 1000);
  }

  function forgot(): void {
    if (session.hasRecoveryKey) recovering = true;
    else help = !help;
  }

  function lockedOut(seconds: number): void {
    recovering = false;
    countdown(seconds);
  }

  onDestroy(() => {
    clearInterval(timer);
  });

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy || wait > 0 || login.trim() === '' || password === '') return;
    busy = true;
    const f = await session.signIn(login, password);
    busy = false;
    if (!f) return;
    password = '';
    if (f.code === 'too_many_tries') countdown(f.wait);
    else error = f.code === 'bad_sign_in' ? t.wrong : failureMessage(f);
    passwordInput?.focus();
  }
</script>

<div class="page">
  <BrandPanel />
  <main class="side">
    {#if recovering}
      {#await loadRecover() then m}<m.default onback={() => { recovering = false; }} onlocked={lockedOut} />{/await}
    {:else}
    <form class="form" onsubmit={(e) => void submit(e)} aria-labelledby="signin-title">
      <div class="head">
        <h1 id="signin-title">{t.title}</h1>
        <p>{t.intro}</p>
      </div>
      {#if session.expired}<p class="note" role="status">{t.expired}</p>{/if}
      <TextField label={t.login} bind:value={login} autofocus maxlength={40} />
      <PasswordField label={t.password} bind:value={password} bind:input={passwordInput} disabled={wait > 0} />
      {#if error}<p class="problem" role="alert">{error}</p>{/if}
      <Button type="submit" variant="primary" icon="lock" disabled={busy || wait > 0 || login.trim() === '' || password === ''}>{t.submit}</Button>
      <div class="foot">
        <button type="button" class="link" aria-expanded={help} onclick={forgot}>{t.forgot}</button>
        {#if help}<p class="help">{t.forgotHelp}</p>{/if}
        <p class="stays">{t.stays}</p>
      </div>
    </form>
    {/if}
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
    background: var(--page);
  }

  .side :global(.form) {
    display: grid;
    gap: var(--space-4);
    width: min(var(--unlock-width), 100%);
  }

  .side :global(.head) {
    display: grid;
    gap: var(--space-1);
    margin-bottom: var(--space-2);
  }

  .side :global(h1) {
    margin: 0;
    font: var(--type-page-title);
  }

  .side :global(.head p),
  .help,
  .stays {
    margin: 0;
    color: var(--text-secondary);
  }

  .note {
    margin: 0;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-sm);
    background: var(--brand-50);
    color: var(--brand-600);
    font: var(--type-label);
  }

  .side :global(.problem) {
    margin: 0;
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius-sm);
    background: var(--danger-bg);
    color: var(--danger);
    font: var(--type-label);
  }

  .side :global(.form .btn) {
    width: 100%;
  }

  .foot {
    display: grid;
    gap: var(--space-2);
    padding-top: var(--space-2);
    font: var(--type-label);
  }

  .link {
    justify-self: start;
    padding: 0;
    border: 0;
    background: none;
    color: var(--primary);
    font: inherit;
    font-weight: var(--weight-medium);
    text-decoration: underline;
    cursor: pointer;
  }

  .stays {
    color: var(--text-muted);
  }
</style>
