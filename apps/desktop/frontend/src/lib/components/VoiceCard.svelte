<script lang="ts">
  import { onMount } from 'svelte';
  import { failureMessage } from '../api/errors';
  import { connectVoice, disconnectVoice, voiceStatus, type VoiceStatus } from '../api/voice';
  import { dialogs } from '../feedback/dialogs.svelte';
  import { toasts } from '../feedback/toasts.svelte';
  import { en } from '../i18n/en';
  import { voice } from '../stores/voice.svelte';
  import Button from './Button.svelte';
  import Card from './Card.svelte';
  import TextField from './TextField.svelte';

  // ADR 0012: connect Cloudflare for fast voice entry. The token goes to Go
  // and into Windows Credential Manager; this screen never shows it again.
  const t = en.voice.settings;
  let st = $state<VoiceStatus | null>(null);
  let account = $state('');
  let token = $state('');
  let errors = $state({ account: '', token: '', form: '' });
  let busy = $state(false);
  let wake = $state(voice.wanted);

  async function setWake(on: boolean): Promise<void> {
    wake = on;
    await voice.setWanted(on);
  }

  onMount(() => {
    void voiceStatus().then((r) => {
      if (r.ok) st = r.value;
    });
  });

  async function connect(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    errors = {
      account: /^[0-9a-fA-F]{32}$/.test(account.trim()) ? '' : t.accountInvalid,
      token: token.trim().length >= 20 ? '' : t.tokenInvalid,
      form: '',
    };
    if (errors.account || errors.token) return;
    busy = true;
    const r = await connectVoice(account, token);
    busy = false;
    if (!r.ok) {
      errors = { account: r.fields['account'] ? t.accountInvalid : '', token: r.fields['token'] ? t.tokenInvalid : '', form: '' };
      if (!errors.account && !errors.token) errors.form = failureMessage(r);
      return;
    }
    st = r.value;
    account = '';
    token = '';
    toasts.success(t.connected, t.connectedHint);
  }

  async function disconnect(): Promise<void> {
    const a = await dialogs.ask({ title: t.confirmTitle, body: t.confirmBody, confirm: t.disconnect, cancel: en.feedback.cancel, tone: 'danger' });
    if (!a.ok) return;
    const r = await disconnectVoice();
    if (!r.ok) {
      toasts.error(failureMessage(r));
      return;
    }
    st = r.value;
    toasts.success(t.disconnected);
  }
</script>

<Card heading={t.title}>
  <div class="muted">{t.hint}</div>
  {#if st}
    <strong class:ok={st.cloud} role="status">{st.cloud ? t.cloudOn(st.account) : t.cloudOff}</strong>
    <div class="muted">{st.laptop ? t.laptopOn : t.laptopOff}</div>
    {#if st.ready}
      <label class="check">
        <input type="checkbox" checked={wake} onchange={(e) => void setWake(e.currentTarget.checked)} />
        <span><strong>{t.wake}</strong><br /><span class="muted">{t.wakeHint}</span></span>
      </label>
    {/if}
    {#if st.cloud}
      <div><Button variant="ghost" onclick={() => void disconnect()}>{t.disconnect}</Button></div>
    {:else}
      <form onsubmit={(e) => void connect(e)}>
        <TextField label={t.account} bind:value={account} error={errors.account} hint={t.accountHint} maxlength={64} />
        <TextField label={t.token} type="password" bind:value={token} error={errors.token} hint={t.tokenHint} maxlength={256} />
        {#if errors.form}<div class="bad" role="alert">{errors.form}</div>{/if}
        <div><Button type="submit" variant="primary" disabled={busy}>{busy ? t.connecting : t.connect}</Button></div>
      </form>
    {/if}
  {/if}
</Card>

<style>
  .muted {
    color: var(--text-secondary);
  }

  .check {
    display: flex;
    gap: var(--space-3);
    align-items: flex-start;
  }

  form {
    display: grid;
    gap: var(--space-3);
  }

  .ok {
    color: var(--success);
  }

  .bad {
    color: var(--danger);
  }
</style>
