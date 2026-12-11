<script lang="ts">
  import { getSettings, type SettingsView } from '../api/settings';
  import { failureMessage } from '../api/errors';
  import AuditCard from '../components/AuditCard.svelte';
  import BackupsCard from '../components/BackupsCard.svelte';
  import PageHeader from '../components/PageHeader.svelte';
  import PeopleCard from '../components/PeopleCard.svelte';
  import SecurityCard from '../components/SecurityCard.svelte';
  import { toasts } from '../feedback/toasts.svelte';
  import { en } from '../i18n/en';

  // DESIGN.md §6.6, owner only (Go refuses helpers anyway).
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
    <PeopleCard />
    <div class="side">
      {#if view}
        <SecurityCard autoLock={view.autoLock} staleDays={view.staleDays} />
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
