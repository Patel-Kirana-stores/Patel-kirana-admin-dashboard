<script lang="ts">
  import { onMount } from 'svelte';
  import ErrorBanner from './lib/components/ErrorBanner.svelte';
  import Sidebar from './lib/components/Sidebar.svelte';
  import { en } from './lib/i18n/en';
  import { isTextField, shortcutFor, type Tab } from './lib/keyboard';
  import Khata from './lib/screens/Khata.svelte';
  import Prices from './lib/screens/Prices.svelte';
  import { me } from './lib/stores/me.svelte';
  import { nav } from './lib/stores/nav.svelte';
  import { shop } from './lib/stores/shop.svelte';

  onMount(() => {
    void shop.load();
    void me.load();
  });

  function select(tab: Tab): void {
    nav.show(tab);
  }

  function onkeydown(e: KeyboardEvent): void {
    const s = shortcutFor({
      key: e.key,
      altKey: e.altKey,
      ctrlKey: e.ctrlKey,
      metaKey: e.metaKey,
      shiftKey: e.shiftKey,
      inTextField: isTextField(document.activeElement),
    });
    if (!s) return;
    e.preventDefault();
    if (s.kind === 'switchTab') {
      nav.show(s.tab);
    } else {
      nav.focusSearch();
    }
  }
</script>

<svelte:window {onkeydown} />

<div class="app">
  <Sidebar active={nav.tab} onselect={select} pendingUploads={shop.pendingUploads} person={me.name} role={me.role} />
  <div class="main">
    {#if shop.failure}<ErrorBanner message={en.errors[shop.failure]} />{/if}
    <main>
      {#if nav.tab === 'prices'}
        <Prices />
      {:else}
        <Khata />
      {/if}
    </main>
  </div>
</div>

<style>
  .app {
    display: grid;
    grid-template-columns: var(--sidebar-width) minmax(0, 1fr);
    min-height: 100vh;
  }

  .main {
    min-width: 0;
  }

  main {
    width: 100%;
    max-width: var(--content-max);
    margin: 0 auto;
    padding: var(--space-7) var(--space-8);
  }
</style>
