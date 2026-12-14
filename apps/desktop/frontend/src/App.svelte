<script lang="ts">
  import { onMount } from 'svelte';
  import ConfirmDialog from './lib/components/ConfirmDialog.svelte';
  import ErrorBanner from './lib/components/ErrorBanner.svelte';
  import Sidebar from './lib/components/Sidebar.svelte';
  import Toaster from './lib/components/Toaster.svelte';
  import { dialogs } from './lib/feedback/dialogs.svelte';
  import { en } from './lib/i18n/en';
  import { isTextField, shortcutFor, wantsNativeUndo, type Tab } from './lib/keyboard';
  import Prices from './lib/screens/Prices.svelte';
  import SignIn from './lib/screens/SignIn.svelte';
  import { me } from './lib/stores/me.svelte';
  import { nav } from './lib/stores/nav.svelte';
  import { session } from './lib/stores/session.svelte';
  import { shop } from './lib/stores/shop.svelte';
  import { whatsapp } from './lib/stores/whatsapp.svelte';

  let quickOpen = $state(false);

  // Off the first view, so loaded on demand (AGENTS.md §6.3).
  const loadSetup = () => import('./lib/screens/Setup.svelte');
  const loadKhata = () => import('./lib/screens/Khata.svelte');
  const loadSettings = () => import('./lib/screens/Settings.svelte');
  const loadQuick = () => import('./lib/components/QuickEntryDialog.svelte');
  const loadWhatsApp = () => import('./lib/components/WhatsAppDialog.svelte');
  const loadDue = () => import('./lib/components/DueDialog.svelte');
  const loadKhataStore = () => import('./lib/stores/khata.svelte');
  const loadVoice = () => import('./lib/stores/voice.svelte');
  const loadVoicePanel = () => import('./lib/components/VoicePanel.svelte');
  const loadKeyDialog = () => import('./lib/components/RecoveryKeyDialog.svelte');
  const loadMakeKey = () => import('./lib/components/MakeKeyDialog.svelte');
  // A login without a recovery key is asked once per sign-in to make one.
  let keyLater = $state(false);
  // Voice entry loads on first use, so it costs nothing at start.
  let voiceUsed = $state(false);
  let voiceSeen = nav.voiceRequest;
  $effect(() => {
    const n = nav.voiceRequest;
    if (n === voiceSeen) return;
    voiceSeen = n;
    voiceUsed = true;
    void loadVoice().then((m) => m.voice.toggle());
  });

  // The wake phrase "PKS" (ADR 0013) listens only while someone is signed in.
  let voiceArmed = false;
  $effect(() => {
    if (session.status !== 'signedIn') {
      if (voiceArmed) void loadVoice().then((m) => m.voice.disarm());
      voiceArmed = false;
      return;
    }
    voiceArmed = true;
    voiceUsed = true;
    void loadVoice().then((m) => m.voice.arm());
  });

  onMount(() => {
    void session.load();
  });

  $effect(() => {
    if (session.status !== 'signedIn') {
      quickOpen = false;
      return;
    }
    void shop.load();
    // Uploads happen in Go in the background; keep the badge current.
    const timer = setInterval(() => void shop.load(), 5000);
    return () => { clearInterval(timer); };
  });

  function select(tab: Tab): void {
    nav.show(tab);
  }

  function onkeydown(e: KeyboardEvent): void {
    if (session.status !== 'signedIn' || dialogs.current) return;
    const s = shortcutFor({
      key: e.key,
      altKey: e.altKey,
      ctrlKey: e.ctrlKey,
      metaKey: e.metaKey,
      shiftKey: e.shiftKey,
      inTextField: isTextField(document.activeElement),
      nativeUndo: wantsNativeUndo(document.activeElement),
    });
    if (!s) return;
    // An open dialog (a review, a form, quick entry) owns the keyboard;
    // only Ctrl+L still signs out.
    if (s.kind !== 'lock' && document.querySelector('dialog[open]')) return;
    e.preventDefault();
    if (s.kind === 'switchTab') nav.show(s.tab);
    else if (s.kind === 'quickEntry') quickOpen = true;
    else if (s.kind === 'voice') nav.voice();
    else if (s.kind === 'lock') void session.signOut();
    else if (s.kind === 'newCustomer') nav.newCustomer();
    else if (s.kind === 'undoEntry') void loadKhataStore().then((m) => m.khata.undoLast());
    else nav.focusSearch();
  }
</script>

<svelte:window {onkeydown} />

{#if session.status === 'setup'}
  {#await loadSetup() then m}<m.default />{/await}
{:else if session.status === 'signedOut'}
  <SignIn />
{:else if session.status === 'signedIn'}
  <div class="app">
    <Sidebar
      active={nav.tab}
      onselect={select}
      pendingUploads={shop.pendingUploads}
      cloud={shop.cloud}
      refused={shop.refused}
      person={me.name}
      role={me.role}
      onquick={() => { quickOpen = true; }}
      onsignout={() => void session.signOut()}
    />
    <div class="main">
      {#if shop.failure}<ErrorBanner message={en.errors[shop.failure]} />{/if}
      <main>
        {#if nav.tab === 'prices'}
          <Prices />
        {:else if nav.tab === 'khata'}
          {#await loadKhata() then m}<m.default />{/await}
        {:else}
          {#await loadSettings() then m}<m.default />{/await}
        {/if}
      </main>
    </div>
  </div>
  {#if quickOpen}
    {#await loadQuick() then m}<m.default onclose={() => { quickOpen = false; }} />{/await}
  {/if}
  {#if whatsapp.dueOpen}
    {#await loadDue() then m}<m.default onclose={() => { whatsapp.dueOpen = false; }} />{/await}
  {/if}
  {#if session.newKey}
    {#await loadKeyDialog() then m}<m.default code={session.newKey} onclose={() => { session.keyShown(); }} />{/await}
  {:else if !session.hasRecoveryKey && !keyLater}
    {#await loadMakeKey() then m}
      <m.default nudge onclose={() => { keyLater = true; }} onmade={(k: string) => { session.keyMade(k); }} />
    {/await}
  {/if}
  {#if voiceUsed}
    {#await loadVoicePanel() then m}<m.default />{/await}
  {/if}
  {#if whatsapp.target}
    {#key whatsapp.target}
      {#await loadWhatsApp() then m}
        <m.default target={whatsapp.target} onclose={() => { whatsapp.close(); }} onopened={() => { whatsapp.opened(); }} />
      {/await}
    {/key}
  {/if}
{:else if session.failure}
  <ErrorBanner message={en.errors[session.failure]} />
{/if}

{#if dialogs.current}
  {#key dialogs.current.id}<ConfirmDialog req={dialogs.current} />{/key}
{/if}
<Toaster />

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
