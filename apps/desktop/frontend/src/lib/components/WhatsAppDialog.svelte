<script lang="ts">
  // The message the customer will get, as Go wrote it, in English or
  // Marathi. "Open WhatsApp" opens the owner's own WhatsApp with it typed
  // in; nothing is sent until they press Send there.
  import { onMount } from 'svelte';
  import { open, preview, type MessageLang, type MessageTarget, type MessageView } from '../api/messages';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { formatPhone } from '../format';
  import { en } from '../i18n/en';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';

  interface Props {
    target: MessageTarget;
    onclose: () => void;
    onopened: () => void;
  }

  let { target, onclose, onopened }: Props = $props();
  const t = en.whatsapp;

  let view = $state<MessageView | null>(null);
  let failed = $state('');
  let busy = $state(false);
  let asked = 0;

  async function show(lang: MessageLang | ''): Promise<void> {
    const n = ++asked;
    const r = await preview(target, lang);
    if (n !== asked) return; // an older answer
    if (r.ok) {
      view = r.value;
      failed = '';
    } else {
      failed = failureMessage(r);
    }
  }

  onMount(() => {
    void show('');
  });

  async function send(): Promise<void> {
    if (!view?.canOpen || busy) return;
    busy = true;
    const r = await open(target, view.lang as MessageLang);
    busy = false;
    if (!r.ok) {
      failed = failureMessage(r);
      return;
    }
    toasts.show({ tone: 'success', text: t.opened(r.value.customer), detail: t.openedHint });
    onopened();
    onclose();
  }

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Enter' && !e.shiftKey && !(e.target instanceof HTMLButtonElement)) {
      e.preventDefault();
      void send();
    }
  }
</script>

<Dialog title={t.title} size="small" {onclose} {onkeydown}>
  {#if failed}<p class="failed" role="alert">{failed}</p>{/if}
  {#if view}
    <div class="meta">
      <p class="to">
        <span class="label">{t.to}</span>
        <strong>{view.customer}</strong>
        {#if view.phone}<span class="phone">{formatPhone(view.phone)}</span>{/if}
        <span class="kind">{t.kinds[view.kind] ?? view.kind}</span>
      </p>
      <div class="langs" role="radiogroup" aria-label={t.language}>
        {#each [['en', t.english], ['mr', t.marathi]] as [code, label] (code)}
          <button
            type="button"
            role="radio"
            aria-checked={view.lang === code}
            class:on={view.lang === code}
            onclick={() => void show(code as MessageLang)}
          >{label}</button>
        {/each}
      </div>
    </div>
    <p class="bubble" lang={view.lang} data-testid="whatsapp-text">{view.text}</p>
    {#if view.canOpen}
      <p class="how">{t.how}</p>
    {:else}
      <p class="how warn" role="note">{t.noPhone}</p>
    {/if}
    <div class="actions">
      <Button variant="ghost" onclick={onclose}>{t.cancel}</Button>
      <Button variant="primary" icon="message" disabled={!view.canOpen || busy} onclick={() => void send()}>{t.open}</Button>
    </div>
  {:else if !failed}
    <p class="how">{t.loading}</p>
  {/if}
</Dialog>

<style>
  .meta {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
  }

  .to {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-2);
    margin: 0;
  }

  .label,
  .phone,
  .kind {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .kind::before {
    content: '· ';
  }

  .langs {
    display: inline-flex;
    padding: 2px;
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
  }

  .langs button {
    padding: var(--space-1) var(--space-3);
    border: 0;
    border-radius: calc(var(--radius) - 2px);
    background: none;
    color: var(--text-secondary);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    cursor: pointer;
  }

  .langs button.on {
    background: var(--primary);
    color: var(--text-on-brand);
  }

  .langs button:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .bubble {
    margin: var(--space-4) 0 0;
    padding: var(--space-3) var(--space-4);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface-sunken);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    max-height: 40vh;
    overflow-y: auto;
  }

  .how {
    margin: var(--space-3) 0 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .warn {
    color: var(--warning);
  }

  .failed {
    margin: 0 0 var(--space-3);
    color: var(--danger);
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-5);
  }
</style>
