<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    heading?: string;
    /** no side padding: tables run edge to edge */
    flush?: boolean;
    children: Snippet;
  }

  let { heading, flush = false, children }: Props = $props();
</script>

<section class="card" class:flush aria-label={heading}>
  {#if heading}<h2>{heading}</h2>{/if}
  {@render children()}
</section>

<style>
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    min-width: 0;
    padding: var(--space-6);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
  }

  .flush {
    gap: 0;
    padding: var(--space-6) 0 0;
    overflow: hidden;
  }

  h2 {
    margin: 0;
    font: var(--type-heading);
  }
</style>
