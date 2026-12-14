<script lang="ts">
  import { failureMessage } from '../api/errors';
  import { checkForUpdate, restartToUpdate, updateState, type UpdateView } from '../api/updates';
  import { toasts } from '../feedback/toasts.svelte';
  import { formatWhen } from '../format';
  import { settingsText } from '../i18n/settings';
  import Button from './Button.svelte';
  import Card from './Card.svelte';

  // ADR 0016: the app's version, and a downloaded update waiting to start.
  const t = settingsText.updates;
  let view = $state<UpdateView | null>(null);
  let busy = $state(false);

  $effect(() => {
    void updateState().then((r) => {
      if (r.ok) view = r.value;
    });
  });

  async function check(): Promise<void> {
    busy = true;
    const r = await checkForUpdate();
    busy = false;
    if (r.ok) view = r.value;
    else toasts.error(failureMessage(r));
  }

  async function restart(): Promise<void> {
    const r = await restartToUpdate();
    if (!r.ok) toasts.error(failureMessage(r));
  }

  function status(v: UpdateView): string {
    if (!v.enabled) return t.off;
    if (v.ready) return t.ready(v.latest);
    if (v.failed) return t.failed;
    return v.checked ? `${t.upToDate} ${t.checked(formatWhen(v.checked))}` : t.never;
  }
</script>

{#if view}
  <Card heading={t.title}>
    <div class="stack">
      <p>{t.version(view.current)}</p>
      <p role="status">{status(view)}</p>
      {#if view.ready && view.notes}<p>{view.notes}</p>{/if}
      {#if view.enabled}
        <div class="actions">
          {#if view.ready}<Button variant="primary" onclick={() => void restart()}>{t.restart}</Button>{/if}
          <Button variant="ghost" disabled={busy || view.checking} onclick={() => void check()}>{busy || view.checking ? t.checking : t.check}</Button>
        </div>
      {/if}
    </div>
  </Card>
{/if}
