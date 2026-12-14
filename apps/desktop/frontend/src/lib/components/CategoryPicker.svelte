<script lang="ts">
  // Choosing one of the owner's categories in two easy steps: a tile per
  // category, then the subcategory (DESIGN.md §6.3).
  import type { Shelf } from '../api/catalog';
  import { en } from '../i18n/en';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import Icon from './Icon.svelte';

  interface Props {
    shelves: Shelf[];
    /** the product's category ID now, or '' */
    current: string;
    onpick: (key: string, label: string) => void;
    /** opens the category manager */
    onmanage: () => void;
    onclose: () => void;
  }

  let { shelves, current, onpick, onmanage, onclose }: Props = $props();

  const currentGroup = $derived(shelves.find((g) => g.key === current || g.subs.some((x) => x.key === current))?.key ?? '');
  let open = $state<Shelf | null>(null);

  function pick(key: string, label: string): void {
    onpick(key, label);
    onclose();
  }

  function choose(s: Shelf): void {
    if (s.subs.length === 0) pick(s.key, s.label);
    else open = s;
  }
</script>

<Dialog title={open ? en.picker.where(open.label) : en.picker.title} {onclose}>
  {#if open}
    {@const shelf = open}
    <button type="button" class="back" onclick={() => (open = null)}>
      <Icon name="arrowLeft" />{en.picker.back}
    </button>
    <div class="subs">
      {#each shelf.subs as sub, i (sub.key)}
        <!-- svelte-ignore a11y_autofocus -->
        <button
          type="button"
          class="sub"
          class:on={current === sub.key}
          autofocus={shelf.subs.some((x) => current === x.key) ? current === sub.key : i === 0}
          onclick={() => {
            pick(sub.key, `${shelf.label} › ${sub.label}`);
          }}>{sub.label}{#if sub.labelMr}<span class="mr" lang="mr">{sub.labelMr}</span>{/if}</button
        >
      {/each}
      <button type="button" class="sub whole" class:on={current === shelf.key} onclick={() => { pick(shelf.key, shelf.label); }}
        >{en.picker.whole(shelf.label)}</button
      >
    </div>
  {:else if shelves.length === 0}
    <p class="empty">{en.picker.empty}</p>
  {:else}
    <div class="tiles">
      {#each shelves as s, i (s.key)}
        <!-- svelte-ignore a11y_autofocus -->
        <button
          type="button"
          class="tile"
          class:on={currentGroup === s.key}
          autofocus={currentGroup === '' ? i === 0 : currentGroup === s.key}
          onclick={() => {
            choose(s);
          }}
        >
          <Icon name="tag" size="nav" />
          <span>{s.label}</span>
          {#if s.labelMr}<span class="mr" lang="mr">{s.labelMr}</span>{/if}
        </button>
      {/each}
    </div>
  {/if}
  {#if !open}
    <div class="foot">
      <Button small variant={shelves.length === 0 ? 'primary' : 'ghost'} onclick={onmanage}>{en.picker.manage}</Button>
      {#if current !== ''}
        <button type="button" class="back" onclick={() => { pick('', ''); }}>{en.picker.none}</button>
      {/if}
    </div>
  {/if}
</Dialog>

<style>
  .tiles {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: var(--space-3);
  }

  .tile {
    display: grid;
    justify-items: center;
    align-content: center;
    gap: var(--space-2);
    min-height: var(--shelf-tile-height);
    padding: var(--space-3);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
    font: var(--type-label);
    font-weight: var(--weight-medium);
    color: var(--text-primary);
    text-align: center;
    cursor: pointer;
  }

  .tile :global(.icon) {
    width: var(--icon-tile);
    height: var(--icon-tile);
    color: var(--text-secondary);
  }

  .subs {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: var(--space-2);
  }

  .sub {
    min-height: var(--row-min-height);
    padding: 0 var(--space-4);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
    font: var(--type-body);
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }

  .whole {
    color: var(--text-secondary);
  }

  .tile:hover,
  .sub:hover {
    background: var(--surface-hover);
  }

  .tile.on,
  .sub.on {
    border-color: var(--primary);
    background: var(--surface-selected);
  }

  .tile:focus-visible,
  .sub:focus-visible,
  .back:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .back {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-4) 0 var(--space-3);
    padding: 0;
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    font: var(--type-label);
    font-weight: var(--weight-medium);
    color: var(--text-secondary);
    cursor: pointer;
  }

  .foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: var(--space-4);
  }

  .foot .back {
    margin: 0 0 0 auto;
  }

  .mr {
    display: block;
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .empty {
    margin: 0;
    color: var(--text-secondary);
  }
</style>
