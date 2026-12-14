<script lang="ts">
  import { getSettings, type SettingsView } from '../api/settings';
  import { failureMessage } from '../api/errors';
  import AccountCard from '../components/AccountCard.svelte';
  import AuditCard from '../components/AuditCard.svelte';
  import BackupsCard from '../components/BackupsCard.svelte';
  import CloudCard from '../components/CloudCard.svelte';
  import UpdatesCard from '../components/UpdatesCard.svelte';
  import VoiceCard from '../components/VoiceCard.svelte';
  import PageHeader from '../components/PageHeader.svelte';
  import { toasts } from '../feedback/toasts.svelte';
  import { settingsText } from '../i18n/settings';

  // DESIGN.md §6.6: the owner's login, backups and the security log.
  let view = $state<SettingsView | null>(null);
  /** bumped after a login change, so the security log reloads */
  let logVersion = $state(0);

  $effect(() => {
    void getSettings().then((r) => {
      if (r.ok) view = r.value;
      else toasts.error(failureMessage(r));
    });
  });
</script>

<div class="page">
  <PageHeader title={settingsText.title} subtitle={settingsText.subtitle} />
  <div class="grid">
    <AccountCard onchange={() => { logVersion += 1; }} />
    <div class="side">
      <CloudCard />
      <VoiceCard />
      {#if view}
        <BackupsCard backups={view.backups} dir={view.backupDir} onchange={(v: SettingsView) => { view = v; }} />
      {/if}
      <UpdatesCard />
    </div>
    <div class="full">{#key logVersion}<AuditCard />{/key}</div>
  </div>
</div>

<style>
  .page {
    display: grid;
    gap: var(--space-6);
  }

  .grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: var(--space-6);
    align-items: start;
  }

  .side {
    display: grid;
    gap: var(--space-6);
  }

  /* the security log reads as a table: give it the whole width */
  .full {
    grid-column: 1 / -1;
  }
</style>
