<script lang="ts">
  import { failureMessage } from '../api/errors';
  import { cloudShops, restartApp, runRestore, type CloudShop, type RestoreResult } from '../api/restore';
  import { formatWhen } from '../format';
  import { restoreText as t } from '../i18n/restore';
  import Button from './Button.svelte';
  import TextField from './TextField.svelte';

  // First run on a new laptop: bring the shop back from the cloud copy
  // (ADR 0015). Go checks everything; this only walks the owner through.
  interface Props {
    onback: () => void;
  }

  let { onback }: Props = $props();
  let url = $state('');
  let shops = $state<CloudShop[]>([]);
  let chosen = $state('');
  let result = $state<RestoreResult | null>(null);
  let error = $state('');
  let busy = $state(false);

  async function find(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    if (!/^postgres(ql)?:\/\//.test(url.trim())) {
      error = t.urlInvalid;
      return;
    }
    busy = true;
    const r = await cloudShops(url);
    busy = false;
    if (!r.ok) {
      error = r.fields['url'] ? t.urlInvalid : failureMessage(r);
      return;
    }
    error = '';
    shops = r.value;
    chosen = shops[0]?.id ?? '';
  }

  async function restore(): Promise<void> {
    if (busy || !chosen) return;
    busy = true;
    const r = await runRestore(url, chosen);
    busy = false;
    if (!r.ok) {
      error = failureMessage(r);
      return;
    }
    error = '';
    result = r.value;
  }

  async function restart(): Promise<void> {
    const r = await restartApp();
    if (!r.ok) error = failureMessage(r);
  }
</script>

<div class="form stack">
  <div class="head">
    <h1>{result ? t.doneTitle : t.title}</h1>
    {#if !result}<p>{t.intro}</p>{/if}
  </div>
  {#if result}
    <p>{t.done(result.customers, result.entries, result.products)}</p>
    <p><strong>{t.balance(result.balance)}</strong></p>
    <p>{t.restartHint}</p>
    {#if error}<p class="problem" role="alert">{error}</p>{/if}
    <Button variant="primary" onclick={() => void restart()}>{t.restart}</Button>
  {:else if shops.length > 0}
    <fieldset class="stack">
      <legend class="visually-hidden">{t.pick}</legend>
      {#each shops as s (s.id)}
        <label>
          <input type="radio" name="shop" value={s.id} bind:group={chosen} disabled={busy} />
          <strong>{s.name}</strong><br />
          {t.shopLine(s.customers, s.entries)} · {s.lastEntry ? t.lastEntry(formatWhen(s.lastEntry)) : t.noEntries}
        </label>
      {/each}
    </fieldset>
    {#if busy}<p role="status">{t.restoring}</p>{/if}
    {#if error}<p class="problem" role="alert">{error}</p>{/if}
    <Button variant="primary" icon="download" disabled={busy || !chosen} onclick={() => void restore()}>{t.restore}</Button>
    <Button variant="ghost" icon="arrowLeft" disabled={busy} onclick={() => { shops = []; error = ''; }}>{t.back}</Button>
  {:else}
    <form class="stack" onsubmit={(e) => void find(e)}>
      <TextField label={t.url} type="password" bind:value={url} {error} hint={t.urlHint} placeholder="postgresql://…" autofocus />
      <Button type="submit" variant="primary" disabled={busy}>{busy ? t.finding : t.find}</Button>
      <Button variant="ghost" icon="arrowLeft" onclick={onback}>{t.back}</Button>
    </form>
  {/if}
</div>
