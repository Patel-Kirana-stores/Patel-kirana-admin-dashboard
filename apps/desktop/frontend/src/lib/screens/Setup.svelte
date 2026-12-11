<script lang="ts">
  import { failureMessage } from '../api/errors';
  import Button from '../components/Button.svelte';
  import Logo from '../components/Logo.svelte';
  import TextField from '../components/TextField.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import { session } from '../stores/session.svelte';

  // First run (PRD F5): the owner names themself and picks a PIN.
  let name = $state('');
  let pin = $state('');
  let confirm = $state('');
  let errors = $state<Record<string, string>>({});
  let problem = $state('');
  let busy = $state(false);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const f = await session.setup(name, pin, confirm);
    busy = false;
    if (!f) return;
    errors = f.fields;
    problem = f.code === 'validation' ? '' : failureMessage(f);
  }

  const err = (k: string): string => (errors[k] ? fieldMessage(errors[k]) : '');
</script>

<div class="page">
  <form class="card" onsubmit={(e) => void submit(e)}>
    <Logo />
    <div class="head">
      <h1>{en.setup.title}</h1>
      <p>{en.setup.intro}</p>
    </div>
    <TextField label={en.setup.name} bind:value={name} error={err('name')} hint={en.setup.namePlaceholder} />
    <TextField label={en.setup.pin} bind:value={pin} error={err('pin')} hint={en.setup.pinHint} type="password" inputmode="numeric" />
    <TextField label={en.setup.confirm} bind:value={confirm} error={err('confirm')} type="password" inputmode="numeric" />
    {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
    <Button type="submit" variant="primary" disabled={busy}>{en.setup.start}</Button>
  </form>
</div>

<style>
  .page {
    display: grid;
    place-items: center;
    min-height: 100vh;
    padding: var(--space-7);
  }

  .card {
    display: grid;
    gap: var(--space-4);
    width: min(var(--unlock-width), 100%);
    padding: var(--space-7) var(--space-6);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface);
    box-shadow: var(--shadow-panel);
  }

  .head {
    display: grid;
    gap: var(--space-1);
  }

  h1 {
    margin: 0;
    font: var(--type-title);
  }

  p {
    margin: 0;
    color: var(--text-secondary);
  }

  .problem {
    color: var(--danger);
    font: var(--type-label);
  }
</style>
