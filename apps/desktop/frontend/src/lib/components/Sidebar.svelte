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
    /** off | ok | failing (ADR 0010) */
    cloud?: string;
    refused?: number;
    person: string;
    role: string;
    onquick: () => void;
    onsignout: () => void;
  }

  let { active, onselect, pendingUploads, cloud = 'off', refused = 0, person, role, onquick, onsignout }: Props = $props();
  const s = en.shell;
  const strong = $derived(refused > 0 ? s.refused(refused) : pendingUploads > 0 ? s.waiting(pendingUploads) : s.saved);
  const hint = $derived(
    refused > 0 ? s.refusedHint
    : cloud === 'failing' ? s.offline
    : cloud === 'off' ? (pendingUploads > 0 ? s.waitingHint : s.savedHint)
    : pendingUploads > 0 ? s.uploading : s.cloudSaved,
  );

  const ICONS: Record<Tab, IconName> = { prices: 'tag', khata: 'notebook', settings: 'settings' };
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
    {#if role === 'owner'}
      <button
        type="button"
        class="item"
        class:active={active === 'settings'}
        aria-current={active === 'settings' ? 'page' : undefined}
        onclick={() => {
          onselect('settings');
        }}
      >
        <Icon name={ICONS.settings} size="nav" />
        <span class="label">{en.nav.settings}</span>
      </button>
    {/if}
  </nav>

  <button type="button" class="quick" onclick={onquick}>
    <Icon name="bolt" />
    <span class="label">{en.nav.quickEntry}</span>
    <kbd class="shown" aria-hidden="true">{en.nav.quickEntryKey}</kbd>
  </button>

  <div class="foot">
    <div class="sync" class:waiting={pendingUploads > 0 || cloud === 'failing' || refused > 0} role="status">
      <span class="dot" aria-hidden="true"></span>
      <div>
        <p class="strong">{strong}</p>
        <p class="hint">{hint}</p>
      </div>
    </div>
    {#if person}
      <div class="person">
        <span class="avatar" aria-hidden="true">{person.slice(0, 1).toUpperCase()}</span>
        <div class="grow">
          <p class="strong">{person}</p>
          <p class="hint">{en.shell.roles[role] ?? role}</p>
        </div>
        <button type="button" class="lock" title="{en.nav.signOut} ({en.nav.signOutKey})" aria-label="{en.nav.signOut} ({en.nav.signOutKey})" onclick={onsignout}>
          <Icon name="logout" />
        </button>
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
    gap: var(--space-6);
    width: var(--sidebar-width);
    height: 100vh;
    padding: var(--space-5) var(--space-3);
    border-right: var(--border-width) solid var(--border);
    background: var(--surface-sunken);
  }

  .sidebar > :global(.logo) {
    padding: 0 var(--space-2);
  }

  nav {
    display: grid;
    gap: 2px;
  }

  .item {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    height: var(--nav-item-height);
    padding: 0 var(--space-2);
    border: 0;
    border-radius: var(--radius-sm);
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
    background: var(--surface-hover);
    color: var(--text-primary);
  }

  .item.active {
    background: var(--primary);
    color: var(--text-on-brand);
    font-weight: var(--weight-strong);
  }

  .item.active kbd {
    color: var(--brand-200);
  }

  .label {
    flex: 1;
  }

  .quick {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    height: var(--nav-item-height);
    margin: 0 var(--space-1);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--text-primary);
    font-weight: var(--weight-medium);
    text-align: left;
    cursor: pointer;
  }

  .quick:hover {
    background: var(--surface-hover);
  }

  kbd.shown {
    visibility: visible;
  }

  .grow {
    flex: 1;
    min-width: 0;
  }

  .lock {
    display: grid;
    place-items: center;
    width: var(--target-min);
    height: var(--target-min);
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .lock:hover {
    background: var(--surface-hover);
    color: var(--text-primary);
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
    gap: var(--space-4);
    margin-top: auto;
    padding: 0 var(--space-2);
  }

  .sync {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
  }

  .dot {
    flex: none;
    width: var(--status-dot);
    height: var(--status-dot);
    border-radius: var(--radius-full);
    background: var(--success);
  }

  .waiting .dot {
    background: var(--info);
  }

  p {
    margin: 0;
  }

  .strong {
    font: var(--type-label);
    font-weight: var(--weight-medium);
    color: var(--text-primary);
  }

  .hint {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .person {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding-top: var(--space-4);
    border-top: var(--border-width) solid var(--border);
  }

  .avatar {
    display: grid;
    place-items: center;
    width: var(--avatar-size);
    height: var(--avatar-size);
    border-radius: var(--radius-full);
    background: var(--surface-selected);
    color: var(--text-secondary);
    font: var(--type-label);
    font-weight: var(--weight-strong);
  }
</style>
