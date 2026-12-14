<script lang="ts">
  import { en } from '../i18n/en';
  import { toasts } from '../feedback/toasts.svelte';
  import Icon from './Icon.svelte';
</script>

<!-- Two live regions: errors interrupt (alert), the rest wait (status). -->
<div class="toaster" aria-label={en.feedback.notifications}>
  {#each toasts.items as t (t.id)}
    <div class="toast {t.tone}" role={t.tone === 'error' ? 'alert' : 'status'}>
      <span class="mark"><Icon name={t.tone} /></span>
      <div class="text">
        <p class="main">{t.text}</p>
        {#if t.detail}<p class="detail">{t.detail}</p>{/if}
        {#if t.second}
          <!-- Two buttons go under the text, so the message keeps its width. -->
          <div class="actions">
            {#if t.action}
              <button type="button" class="action" onclick={() => { toasts.act(t.id); }}>{t.action.label}</button>
            {/if}
            <button type="button" class="action" onclick={() => { toasts.act(t.id, true); }}>{t.second.label}</button>
          </div>
        {/if}
      </div>
      {#if t.action && !t.second}
        <button type="button" class="action" onclick={() => { toasts.act(t.id); }}>{t.action.label}</button>
      {/if}
      <button type="button" class="close" aria-label={en.feedback.dismiss} onclick={() => { toasts.dismiss(t.id); }}>
        <Icon name="x" />
      </button>
    </div>
  {/each}
</div>

<style>
  .toaster {
    position: fixed;
    right: var(--space-6);
    bottom: var(--space-6);
    z-index: 3;
    display: grid;
    gap: var(--space-2);
    width: var(--toast-width);
  }

  .toast {
    display: flex;
    align-items: flex-start;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-3) var(--space-3) var(--space-4);
    border-radius: var(--radius);
    background: var(--toast-bg);
    color: var(--text-on-brand);
    box-shadow: var(--shadow-dialog);
    animation: rise var(--motion) var(--ease-out);
  }

  @keyframes rise {
    from {
      opacity: 0;
      transform: translateY(var(--space-2));
    }
  }

  .mark {
    display: inline-flex;
    padding-top: 2px;
  }

  .success .mark {
    color: var(--toast-success);
  }

  .error .mark {
    color: var(--toast-error);
  }

  .warning .mark {
    color: var(--toast-warning);
  }

  .info .mark {
    color: var(--toast-info);
  }

  .text {
    flex: 1;
    min-width: 0;
  }

  p {
    margin: 0;
  }

  .main {
    font-weight: var(--weight-medium);
  }

  .detail {
    font: var(--type-label);
    color: var(--toast-muted);
  }

  button {
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: inherit;
    cursor: pointer;
  }

  .action {
    padding: var(--space-1) var(--space-2);
    font-weight: var(--weight-strong);
    color: var(--toast-action);
    white-space: nowrap;
  }

  .actions {
    display: flex;
    gap: var(--space-2);
    margin: var(--space-2) 0 0 calc(-1 * var(--space-2));
  }

  .close {
    display: inline-flex;
    padding: var(--space-1);
    color: var(--toast-muted);
  }

  button:hover {
    background: var(--toast-hover);
  }
</style>
