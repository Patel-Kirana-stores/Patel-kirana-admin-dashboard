<script lang="ts">
  import { auditLog, type AuditRow } from '../api/access';
  import { formatWhen } from '../format';
  import { settingsText } from '../i18n/settings';
  import Card from './Card.svelte';

  const t = settingsText;
  let rows = $state<AuditRow[]>([]);

  $effect(() => {
    void auditLog().then((r) => {
      if (r.ok) rows = r.value;
    });
  });
</script>

<Card heading={t.activity}>
  <p class="intro">{t.activityHint}</p>
  {#if rows.length === 0}
    <p class="muted">{t.noActivity}</p>
  {:else}
    <ol>
      {#each rows.slice(0, 30) as a, i (i)}
        <li class:alarm={a.event === 'sign_in_failed' || a.event === 'sign_in_locked'}>
          <span class="when">{formatWhen(a.at)}</span>
          <span class="what">{t.events[a.event] ?? a.event}</span>
          <span class="who">{a.who || '—'}</span>
        </li>
      {/each}
    </ol>
  {/if}
</Card>

<style>
  .intro {
    margin: 0;
    color: var(--text-secondary);
  }

  ol {
    max-height: 360px;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }

  li {
    display: grid;
    grid-template-columns: 110px minmax(0, 1fr) 140px;
    gap: var(--space-3);
    padding: var(--space-2) 0;
    border-bottom: var(--border-width) solid var(--border);
    font: var(--type-label);
  }

  .when,
  .who,
  .muted {
    color: var(--text-muted);
  }

  .muted {
    margin: 0;
  }

  .alarm .what {
    color: var(--danger);
    font-weight: var(--weight-medium);
  }
</style>
