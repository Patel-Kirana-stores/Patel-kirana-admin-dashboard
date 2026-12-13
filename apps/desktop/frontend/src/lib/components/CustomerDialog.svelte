<script lang="ts">
  import { untrack } from 'svelte';
  import { addCustomer, emptyCustomer, similar, updateCustomer, type CustomerDetail, type CustomerForm, type CustomerRow } from '../api/khata';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import { me } from '../stores/me.svelte';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import TextField from './TextField.svelte';

  // Add or edit a customer. Go validates; this only shows what it says.
  // Adding a name that is already in the khata shows those customers with
  // an Open button: the first Enter stops at that warning, and a second
  // adds a different customer, who then needs a note to tell them apart.
  interface Props {
    /** the customer being edited; absent to add one */
    editing?: { id: string; form: CustomerForm };
    /** a name to start with, e.g. what was typed in search */
    name?: string;
    onclose: () => void;
    onsaved: (d: CustomerDetail) => void;
    /** open an existing customer instead of adding a namesake */
    onopen?: (id: string) => void;
  }

  let { editing, name = '', onclose, onsaved, onopen }: Props = $props();
  const t = en.khata.customerDialog;
  // The form starts from the props once; later prop changes don't reset it.
  let form = $state<CustomerForm>(untrack(() => (editing ? { ...editing.form } : emptyCustomer(name))));
  let errors = $state<Record<string, string>>({});
  let busy = $state(false);
  let matches = $state<CustomerRow[]>([]);
  let seq = 0;

  // Who is already in the khata with this name, as it is typed (Go decides).
  $effect(() => {
    const n = form.name;
    if (editing) return;
    const mine = ++seq;
    void similar(n).then((r) => {
      if (mine !== seq) return;
      matches = r.ok ? r.value : [];
      form.confirmSimilar = false;
    });
  });

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    if (matches.length > 0 && !form.confirmSimilar) {
      form.confirmSimilar = true; // the next Enter adds them as someone new
      return;
    }
    busy = true;
    const r = editing ? await updateCustomer(editing.id, form) : await addCustomer(form);
    busy = false;
    if (!r.ok) {
      errors = r.fields;
      if (r.code === 'rule' && r.rule === 'similar_name') {
        const again = await similar(form.name);
        matches = again.ok ? again.value : [];
        form.confirmSimilar = false;
        return;
      }
      if (r.code !== 'validation') toasts.error(failureMessage(r));
      return;
    }
    toasts.success(editing ? en.khata.toasts.customerSaved(r.value.row.name) : en.khata.toasts.customerAdded(r.value.row.name));
    onsaved(r.value);
    onclose();
  }

  const err = (k: string): string => (errors[k] ? fieldMessage(errors[k]) : '');
</script>

<Dialog title={editing ? t.editTitle : t.addTitle} size="small" {onclose}>
  <form onsubmit={(e) => void submit(e)}>
    <TextField label={t.name} bind:value={form.name} error={err('name')} hint={t.nameHint} maxlength={60} autofocus />
    <TextField label={t.phone} bind:value={form.phone} error={err('phone')} hint={t.phoneHint} inputmode="tel" type="tel" optional />
    <TextField label={t.note} bind:value={form.note} error={err('note')} hint={t.noteHint} maxlength={100} optional />
    {#if matches.length > 0}
      <div class="similar" role="alert">
        <p class="title">{t.similarTitle}</p>
        <ul>
          {#each matches as m (m.id)}
            <li>
              <span>{m.name}{#if m.note || m.phone}<span class="muted">&nbsp;· {[m.note, m.phone].filter(Boolean).join(' · ')}</span>{/if}</span>
              {#if onopen}<Button small onclick={() => { onopen(m.id); onclose(); }}>{t.open}</Button>{/if}
            </li>
          {/each}
        </ul>
        <p class="muted">{t.similarBody}</p>
      </div>
    {/if}
    {#if me.isOwner}
      <TextField label={t.limit} bind:value={form.limit} error={err('limit')} hint={t.limitHint} prefix="₹" inputmode="decimal" optional />
    {/if}
    <div class="buttons">
      <Button onclick={onclose}>{t.cancel}</Button>
      <Button type="submit" variant="primary" disabled={busy}>{editing ? t.save : form.confirmSimilar ? t.addDifferent : t.add}</Button>
    </div>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: var(--space-4);
  }

  .similar {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3);
    border-radius: var(--radius-sm);
    background: var(--warning-bg);
  }

  .similar p,
  .similar ul {
    margin: 0;
  }

  .similar ul {
    display: grid;
    gap: var(--space-1);
    padding: 0;
    list-style: none;
  }

  .similar li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
  }

  .title {
    font-weight: var(--weight-strong);
    color: var(--warning);
  }

  .muted {
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    padding-top: var(--space-2);
  }
</style>
