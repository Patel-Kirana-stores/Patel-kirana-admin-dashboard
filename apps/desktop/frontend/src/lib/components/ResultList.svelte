<script lang="ts">
  import type { ProductRow } from '../api/catalog';
  import { en } from '../i18n/en';
  import Icon from './Icon.svelte';
  import ProductHeader from './ProductHeader.svelte';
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

<ProductHeader />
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
      <span class="edit">{#if owner}<Icon name="pencil" label={en.prices.edit(row.name)} />{/if}</span>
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
    display: grid;
    grid-template-columns: var(--table-columns);
    align-items: center;
    gap: var(--space-4);
    min-height: var(--row-min-height);
    padding: var(--space-2) var(--space-6);
    border-bottom: var(--border-width) solid var(--border);
    cursor: pointer;
    transition: background-color var(--motion-fast) var(--ease-out);
  }

  li:last-child {
    border-bottom: 0;
  }

  li:hover {
    background: var(--surface-hover);
  }

  li.highlight {
    background: var(--surface-selected);
    box-shadow: inset var(--nav-marker) 0 0 var(--primary);
  }

  .edit {
    display: flex;
    justify-content: flex-end;
    color: var(--text-secondary);
    visibility: hidden;
  }

  li:hover .edit,
  li.highlight .edit {
    visibility: visible;
  }
</style>
