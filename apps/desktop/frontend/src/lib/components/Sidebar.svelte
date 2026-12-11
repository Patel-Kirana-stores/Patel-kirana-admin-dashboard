<script lang="ts">
  import { en } from '../i18n/en';
  import { TABS, type Tab } from '../keyboard';
  import type { IconName } from '../icons';
  import Icon from './Icon.svelte';
  import Logo from './Logo.svelte';

  interface Props {
    active: Tab;
    onselect: (tab: Tab) => void;
    pendingUploads: number;
    person: string;
    role: string;
  }

  let { active, onselect, pendingUploads, person, role }: Props = $props();

  const ICONS: Record<Tab, IconName> = { prices: 'tag', khata: 'notebook' };
</script>

<aside class="sidebar">
  <Logo />
  <nav aria-label={en.nav.label}>
    {#each TABS as tab, i (tab)}
      <button
        type="button"
        class="item"
        class:active={tab === active}
        aria-current={tab === active ? 'page' : undefined}
        onclick={() => {
          onselect(tab);
        }}
      >
        <Icon name={ICONS[tab]} size="nav" />
        <span class="label">{en.nav[tab]}</span>
        <kbd aria-hidden="true">{en.nav.shortcut(i + 1)}</kbd>
      </button>
    {/each}
  </nav>

  <div class="foot">
    <div class="sync" class:waiting={pendingUploads > 0} role="status">
      <Icon name={pendingUploads > 0 ? 'upload' : 'check'} />
      <div>
        <p class="strong">{pendingUploads > 0 ? en.shell.waiting(pendingUploads) : en.shell.saved}</p>
        <p class="hint">{pendingUploads > 0 ? en.shell.waitingHint : en.shell.savedHint}</p>
      </div>
    </div>
    {#if person}
      <div class="person">
        <span class="avatar" aria-hidden="true">{person.slice(0, 1).toUpperCase()}</span>
        <div>
          <p class="strong">{person}</p>
          <p class="hint">{en.shell.roles[role] ?? role}</p>
        </div>
      </div>
    {/if}
  </div>
</aside>

<style>
  .sidebar {
    position: sticky;
    top: 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-7);
    width: var(--sidebar-width);
    height: 100vh;
    padding: var(--space-6) var(--space-4);
    border-right: var(--border-width) solid var(--border);
    background: var(--surface);
  }

  .sidebar > :global(.logo) {
    padding: 0 var(--space-2);
  }

  nav {
    display: grid;
    gap: var(--space-1);
  }

  .item {
    position: relative;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    height: var(--nav-item-height);
    padding: 0 var(--space-3);
    border: 0;
    border-radius: var(--radius);
    background: none;
    color: var(--text-secondary);
    font-weight: var(--weight-medium);
    text-align: left;
    cursor: pointer;
    transition:
      background-color var(--motion-fast) var(--ease-out),
      color var(--motion-fast) var(--ease-out);
  }

  .item:hover {
    background: var(--brand-50);
    color: var(--text-primary);
  }

  .item.active {
    background: var(--brand-100);
    color: var(--brand-700);
    font-weight: var(--weight-strong);
  }

  .item.active::before {
    content: '';
    position: absolute;
    top: var(--space-2);
    bottom: var(--space-2);
    left: 0;
    width: var(--nav-marker);
    border-radius: var(--radius-full);
    background: var(--accent);
  }

  .label {
    flex: 1;
  }

  kbd {
    font: var(--type-label);
    color: var(--text-muted);
    visibility: hidden;
  }

  .item:hover kbd,
  .item:focus-visible kbd {
    visibility: visible;
  }

  .foot {
    display: grid;
    gap: var(--space-3);
    margin-top: auto;
  }

  .sync {
    display: flex;
    align-items: flex-start;
    gap: var(--space-3);
    padding: var(--space-3);
    border-radius: var(--radius);
    background: var(--success-bg);
    color: var(--success);
  }

  .sync.waiting {
    background: var(--info-bg);
    color: var(--info);
  }

  p {
    margin: 0;
  }

  .strong {
    font: var(--type-label);
    font-weight: var(--weight-strong);
  }

  .hint {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .sync .hint {
    color: inherit;
  }

  .person {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-2) 0;
    border-top: var(--border-width) solid var(--border);
  }

  .avatar {
    display: grid;
    place-items: center;
    width: var(--avatar-size);
    height: var(--avatar-size);
    border-radius: var(--radius-full);
    background: var(--accent-bg);
    color: var(--accent-text);
    font-weight: var(--weight-strong);
  }
</style>
