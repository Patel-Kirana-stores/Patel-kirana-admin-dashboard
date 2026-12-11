<script lang="ts">
  import { onDestroy } from 'svelte';
  import { failureMessage } from '../api/errors';
  import Logo from '../components/Logo.svelte';
  import PinPad from '../components/PinPad.svelte';
  import Button from '../components/Button.svelte';
  import { en } from '../i18n/en';
  import { session } from '../stores/session.svelte';

  // DESIGN.md §6.1: white page, centred card, person picker, PIN pad.
  let personId = $state(session.people[0]?.id ?? '');
  let pin = $state('');
  let error = $state('');
  let wait = $state(0);
  let busy = $state(false);
  let pinInput: HTMLInputElement | undefined = $state();
  let timer: ReturnType<typeof setInterval> | undefined;

  const person = $derived(session.people.find((p) => p.id === personId));

  $effect(() => {
    if (!session.people.some((p) => p.id === personId)) personId = session.people[0]?.id ?? '';
  });

  function countdown(seconds: number): void {
    wait = seconds;
    clearInterval(timer);
    timer = setInterval(() => {
      wait -= 1;
      if (wait <= 0) {
        clearInterval(timer);
        error = '';
        pinInput?.focus();
      } else {
        error = en.unlock.lockedFor(wait);
      }
    }, 1000);
  }

  onDestroy(() => {
    clearInterval(timer);
  });

  async function submit(): Promise<void> {
    if (busy || wait > 0 || !personId || pin.length < 4) return;
    busy = true;
    const f = await session.unlock(personId, pin);
    busy = false;
    pin = '';
    if (!f) return;
    error = f.code === 'wrong_pin' ? en.unlock.wrong : failureMessage(f);
    if (f.code === 'pin_locked') countdown(f.wait);
    pinInput?.focus();
  }

  function choose(id: string): void {
    personId = id;
    pin = '';
    error = '';
    pinInput?.focus();
  }
</script>

<div class="page">
  <form
    class="card"
    onsubmit={(e) => {
      e.preventDefault();
      void submit();
    }}
  >
    <Logo />
    <h1>{en.unlock.who}</h1>
    {#if session.people.length > 1}
      <div class="people" role="radiogroup" aria-label={en.unlock.who}>
        {#each session.people as p (p.id)}
          <button
            type="button"
            role="radio"
            aria-checked={p.id === personId}
            class="person"
            class:chosen={p.id === personId}
            onclick={() => { choose(p.id); }}
          >
            <span class="avatar" aria-hidden="true">{p.name.slice(0, 1).toUpperCase()}</span>
            <span class="name">{p.name}</span>
            <span class="role">{en.shell.roles[p.role] ?? p.role}</span>
          </button>
        {/each}
      </div>
    {:else if person}
      <p class="only">{person.name}</p>
    {/if}
    <PinPad bind:value={pin} bind:input={pinInput} label={person ? en.unlock.pinFor(person.name) : en.unlock.pin} {error} disabled={wait > 0} onsubmit={() => void submit()} />
    <Button type="submit" variant="primary" icon="lock" disabled={busy || wait > 0 || pin.length < 4}>{en.unlock.unlock}</Button>
  </form>
</div>

<style>
  .page {
    display: grid;
    place-items: center;
    min-height: 100vh;
    padding: var(--space-7);
    background: var(--page);
  }

  .card {
    display: grid;
    justify-items: center;
    gap: var(--space-5);
    width: min(var(--unlock-width), 100%);
    padding: var(--space-7) var(--space-6);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface);
    box-shadow: var(--shadow-panel);
  }

  h1 {
    margin: 0;
    font: var(--type-title);
  }

  .people {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
    gap: var(--space-2);
    width: 100%;
  }

  .person {
    display: grid;
    justify-items: center;
    gap: var(--space-1);
    padding: var(--space-3) var(--space-2);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
    cursor: pointer;
  }

  .person:hover {
    background: var(--surface-hover);
  }

  .person.chosen {
    border-color: var(--primary);
    background: var(--brand-50);
  }

  .avatar {
    display: grid;
    place-items: center;
    width: var(--avatar-size);
    height: var(--avatar-size);
    border-radius: var(--radius-full);
    background: var(--surface-selected);
    font-weight: var(--weight-strong);
  }

  .chosen .avatar {
    background: var(--primary);
    color: var(--text-on-brand);
  }

  .name {
    font-weight: var(--weight-medium);
  }

  .role,
  .only {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .only {
    font: var(--type-heading);
    color: var(--text-primary);
  }

  .card :global(.btn) {
    width: 100%;
  }
</style>
