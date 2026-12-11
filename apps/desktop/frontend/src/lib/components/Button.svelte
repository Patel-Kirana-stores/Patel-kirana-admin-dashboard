<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLButtonAttributes } from 'svelte/elements';

  interface Props extends HTMLButtonAttributes {
    /** DESIGN.md §7: one primary per area */
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
    /** 36 px instead of 40 px, for buttons inside list rows */
    small?: boolean;
    children: Snippet;
  }

  let { variant = 'secondary', small = false, type = 'button', children, ...rest }: Props = $props();
</script>

<button {type} class="btn {variant}" class:small {...rest}>{@render children()}</button>

<style>
  .btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    height: var(--control-height);
    padding: 0 var(--space-4);
    border: var(--border-width) solid transparent;
    border-radius: var(--radius);
    font-weight: var(--weight-strong);
    white-space: nowrap;
    cursor: pointer;
  }

  .small {
    height: var(--target-min);
    padding: 0 var(--space-3);
  }

  .primary {
    background: var(--brand-900);
    color: var(--text-on-brand);
  }

  .primary:hover {
    background: var(--brand-800);
  }

  .secondary {
    border-color: var(--border-strong);
    background: var(--surface);
  }

  .secondary:hover,
  .ghost:hover {
    background: var(--brand-50);
  }

  .ghost {
    background: none;
  }

  .danger {
    background: var(--danger);
    color: var(--text-on-brand);
  }

  .btn:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
