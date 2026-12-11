<script lang="ts">
  import type { IconName } from '../icons';
  import Icon from './Icon.svelte';

  interface Props {
    label: string;
    value: string;
    hint: string;
    icon: IconName;
    tone?: 'brand' | 'accent' | 'warning' | 'info';
    /** makes the whole tile a button */
    onclick?: () => void;
  }

  let { label, value, hint, icon, tone = 'brand', onclick }: Props = $props();
</script>

{#snippet body()}
  <span class="icon {tone}"><Icon name={icon} size="nav" /></span>
  <span class="text">
    <span class="label">{label}</span>
    <span class="value">{value}</span>
    <span class="hint">{hint}</span>
  </span>
  {#if onclick}<span class="go"><Icon name="chevron" /></span>{/if}
{/snippet}

{#if onclick}
  <button type="button" class="tile clickable" {onclick}>{@render body()}</button>
{:else}
  <div class="tile">{@render body()}</div>
{/if}

<style>
  .tile {
    position: relative;
    display: flex;
    align-items: flex-start;
    gap: var(--space-4);
    min-width: 0;
    padding: var(--space-5);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--surface);
    box-shadow: var(--shadow-card);
    text-align: left;
  }

  .clickable {
    cursor: pointer;
    transition: border-color var(--motion-fast) var(--ease-out);
  }

  .clickable:hover {
    border-color: var(--border-strong);
  }

  .icon {
    display: grid;
    place-items: center;
    width: var(--tile-icon);
    height: var(--tile-icon);
    border-radius: var(--radius);
  }

  .brand {
    background: var(--brand-100);
    color: var(--brand-650);
  }

  .accent {
    background: var(--accent-bg);
    color: var(--accent-text);
  }

  .warning {
    background: var(--warning-bg);
    color: var(--warning);
  }

  .info {
    background: var(--info-bg);
    color: var(--info);
  }

  .text {
    display: grid;
    flex: 1;
    min-width: 0;
  }

  .label,
  .hint {
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .hint {
    color: var(--text-muted);
  }

  .value {
    font: var(--type-amount);
    font-variant-numeric: tabular-nums;
    color: var(--text-primary);
  }

  .go {
    position: absolute;
    top: var(--space-4);
    right: var(--space-4);
    color: var(--text-muted);
  }
</style>
