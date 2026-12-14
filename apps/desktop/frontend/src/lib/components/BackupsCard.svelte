<script lang="ts">
  import { backupNow, openBackupFolder, type BackupRow, type SettingsView } from '../api/settings';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { formatWhen } from '../format';
  import { en } from '../i18n/en';
  import { settingsText } from '../i18n/settings';
  import Button from './Button.svelte';
  import Card from './Card.svelte';

  interface Props {
    backups: BackupRow[];
    dir: string;
    onchange: (v: SettingsView) => void;
  }

  let { backups, dir, onchange }: Props = $props();
  const t = settingsText;
  let busy = $state(false);

  async function now(): Promise<void> {
    busy = true;
    const r = await backupNow();
    busy = false;
    if (!r.ok) {
      toasts.error(failureMessage(r));
      return;
    }
    onchange(r.value);
    toasts.success(t.toasts.backup, r.value.backups[0]?.name ?? '');
  }

  async function open(): Promise<void> {
    const r = await openBackupFolder();
    if (!r.ok) toasts.error(failureMessage(r));
  }
</script>

<Card heading={t.backups}>
  <p class="intro">{t.backupsHint}</p>
  <p class="dir" title={dir}>{dir}</p>
  {#if backups.length === 0}
    <p class="muted">{t.noBackups}</p>
  {:else}
    <p class="last">{t.lastBackup(formatWhen(backups[0]?.at ?? ''))}</p>
    <ul>
      {#each backups.slice(0, 5) as b (b.name)}
        <li><span>{b.name}</span><span class="muted">{formatWhen(b.at)} · {b.size}</span></li>
      {/each}
    </ul>
  {/if}
  <div class="buttons">
    <Button icon="download" disabled={busy} onclick={() => void now()}>{busy ? en.feedback.working : t.backupNow}</Button>
    <Button variant="ghost" onclick={() => void open()}>{t.openFolder}</Button>
  </div>
</Card>

<style>
  .intro,
  .last {
    margin: 0;
    color: var(--text-secondary);
  }

  .dir {
    margin: 0;
    overflow: hidden;
    font: var(--type-label);
    color: var(--text-muted);
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    justify-content: space-between;
    gap: var(--space-3);
    padding: var(--space-2) 0;
    border-bottom: var(--border-width) solid var(--border);
    font: var(--type-label);
  }

  .muted {
    margin: 0;
    color: var(--text-muted);
  }

  .buttons {
    display: flex;
    gap: var(--space-2);
  }
</style>
