<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    title: string;
    subtitle?: string;
    actions?: Snippet;
  }

  let { title, subtitle, actions }: Props = $props();
</script>

<header class="page-header">
  <div>
    <h1>{title}</h1>
    {#if subtitle}<p>{subtitle}</p>{/if}
  </div>
  {#if actions}<div class="actions">{@render actions()}</div>{/if}
</header>

<style>
  .page-header {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    justify-content: space-between;
    gap: var(--space-4);
  }

  h1 {
    margin: 0;
    font: var(--type-page-title);
    letter-spacing: -0.01em;
  }

  p {
    margin: var(--space-1) 0 0;
    color: var(--text-secondary);
  }

  .actions {
    display: flex;
    gap: var(--space-2);
  }
</style>
