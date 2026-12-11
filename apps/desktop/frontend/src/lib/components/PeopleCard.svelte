<script lang="ts">
  import { listPeople, setPersonActive, type PersonRow } from '../api/people';
  import { failureMessage } from '../api/errors';
  import { dialogs } from '../feedback/dialogs.svelte';
  import { toasts } from '../feedback/toasts.svelte';
  import { en } from '../i18n/en';
  import { session } from '../stores/session.svelte';
  import Button from './Button.svelte';
  import Card from './Card.svelte';
  import PersonDialog from './PersonDialog.svelte';
  import PinDialog from './PinDialog.svelte';

  const t = en.settings;
  let rows = $state<PersonRow[]>([]);
  let open = $state<{ kind: 'add' } | { kind: 'edit' | 'pin'; person: PersonRow } | null>(null);

  function sub(p: PersonRow): string {
    return [t.roles[p.role] ?? p.role, p.hasPin ? '' : t.noPin, p.active ? '' : t.removed].filter(Boolean).join(' · ');
  }

  async function load(): Promise<void> {
    const r = await listPeople();
    if (r.ok) rows = r.value;
    else toasts.error(failureMessage(r));
  }

  $effect(() => {
    void load();
  });

  async function setActive(p: PersonRow, active: boolean): Promise<void> {
    if (!active) {
      const a = await dialogs.ask({ title: t.removePerson.title(p.name), body: t.removePerson.body, confirm: t.removePerson.confirm, tone: 'danger' });
      if (!a.ok) return;
    }
    const r = await setPersonActive(p.id, active);
    if (!r.ok) {
      toasts.error(failureMessage(r));
      return;
    }
    rows = r.value;
    await session.load();
    toasts.success(active ? t.toasts.personRestored(p.name) : t.toasts.personRemoved(p.name));
  }

  async function saved(next: PersonRow[]): Promise<void> {
    rows = next;
    await session.load();
  }
</script>

<Card heading={t.people}>
  <p class="intro">{t.peopleHint}</p>
  <ul>
    {#each rows as p (p.id)}
      <li class:off={!p.active}>
        <span class="avatar" aria-hidden="true">{p.name.slice(0, 1).toUpperCase()}</span>
        <span class="who">
          <span class="name">{p.name}{#if p.isMe}<span class="tag">{t.you}</span>{/if}</span>
          <span class="sub">{sub(p)}</span>
        </span>
        <span class="acts">
          {#if p.active}
            <Button small variant="ghost" icon="pencil" onclick={() => { open = { kind: 'edit', person: p }; }}>{t.edit}</Button>
            <Button small variant="ghost" icon="key" onclick={() => { open = { kind: 'pin', person: p }; }}>{t.changePin}</Button>
            {#if !p.isMe}<Button small variant="ghost" icon="trash" onclick={() => void setActive(p, false)}>{t.remove}</Button>{/if}
          {:else}
            <Button small icon="undo" onclick={() => void setActive(p, true)}>{t.restore}</Button>
          {/if}
        </span>
      </li>
    {/each}
  </ul>
  <div><Button icon="userPlus" onclick={() => { open = { kind: 'add' }; }}>{t.addPerson}</Button></div>
</Card>

{#if open?.kind === 'add'}
  <PersonDialog onclose={() => { open = null; }} onsaved={(r: PersonRow[]) => void saved(r)} />
{:else if open?.kind === 'edit'}
  <PersonDialog editing={open.person} onclose={() => { open = null; }} onsaved={(r: PersonRow[]) => void saved(r)} />
{:else if open?.kind === 'pin'}
  <PinDialog person={open.person} onclose={() => { open = null; }} />
{/if}

<style>
  .intro {
    margin: 0;
    color: var(--text-secondary);
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--row-min-height);
    border-bottom: var(--border-width) solid var(--border);
  }

  li.off {
    color: var(--text-muted);
  }

  .avatar {
    display: grid;
    place-items: center;
    width: var(--avatar-size);
    height: var(--avatar-size);
    border-radius: var(--radius-full);
    background: var(--surface-selected);
    font: var(--type-label);
    font-weight: var(--weight-strong);
  }

  .who {
    display: grid;
  }

  .name {
    font-weight: var(--weight-medium);
  }

  .sub {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .tag {
    margin-left: var(--space-2);
    padding: 0 var(--space-1);
    border-radius: var(--radius-sm);
    background: var(--brand-50);
    color: var(--primary);
    font: var(--type-label);
  }

  .acts {
    display: flex;
    gap: var(--space-1);
  }
</style>
