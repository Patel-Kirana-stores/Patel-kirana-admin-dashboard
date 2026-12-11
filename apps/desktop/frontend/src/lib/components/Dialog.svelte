<script lang="ts">
  import type { Snippet } from 'svelte';
  import { onMount } from 'svelte';

  interface Props {
    title: string;
    /** small: confirmations and alerts; large (default): forms and tables */
    size?: 'small' | 'large';
    onclose: () => void;
    children: Snippet;
  }

  let { title, size = 'large', onclose, children }: Props = $props();

  let dialog: HTMLDialogElement | undefined = $state();
  const id = $props.id();

  // A native modal <dialog> traps focus, closes on Esc and returns focus
  // to where it was (DESIGN.md §7, §10).
  onMount(() => {
    dialog?.showModal();
  });
</script>

<dialog bind:this={dialog} class={size} aria-labelledby={id} onclose={onclose}>
  <h2 {id}>{title}</h2>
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

  h2 {
    margin: 0 0 var(--space-4);
    font: var(--type-title);
  }
</style>
