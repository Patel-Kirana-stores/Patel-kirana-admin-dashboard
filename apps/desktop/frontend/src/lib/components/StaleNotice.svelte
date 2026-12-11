<script lang="ts">
  // One quiet line above the list, only when prices need a look.
  import { en } from '../i18n/en';
  import Icon from './Icon.svelte';

  interface Props {
    count: number;
    days: number;
    /** given for the owner: opens the stale list */
    onreview?: () => void;
  }

  let { count, days, onreview }: Props = $props();
</script>

<p class="notice">
  <Icon name="warning" />
  <span>{en.prices.attention(count, days)}</span>
  {#if onreview}<button type="button" onclick={onreview}>{en.prices.review}</button>{/if}
</p>

<style>
  .notice {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0;
    padding: var(--space-2) var(--space-4);
    border-radius: var(--radius);
    background: var(--warning-bg);
    font: var(--type-label);
    color: var(--warning);
  }

  button {
    margin-left: auto;
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    font: inherit;
    font-weight: var(--weight-strong);
    color: inherit;
    text-decoration: underline;
    cursor: pointer;
  }

  button:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
</style>
