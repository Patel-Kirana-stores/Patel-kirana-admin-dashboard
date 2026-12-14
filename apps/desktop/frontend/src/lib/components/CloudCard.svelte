<script lang="ts">
  import { connectCloud, disconnectCloud, type CloudView } from '../api/cloud';
  import { failureMessage } from '../api/errors';
  import { dialogs } from '../feedback/dialogs.svelte';
  import { toasts } from '../feedback/toasts.svelte';
  import { formatWhen } from '../format';
  import { en } from '../i18n/en';
  import { settingsText } from '../i18n/settings';
  import { shop } from '../stores/shop.svelte';
  import Button from './Button.svelte';
  import Card from './Card.svelte';
  import TextField from './TextField.svelte';

  // DESIGN.md §6.6: connect this laptop to the cloud copy (ADR 0010). The
  // status comes from the shop store, which polls Go.
  const t = settingsText.cloud;
  let url = $state('');
  let error = $state('');
  let busy = $state(false);

  function done(v: CloudView): void {
    shop.setCloud(v);
    url = '';
    error = '';
  }

  async function connect(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    if (!/^postgres(ql)?:\/\//.test(url.trim())) {
      error = t.urlInvalid;
      return;
    }
    busy = true;
    const r = await connectCloud(url);
    busy = false;
    if (!r.ok) {
      error = r.fields['url'] ? t.urlInvalid : failureMessage(r);
      return;
    }
    done(r.value);
    toasts.success(t.connected, t.connectedHint);
  }

  async function disconnect(): Promise<void> {
    const a = await dialogs.ask({ title: t.confirmTitle, body: t.confirmBody, confirm: t.disconnect, cancel: en.feedback.cancel, tone: 'danger' });
    if (!a.ok) return;
    const r = await disconnectCloud();
    if (!r.ok) {
      toasts.error(failureMessage(r));
      return;
    }
    done(r.value);
    toasts.success(t.disconnected);
  }
</script>

<Card heading={t.title}>
  <p class="muted">{t.hint}</p>
  <p class="state" class:ok={shop.cloud === 'ok'} class:bad={shop.cloud === 'failing'} role="status">
{shop.cloud === 'off' ? t.off : shop.cloud === 'ok' ? t.ok : t.failing}
  </p>
  {#if shop.cloud !== 'off'}
    <p class="muted">
      {shop.lastSync ? t.lastSync(formatWhen(shop.lastSync)) : t.never} · {t.pending(shop.pendingUploads)}
    </p>
    {#if shop.refused > 0}<p class="refused">{t.refused(shop.refused)}</p>{/if}
    <div><Button variant="ghost" onclick={() => void disconnect()}>{t.disconnect}</Button></div>
  {:else}
    <form onsubmit={(e) => void connect(e)}>
      <TextField label={t.url} type="password" bind:value={url} {error} hint={t.urlHint} placeholder="postgresql://…" />
      <div><Button type="submit" variant="primary" disabled={busy}>{busy ? t.connecting : t.connect}</Button></div>
    </form>
  {/if}
</Card>

<style>
  p {
    margin: 0;
  }

  .muted {
    color: var(--text-secondary);
  }

  form {
    display: grid;
    gap: var(--space-3);
  }

  .state {
    font-weight: 600;
  }

  .ok {
    color: var(--success);
  }

  .bad,
  .refused {
    color: var(--danger);
  }
</style>
