<script lang="ts">
  // The owner's categories: add, add a subcategory, rename, delete. One
  // small form at a time, so there is never a doubt what Enter will save.
  import { failureMessage } from '../api/errors';
  import { dialogs } from '../feedback/dialogs.svelte';
  import { toasts } from '../feedback/toasts.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import { shelves } from '../stores/shelves.svelte';
  import Button from './Button.svelte';
  import CategoryForm from './CategoryForm.svelte';
  import Dialog from './Dialog.svelte';

  interface Props {
    onchanged: () => void;
    onclose: () => void;
  }

  let { onchanged, onclose }: Props = $props();

  /** what the one open inline form does; null shows only the add form */
  let editing = $state<{ id: string; parent: string } | null>(null);
  let errors = $state<Record<string, string>>({});
  let busy = $state(false);
  /** bumped after an add, to empty and refocus the add form */
  let added = $state(0);

  const err = (f: string): string => (errors[f] ? fieldMessage(errors[f]) : '');

  function edit(next: { id: string; parent: string } | null): void {
    editing = next;
    errors = {};
  }

  async function save(id: string, parent: string, name: string, nameMr: string): Promise<void> {
    if (busy) return;
    busy = true;
    const r = await shelves.save(id, parent, name, nameMr);
    busy = false;
    if (!r.ok) {
      errors = r.fields;
      if (r.code !== 'validation') toasts.error(failureMessage(r));
      return;
    }
    toasts.success(id === '' ? en.categories.added(name.trim()) : en.categories.saved(name.trim()));
    if (editing === null) added++;
    edit(null);
    onchanged();
  }

  async function remove(id: string, label: string, products: number, subs: number): Promise<void> {
    const a = await dialogs.ask({
      title: en.categories.deleteTitle(label),
      body: en.categories.deleteBody(products, subs),
      confirm: en.categories.delete,
      cancel: en.categories.cancel,
      tone: 'danger',
    });
    if (!a.ok) return;
    const r = await shelves.remove(id);
    if (!r.ok) {
      toasts.error(failureMessage(r));
      return;
    }
    toasts.success(en.categories.deleted(label));
    edit(null);
    onchanged();
  }
</script>

{#snippet line(id: string, parent: string, label: string, labelMr: string, count: number, subs: number)}
  {#if editing?.id === id}
    <CategoryForm
      label={en.categories.renameLabel(label)}
      name={label}
      nameMr={labelMr}
      submit={en.categories.save}
      error={err('name')}
      errorMr={err('nameMr')}
      {busy}
      autofocus
      onsubmit={(name: string, mr: string) => void save(id, parent, name, mr)}
      oncancel={() => { edit(null); }}
    />
  {:else}
    <div class="row" class:sub={parent !== ''}>
      <span class="what">
        <span class="name">{label}</span>
        {#if labelMr}<span class="mr" lang="mr">{labelMr}</span>{/if}
      </span>
      <span class="count">{en.categories.products(count)}</span>
      {#if parent === ''}
        <Button small variant="ghost" icon="plus" aria-label={en.categories.addSubLabel(label)} onclick={() => { edit({ id: '', parent: id }); }}
          >{en.categories.addSub}</Button
        >
      {/if}
      <Button small variant="ghost" icon="pencil" aria-label={en.categories.renameLabel(label)} onclick={() => { edit({ id, parent }); }} />
      <Button small variant="ghost" icon="trash" aria-label={en.categories.deleteLabel(label)} onclick={() => void remove(id, label, count, subs)} />
    </div>
  {/if}
{/snippet}

<Dialog title={en.categories.title} {onclose}>
  <p class="intro">{en.categories.intro}</p>
  {#key added}
    <CategoryForm
      label={en.categories.newName}
      submit={en.categories.add}
      error={editing === null ? err('name') : ''}
      errorMr={editing === null ? err('nameMr') : ''}
      {busy}
      autofocus
      onsubmit={(name: string, mr: string) => {
        edit(null);
        void save('', '', name, mr);
      }}
    />
  {/key}

  {#if shelves.items.length === 0}
    <p class="intro">{en.categories.empty}</p>
  {:else}
    <ul>
      {#each shelves.items as g (g.key)}
        <li>
          {@render line(g.key, '', g.label, g.labelMr, g.count, g.subs.length)}
          {#each g.subs as sub (sub.key)}
            {@render line(sub.key, g.key, sub.label, sub.labelMr, sub.count, 0)}
          {/each}
          {#if editing?.id === '' && editing.parent === g.key}
            <div class="sub">
              <CategoryForm
                label={en.categories.newSubName(g.label)}
                submit={en.categories.add}
                error={err('name')}
                errorMr={err('nameMr')}
                {busy}
                autofocus
                onsubmit={(name: string, mr: string) => void save('', g.key, name, mr)}
                oncancel={() => { edit(null); }}
              />
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</Dialog>

<style>
  .intro {
    margin: 0 0 var(--space-4);
    color: var(--text-secondary);
  }

  ul {
    margin: var(--space-5) 0 0;
    padding: 0;
    border-top: var(--border-width) solid var(--border);
    list-style: none;
  }

  li {
    padding: var(--space-2) 0;
    border-bottom: var(--border-width) solid var(--border);
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--row-min-height);
  }

  .sub {
    padding-left: var(--space-7);
  }

  .what {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--space-2);
    min-width: 0;
  }

  .name {
    font-weight: var(--weight-medium);
  }

  .mr {
    color: var(--text-secondary);
  }

  .count {
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
