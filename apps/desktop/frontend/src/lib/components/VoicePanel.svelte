<script lang="ts">
  import { en } from '../i18n/en';
  import { MAX_SECONDS, voice } from '../stores/voice.svelte';
  import Button from './Button.svelte';
  import Icon from './Icon.svelte';
  import VoiceCheckDialog from './VoiceCheckDialog.svelte';

  // ADR 0011, 0012: a small bar at the bottom while the app listens or
  // thinks, with the seconds so far. While listening, Enter or F3
  // finishes and Esc cancels.
  const t = en.voice;

  function onkeydown(e: KeyboardEvent): void {
    if (voice.phase !== 'listening') return;
    if (e.key === 'Enter') {
      e.preventDefault();
      void voice.finish();
    } else if (e.key === 'Escape') {
      e.preventDefault();
      voice.cancel();
    }
  }
</script>

<svelte:window {onkeydown} />

{#if voice.phase !== 'idle'}
  <div class="bar" role="status" aria-live="polite">
    <span class="mic" class:on={voice.phase === 'listening'}><Icon name="mic" /></span>
    <div class="grow">
      <p class="strong">{voice.phase === 'listening' ? t.listening : t.thinking}</p>
      {#if voice.phase === 'listening'}
        <p class="hint">{t.listeningHint}</p>
        <p class="hint">{t.seconds(voice.seconds, MAX_SECONDS)}</p>
      {:else}
        <p class="hint">{t.thinkingWhere(voice.cloud, voice.seconds)}</p>
        <progress max={voice.expect} value={Math.min(voice.seconds, voice.expect * 0.95)}></progress>
      {/if}
    </div>
    {#if voice.phase === 'listening'}
      <Button variant="ghost" onclick={() => { voice.cancel(); }}>{t.cancel} <kbd>Esc</kbd></Button>
      <Button variant="primary" onclick={() => void voice.finish()}>{t.done} <kbd>F3</kbd></Button>
    {/if}
  </div>
{/if}

{#if voice.check}
  {#key voice.check}<VoiceCheckDialog list={voice.check} />{/key}
{/if}

<style>
  .bar {
    position: fixed;
    bottom: var(--space-6);
    left: 50%;
    z-index: 30;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    width: min(var(--counter-width), calc(100vw - 2 * var(--space-6)));
    padding: var(--space-3) var(--space-4);
    transform: translateX(-50%);
    border-radius: var(--radius-lg);
    background: var(--toast-bg);
    color: var(--text-on-brand);
  }

  p {
    margin: 0;
  }

  .grow {
    flex: 1;
  }

  .strong {
    font-weight: 600;
  }

  .hint {
    color: var(--toast-muted);
  }

  progress {
    width: 100%;
    height: var(--space-2);
    accent-color: var(--toast-action);
  }

  .mic {
    display: grid;
    place-items: center;
    width: var(--icon-button);
    height: var(--icon-button);
    border-radius: 50%;
  }

  .on {
    background: var(--danger);
    animation: pulse 1.2s ease-in-out infinite;
  }

  @keyframes pulse {
    50% {
      opacity: 0.55;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .on {
      animation: none;
    }
  }
</style>
