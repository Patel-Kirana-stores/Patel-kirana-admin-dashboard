<script lang="ts">
  import type { ProductRow } from '../api/catalog';
  import { en } from '../i18n/en';
  import ProductLine from './ProductLine.svelte';

  interface Props {
    id: string;
    rows: ProductRow[];
    /** index of the keyboard-highlighted row, or -1 */
    highlight: number;
    /** owner rows show the edit icon and open the product panel */
    owner: boolean;
    onpick: (row: ProductRow) => void;
  }

  let { id, rows, highlight, owner, onpick }: Props = $props();
</script>

<ul {id} role="listbox" aria-label={en.prices.resultsLabel}>
  {#each rows as row, i (row.id)}
    <li
      id="{id}-{row.id}"
      role="option"
      tabindex="-1"
      aria-selected={i === highlight}
      class:highlight={i === highlight}
      onclick={() => {
        onpick(row);
      }}
      onkeydown={(e) => {
        if (e.key === 'Enter') onpick(row);
      }}
    >
      <ProductLine {row} />
      {#if owner}
        <!-- Tabler "pencil" outline icon (MIT) -->
        <svg class="edit" viewBox="0 0 24 24" role="img" aria-label={en.prices.edit(row.name)}>
          <path d="M4 20h4l10.5 -10.5a2.828 2.828 0 1 0 -4 -4l-10.5 10.5v4" />
          <path d="M13.5 6.5l4 4" />
        </svg>
      {/if}
    </li>
  {/each}
</ul>

<style>
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--row-min-height);
    padding: var(--space-2) var(--space-3);
    border-top: var(--border-width) solid var(--border);
    cursor: pointer;
  }

  li:hover {
    background: var(--brand-50);
  }

  li.highlight {
    background: var(--brand-100);
  }

  .edit {
    width: var(--icon-row);
    height: var(--icon-row);
    fill: none;
    stroke: var(--text-secondary);
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
    visibility: hidden;
  }

  li:hover .edit,
  li.highlight .edit {
    visibility: visible;
  }
</style>
