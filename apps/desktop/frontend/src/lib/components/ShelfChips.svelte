<script lang="ts">
  // One row of filter chips: "All" and then each shelf (or part of a shelf)
  // that holds something, with how many. Toggle buttons, so a screen reader
  // hears which one is on.
  import type { ShelfCount } from '../api/catalog';
  import { en } from '../i18n/en';

  interface Props {
    label: string;
    /** the "All" chip's text and count */
    allLabel: string;
    allCount: number;
    items: ShelfCount[];
    /** key of the chip that is on; '' is All */
    selected: string;
    /** 'sub' is the quieter second row */
    level?: 'group' | 'sub';
    onselect: (key: string) => void;
  }

  let { label, allLabel, allCount, items, selected, level = 'group', onselect }: Props = $props();
</script>

<div class="chips {level}" role="group" aria-label={label}>
  {#each [{ key: '', label: allLabel, count: allCount }, ...items] as item (item.key)}
    <button
      type="button"
      class="chip"
      aria-pressed={item.key === selected}
      onclick={() => {
        onselect(item.key);
      }}
    >
      {item.label} <span class="count">{en.prices.count(item.count)}</span>
    </button>
  {/each}
</div>

<style>
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    height: var(--filter-chip-height);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius-full);
    background: var(--surface);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    color: var(--text-primary);
    cursor: pointer;
    transition:
      background-color var(--motion-fast) var(--ease-out),
      border-color var(--motion-fast) var(--ease-out);
  }

  .chip:hover {
    background: var(--surface-hover);
  }

  .chip:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .chip[aria-pressed='true'] {
    border-color: var(--primary);
    background: var(--primary);
    color: var(--text-on-brand);
  }

  .count {
    font-weight: var(--weight-regular);
    color: var(--text-secondary);
  }

  .chip[aria-pressed='true'] .count {
    color: inherit;
    opacity: 0.8;
  }

  .sub .chip {
    border-color: transparent;
    background: var(--surface-sunken);
  }

  .sub .chip[aria-pressed='true'] {
    border-color: var(--primary);
    background: var(--surface-selected);
    color: var(--primary);
  }
</style>
