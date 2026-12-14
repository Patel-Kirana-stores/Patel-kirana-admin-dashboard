<script lang="ts">
  import type { Snippet } from 'svelte';
  import { onMount } from 'svelte';
  import { en } from '../i18n/en';
  import Icon from './Icon.svelte';

  interface Props {
    title: string;
    /** small: confirmations and alerts; large (default): forms and tables */
    size?: 'small' | 'large';
    onclose: () => void;
    /** keys the whole dialog answers, e.g. Enter to save in a review */
    onkeydown?: (e: KeyboardEvent) => void;
    children: Snippet;
  }

  let { title, size = 'large', onclose, onkeydown, children }: Props = $props();

  let dialog: HTMLDialogElement | undefined = $state();
  const id = $props.id();

  // A native modal <dialog> traps focus, closes on Esc and returns focus
  // to where it was (DESIGN.md §7, §10).
  onMount(() => {
    dialog?.showModal();
  });
</script>

<dialog bind:this={dialog} class={size} aria-labelledby={id} {onclose} {onkeydown}>
  <header>
    <h2 {id}>{title}</h2>
    <!-- Esc closes too, but not everyone knows that: always show a way out. -->
    <button type="button" class="close" title={en.feedback.closeDialog} onclick={() => dialog?.close()}>
      <Icon name="x" label={en.feedback.closeDialog} />
    </button>
  </header>
  {@render children()}
</dialog>

<style>
  dialog {
    width: min(var(--dialog-width), calc(100vw - 2 * var(--space-7)));
    max-height: calc(100vh - 2 * var(--space-7));
    padding: var(--space-6);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface);
    box-shadow: var(--shadow-dialog);
    color: var(--text-primary);
  }

  dialog.small {
    width: min(var(--dialog-width-small), calc(100vw - 2 * var(--space-7)));
  }

  dialog::backdrop {
    background: var(--backdrop);
  }

  header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: var(--space-3);
    margin: 0 0 var(--space-4);
  }

  h2 {
    margin: 0;
    font: var(--type-title);
  }

  .close {
    display: inline-grid;
    flex: none;
    place-items: center;
    width: var(--control-height);
    height: var(--control-height);
    margin: calc(-1 * var(--space-1)) calc(-1 * var(--space-2)) 0 0;
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    cursor: pointer;
  }

  .close:hover {
    background: var(--surface-hover);
    color: var(--text-primary);
  }

  .close:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
</style>
