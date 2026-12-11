<script lang="ts">
  import Icon from './Icon.svelte';

  interface Props {
    label: string;
    value: string;
    hint: string;
    /** draws the value in the warning colour (something needs attention) */
    attention?: boolean;
    /** makes the whole cell a button */
    onclick?: () => void;
  }

  let { label, value, hint, attention = false, onclick }: Props = $props();
</script>

{#snippet body()}
  <span class="label">{label}{#if onclick}<span class="go"><Icon name="chevron" /></span>{/if}</span>
  <span class="value" class:attention>{value}</span>
  <span class="hint">{hint}</span>
{/snippet}

{#if onclick}
  <button type="button" class="metric clickable" {onclick}>{@render body()}</button>
{:else}
  <div class="metric">{@render body()}</div>
{/if}

<style>
  .metric {
    display: grid;
    align-content: start;
    gap: 2px;
    min-width: 0;
    padding: var(--space-4) var(--space-5);
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    text-align: left;
  }

  /* hairline between cells of the strip */
  .metric:not(:first-child) {
    border-left: var(--border-width) solid var(--border);
  }

  .clickable {
    cursor: pointer;
    transition: background-color var(--motion-fast) var(--ease-out);
  }

  .clickable:hover {
    background: var(--surface-hover);
  }

  .label {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .go {
    display: inline-flex;
    color: var(--text-muted);
  }

  .value {
    font: var(--type-metric);
    font-variant-numeric: tabular-nums;
    color: var(--text-primary);
  }

  .attention {
    color: var(--warning);
  }

  .hint {
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
