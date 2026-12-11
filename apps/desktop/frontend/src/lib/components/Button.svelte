<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLButtonAttributes } from 'svelte/elements';
  import type { IconName } from '../icons';
  import Icon from './Icon.svelte';

  interface Props extends HTMLButtonAttributes {
    /** DESIGN.md §7: one primary per area */
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
    /** 36 px instead of 40 px, for buttons inside list rows */
    small?: boolean;
    /** a decorative icon before the label */
    icon?: IconName;
    children: Snippet;
  }

  let { variant = 'secondary', small = false, icon, type = 'button', children, ...rest }: Props = $props();
</script>

<button {type} class="btn {variant}" class:small {...rest}>{#if icon}<Icon name={icon} />{/if}{@render children()}</button>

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

  .btn {
    transition:
      background-color var(--motion-fast) var(--ease-out),
      border-color var(--motion-fast) var(--ease-out);
  }

  .primary {
    background: var(--primary);
    color: var(--text-on-brand);
    box-shadow: var(--shadow-card);
  }

  .primary:hover {
    background: var(--primary-hover);
  }

  .primary:active {
    background: var(--primary-active);
  }

  .secondary {
    border-color: var(--border-strong);
    background: var(--surface);
    box-shadow: var(--shadow-card);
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
