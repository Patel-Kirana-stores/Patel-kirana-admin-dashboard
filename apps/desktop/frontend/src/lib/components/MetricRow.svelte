<script lang="ts">
  import type { Snippet } from 'svelte';

  // The strip of Metric cells under a page header (DESIGN.md §6).
  interface Props {
    label: string;
    children: Snippet;
  }

  let { label, children }: Props = $props();
</script>

<section class="strip" aria-label={label}>{@render children()}</section>

<style>
  /* One bordered strip split by hairlines, not four floating cards. */
  .strip {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    overflow: hidden;
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
  }
</style>
