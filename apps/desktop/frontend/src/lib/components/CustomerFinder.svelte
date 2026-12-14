<script lang="ts">
  import { pick, type CustomerRow } from '../api/khata';
  import { en } from '../i18n/en';
  import Icon from './Icon.svelte';
  import SearchBox, { type NavKey } from './SearchBox.svelte';

  // DESIGN.md §6.4, step 1 of the counter flow: type a name and only the
  // best few matches show (recent customers while the box is empty), never
  // the whole list. ↑/↓ choose, Enter opens. When onadd is given, the last
  // option adds the typed name as a new customer.
  interface Props {
    label: string;
    placeholder: string;
    size?: 'large' | 'normal';
    focusRequest?: number;
    /** at most this many customers show */
    limit?: number;
    onchoose: (row: CustomerRow) => void;
    onadd?: (name: string) => void;
    /** text to put in the box, e.g. a name heard by voice entry; a new
     * version puts it in again */
    seed?: { text: string; version: number };
  }

  let { label, placeholder, size = 'large', focusRequest = 0, limit = 5, onchoose, onadd, seed }: Props = $props();
  const t = en.khata.find;
  const listId = $props.id();
  let text = $state('');
  let rows = $state<CustomerRow[]>([]);
  let loaded = $state(false);
  let active = $state(0);
  let seq = 0;

  async function search(q: string): Promise<void> {
    const n = ++seq;
    const r = await pick(q);
    if (n !== seq || !r.ok) return;
    rows = r.value.slice(0, limit);
    loaded = true;
    active = 0;
  }

  $effect(() => {
    void search(text);
  });

  let seeded = 0;
  $effect(() => {
    if (seed && seed.version !== seeded) {
      seeded = seed.version;
      text = seed.text;
    }
  });

  const typed = $derived(text.trim());
  const canAdd = $derived(onadd !== undefined && (typed !== '' || (loaded && rows.length === 0)));
  const count = $derived(rows.length + (canAdd ? 1 : 0));
  const activeId = $derived(active < rows.length ? `${listId}-${rows[active]?.id ?? ''}` : canAdd ? `${listId}-add` : undefined);

  function open(i: number): void {
    const r = rows[i];
    if (r) onchoose(r);
    else if (canAdd) onadd?.(typed);
  }

  function navigate(key: NavKey): void {
    if (key === 'ArrowDown') active = Math.min(active + 1, count - 1);
    else if (key === 'ArrowUp') active = Math.max(active - 1, 0);
    else if (key === 'Enter') open(active);
  }

  const balanceText = (r: CustomerRow): string =>
    r.state === 'due' ? en.quick.owes(r.balance) : r.state === 'advance' ? en.quick.advance(r.balance) : en.quick.settled;
</script>

<div class="finder">
  <SearchBox bind:value={text} {label} {placeholder} {size} {focusRequest} autofocus onnavigate={navigate} controls={listId} activeDescendant={activeId} />
  {#if loaded}
    <p class="caption">{typed === '' ? (rows.length > 0 ? t.recent : t.noCustomers) : rows.length > 0 ? t.matches : t.none}</p>
    {#if count > 0}
      <ul id={listId} role="listbox" aria-label={label}>
        {#each rows as r, i (r.id)}
          <!-- svelte-ignore a11y_click_events_have_key_events (the search box handles keys) -->
          <li id="{listId}-{r.id}" role="option" aria-selected={i === active} class:on={i === active} onclick={() => { open(i); }}>
            <span class="who"><span class="name">{r.name}</span>{#if r.note || r.phone}<span class="sub">{r.note || r.phone}</span>{/if}</span>
            <span class="bal {r.state}">{balanceText(r)}</span>
          </li>
        {/each}
        {#if canAdd}
          <!-- svelte-ignore a11y_click_events_have_key_events (the search box handles keys) -->
          <li id="{listId}-add" role="option" aria-selected={active === rows.length} class="add" class:on={active === rows.length} onclick={() => { open(rows.length); }}>
            <Icon name="userPlus" /><span>{t.add(typed)}</span>
          </li>
        {/if}
      </ul>
    {/if}
  {/if}
</div>

<style>
  .finder {
    display: grid;
    gap: var(--space-2);
  }

  .caption {
    margin: var(--space-2) 0 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
  }

  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-3);
    min-height: var(--row-min-height);
    padding: var(--space-2) var(--space-4);
    border-bottom: var(--border-width) solid var(--border);
    cursor: pointer;
  }

  li:last-child {
    border-bottom: 0;
  }

  li:hover {
    background: var(--surface-hover);
  }

  li.on {
    background: var(--surface-selected);
  }

  .who {
    display: grid;
  }

  .name {
    font: var(--type-heading);
  }

  .sub,
  .bal {
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .bal {
    font-variant-numeric: tabular-nums;
  }

  .bal.due {
    color: var(--danger);
  }

  .bal.advance {
    color: var(--success);
  }

  .add {
    justify-content: flex-start;
    color: var(--text-secondary);
  }
</style>
