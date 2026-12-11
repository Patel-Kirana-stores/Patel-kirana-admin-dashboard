<script lang="ts">
  import { en } from '../i18n/en';
  import { TABS, type Tab } from '../keyboard';

  interface Props {
    active: Tab;
    onselect: (tab: Tab) => void;
  }

  let { active, onselect }: Props = $props();
</script>

<header class="topbar">
  <span class="wordmark">{en.brand}</span>
  <nav aria-label={en.nav.label}>
    {#each TABS as tab (tab)}
      <button
        type="button"
        class="tab"
        class:active={tab === active}
        aria-current={tab === active ? 'page' : undefined}
        onclick={() => {
          onselect(tab);
        }}
      >
        {en.nav[tab]}
      </button>
    {/each}
  </nav>
  <div class="end"></div>
</header>

<style>
  .topbar {
    display: flex;
    align-items: center;
    gap: var(--space-7);
    height: var(--topbar-height);
    padding: 0 var(--space-6);
    background: var(--brand-900);
    color: var(--text-on-brand);
    flex: none;
  }

  .wordmark {
    font: var(--type-title);
    white-space: nowrap;
  }

  nav {
    display: flex;
    gap: var(--space-2);
    height: 100%;
  }

  .tab {
    display: flex;
    align-items: center;
    height: 100%;
    padding: 0 var(--space-3);
    border: 0;
    border-bottom: var(--tab-underline) solid transparent;
    background: none;
    color: var(--text-on-brand-inactive);
    cursor: pointer;
    transition: color var(--motion-fast) var(--ease-out);
  }

  .tab:hover,
  .tab.active {
    color: var(--text-on-brand);
  }

  .tab.active {
    border-bottom-color: var(--text-on-brand);
  }

  .tab:focus-visible {
    box-shadow: inset 0 0 0 2px var(--text-on-brand);
  }

  .end {
    margin-left: auto;
  }
</style>
