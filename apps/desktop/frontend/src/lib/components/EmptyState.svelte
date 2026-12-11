<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    text: string;
    /** at most one button, per DESIGN.md §7 */
    action?: Snippet;
  }

  let { text, action }: Props = $props();
</script>

<div class="empty">
  <p>{text}</p>
  {#if action}{@render action()}{/if}
</div>

<style>
  .empty {
    display: grid;
    justify-items: center;
    gap: var(--space-3);
    padding: var(--space-7) var(--space-4);
    color: var(--text-secondary);
    text-align: center;
  }

  p {
    margin: 0;
  }
</style>
