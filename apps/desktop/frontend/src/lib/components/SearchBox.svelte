<script lang="ts" module>
  export type NavKey = 'ArrowUp' | 'ArrowDown' | 'Enter' | 'PageUp' | 'PageDown';
  const NAV_KEYS: readonly string[] = ['ArrowUp', 'ArrowDown', 'Enter', 'PageUp', 'PageDown'];
  const isNavKey = (k: string): k is NavKey => NAV_KEYS.includes(k);
</script>

<script lang="ts">
  import { en } from '../i18n/en';

  interface Props {
    value: string;
    label: string;
    placeholder: string;
    /** 'large' is the 48 px price search; 'normal' is a 40 px field */
    size?: 'large' | 'normal';
    /** bump this number to move focus into the box */
    focusRequest?: number;
    autofocus?: boolean;
    /** gets ↑, ↓, Enter, PageUp and PageDown, to move through a results list */
    onnavigate?: (key: NavKey) => void;
    /** called after every change the person types (or clears) */
    oninput?: () => void;
    /** forward PageUp and PageDown too, for a paged list */
    pageKeys?: boolean;
    /** id of the results list this box drives */
    controls?: string;
    /** id of the highlighted result */
    activeDescendant?: string;
  }

  let {
    value = $bindable(),
    label,
    placeholder,
    size = 'normal',
    focusRequest = 0,
    autofocus = false,
    onnavigate,
    oninput,
    pageKeys = false,
    controls,
    activeDescendant,
  }: Props = $props();

  let input: HTMLInputElement | undefined = $state();

  $effect(() => {
    if ((focusRequest > 0 || autofocus) && input) {
      input.focus();
      input.select();
    }
  });

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Escape' && value !== '') {
      e.stopPropagation();
      value = '';
      oninput?.();
    } else if (onnavigate && isNavKey(e.key) && (pageKeys || !e.key.startsWith('Page'))) {
      e.preventDefault();
      onnavigate(e.key);
    }
  }

  function clear(): void {
    value = '';
    oninput?.();
    input?.focus();
  }
</script>

<div class="search" class:large={size === 'large'}>
  <!-- Tabler "search" outline icon (MIT), inline per DESIGN.md §7 -->
  <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
    <path d="M10 10m-7 0a7 7 0 1 0 14 0a7 7 0 1 0 -14 0" />
    <path d="M21 21l-6 -6" />
  </svg>
  <input
    bind:this={input}
    bind:value
    type="search"
    aria-label={label}
    {placeholder}
    autocomplete="off"
    spellcheck="false"
    aria-controls={controls}
    aria-activedescendant={activeDescendant}
    {onkeydown}
    oninput={() => oninput?.()}
  />
  {#if value !== ''}
    <button type="button" class="clear" aria-label={en.prices.clearSearch} onclick={clear}>
      <svg class="icon" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M18 6l-12 12" />
        <path d="M6 6l12 12" />
      </svg>
    </button>
  {/if}
</div>

<style>
  .search {
    position: relative;
    display: flex;
    align-items: center;
  }

  input {
    width: 100%;
    height: var(--control-height);
    padding: 0 var(--space-7) 0 calc(var(--space-4) + var(--icon-row) + var(--space-2));
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface);
  }

  .large input {
    height: var(--search-height);
  }

  input::placeholder {
    color: var(--text-muted);
  }

  input::-webkit-search-cancel-button {
    appearance: none;
  }

  .icon {
    width: var(--icon-row);
    height: var(--icon-row);
    fill: none;
    stroke: currentColor;
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .search > .icon {
    position: absolute;
    left: var(--space-4);
    color: var(--text-secondary);
    pointer-events: none;
  }

  .clear {
    position: absolute;
    right: var(--space-2);
    display: grid;
    place-items: center;
    width: var(--target-min);
    height: var(--target-min);
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--text-secondary);
    cursor: pointer;
  }

  .clear:hover {
    background: var(--surface-hover);
  }
</style>
