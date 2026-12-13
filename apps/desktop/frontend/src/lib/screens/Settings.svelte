<script lang="ts">
  import { getSettings, type SettingsView } from '../api/settings';
  import { failureMessage } from '../api/errors';
  import AccountCard from '../components/AccountCard.svelte';
  import AuditCard from '../components/AuditCard.svelte';
  import BackupsCard from '../components/BackupsCard.svelte';
  import PageHeader from '../components/PageHeader.svelte';
  import { toasts } from '../feedback/toasts.svelte';
  import { en } from '../i18n/en';

  // DESIGN.md §6.6: the owner's login, backups and the security log.
  let view = $state<SettingsView | null>(null);

  $effect(() => {
    void getSettings().then((r) => {
      if (r.ok) view = r.value;
      else toasts.error(failureMessage(r));
    });
  });
</script>

<div class="page">
  <PageHeader title={en.settings.title} subtitle={en.settings.subtitle} />
  <div class="grid">
    <AccountCard />
    <div class="side">
      {#if view}
        <BackupsCard backups={view.backups} dir={view.backupDir} onchange={(v: SettingsView) => { view = v; }} />
      {/if}
    </div>
    <AuditCard />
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
</style>
