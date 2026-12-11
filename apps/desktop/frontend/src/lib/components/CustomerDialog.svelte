<script lang="ts">
  import { untrack } from 'svelte';
  import { addCustomer, emptyCustomer, updateCustomer, type CustomerDetail, type CustomerForm } from '../api/khata';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import { me } from '../stores/me.svelte';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import TextField from './TextField.svelte';

  // Add or edit a customer. Go validates; this only shows what it says.
  interface Props {
    /** the customer being edited; absent to add one */
    editing?: { id: string; form: CustomerForm };
    /** a name to start with, e.g. what was typed in search */
    name?: string;
    onclose: () => void;
    onsaved: (d: CustomerDetail) => void;
  }

  let { editing, name = '', onclose, onsaved }: Props = $props();
  const t = en.khata.customerDialog;
  // The form starts from the props once; later prop changes don't reset it.
  let form = $state<CustomerForm>(untrack(() => (editing ? { ...editing.form } : emptyCustomer(name))));
  let errors = $state<Record<string, string>>({});
  let busy = $state(false);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const r = editing ? await updateCustomer(editing.id, form) : await addCustomer(form);
    busy = false;
    if (!r.ok) {
      errors = r.fields;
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
    {#if me.isOwner}
      <TextField label={t.limit} bind:value={form.limit} error={err('limit')} hint={t.limitHint} prefix="₹" inputmode="decimal" optional />
    {/if}
    <div class="buttons">
      <Button onclick={onclose}>{t.cancel}</Button>
      <Button type="submit" variant="primary" disabled={busy}>{editing ? t.save : t.add}</Button>
    </div>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: var(--space-4);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    padding-top: var(--space-2);
  }
</style>
