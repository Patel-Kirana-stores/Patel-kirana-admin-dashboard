<script lang="ts">
  import { addOpening } from '../api/khata';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { en, fieldMessage } from '../i18n/en';
  import { khata, messageAction } from '../stores/khata.svelte';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import TextField from './TextField.svelte';

  // PRD F3: the paper book's balance, entered once per customer.
  interface Props {
    customerId: string;
    name: string;
    onclose: () => void;
  }

  let { customerId, name, onclose }: Props = $props();
  const t = en.khata.openingDialog;
  let advance = $state(false);
  let amount = $state('');
  let note = $state('');
  let errors = $state<Record<string, string>>({});
  let busy = $state(false);

  async function submit(e: SubmitEvent): Promise<void> {
    e.preventDefault();
    if (busy) return;
    busy = true;
    const r = await addOpening(customerId, advance, amount, note);
    busy = false;
    if (!r.ok) {
      errors = r.fields;
      if (r.code !== 'validation') toasts.error(failureMessage(r));
      return;
    }
    await khata.show(r.value.customer);
    toasts.show({
      tone: 'success',
      text: en.khata.toasts.opening(name),
      detail: en.khata.toasts.balance(r.value.customer.row.balance, r.value.customer.row.state),
      ...messageAction(r.value, 'action'),
    });
    onclose();
  }
</script>

<Dialog title={t.title} size="small" {onclose}>
  <form onsubmit={(e) => void submit(e)}>
    <p class="body">{t.body}</p>
    <div class="choice" role="radiogroup" aria-label={t.title}>
      <label><input type="radio" name="dir" checked={!advance} onchange={() => { advance = false; }} /> {t.owes}</label>
      <label><input type="radio" name="dir" checked={advance} onchange={() => { advance = true; }} /> {t.advance}</label>
    </div>
    <TextField label={t.amount} bind:value={amount} prefix="₹" inputmode="decimal" error={errors.amount ? fieldMessage(errors.amount) : ''} autofocus />
    <TextField label={t.note} bind:value={note} placeholder={t.notePlaceholder} error={errors.note ? fieldMessage(errors.note) : ''} optional />
    <div class="buttons">
      <Button onclick={onclose}>{t.cancel}</Button>
      <Button type="submit" variant="primary" disabled={busy}>{t.save}</Button>
    </div>
  </form>
</Dialog>

<style>
  form {
    display: grid;
    gap: var(--space-4);
  }

  .body {
    margin: 0;
    color: var(--text-secondary);
  }

  .choice {
    display: flex;
    gap: var(--space-5);
  }

  label {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    padding-top: var(--space-2);
  }
</style>
