<script lang="ts">
  import { onMount } from 'svelte';
  import { appInfo } from './lib/api/app';
  import ErrorBanner from './lib/components/ErrorBanner.svelte';
  import TopBar from './lib/components/TopBar.svelte';
  import { en, type ErrorCode } from './lib/i18n/en';
  import { isTextField, shortcutFor, type Tab } from './lib/keyboard';
  import Khata from './lib/screens/Khata.svelte';
  import Prices from './lib/screens/Prices.svelte';
  import { me } from './lib/stores/me.svelte';
  import { nav } from './lib/stores/nav.svelte';

  let failure = $state<ErrorCode | null>(null);

  onMount(() => {
    void appInfo().then((r) => {
      failure = r.ok ? null : r.code;
    });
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
  <TopBar active={nav.tab} onselect={select} />
  {#if failure}<ErrorBanner message={en.errors[failure]} />{/if}
  <main>
    {#if nav.tab === 'prices'}
      <Prices />
    {:else}
      <Khata />
    {/if}
  </main>
</div>

<style>
  .app {
    display: flex;
    flex-direction: column;
    min-height: 100vh;
  }

  main {
    width: 100%;
    max-width: var(--content-max);
    margin: 0 auto;
    padding: var(--space-6);
  }
</style>
