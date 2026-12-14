<script lang="ts">
  // One category's two names. Enter saves; Esc cancels an inline edit
  // without closing the dialog around it.
  import { onMount, tick, untrack } from 'svelte';
  import { en } from '../i18n/en';
  import Button from './Button.svelte';
  import TextField from './TextField.svelte';

  interface Props {
    /** what this form is for; names the form and its first field */
    label: string;
    name?: string;
    nameMr?: string;
    submit: string;
    error?: string;
    errorMr?: string;
    busy?: boolean;
    autofocus?: boolean;
    onsubmit: (name: string, nameMr: string) => void;
    oncancel?: () => void;
  }

  let { label, name = '', nameMr = '', submit, error = '', errorMr = '', busy = false, autofocus = false, onsubmit, oncancel }: Props = $props();

  // The props are only the starting values: typing belongs to the form.
  let first = $state(untrack(() => name));
  let second = $state(untrack(() => nameMr));

  // Not the autofocus attribute: Svelte applies it only when nothing has
  // focus, and here the button that opened the form still does. And after a
  // tick: a dialog around the form opens only once the form is mounted.
  let input: HTMLInputElement | undefined = $state();
  onMount(() => {
    if (autofocus) void tick().then(() => input?.focus());
  });

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Escape' && oncancel) {
      e.preventDefault();
      e.stopPropagation();
      oncancel();
    }
  }
</script>

<!-- Esc is handled for the whole form, whichever field has focus. -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<form
  aria-label={label}
  onsubmit={(e) => {
    e.preventDefault();
    onsubmit(first, second);
  }}
  {onkeydown}
>
  <TextField {label} bind:value={first} bind:input {error} />
  <TextField label={en.categories.nameMr} bind:value={second} error={errorMr} optional />
  <div class="buttons">
    <Button type="submit" variant={oncancel ? 'primary' : 'secondary'} disabled={busy}>{submit}</Button>
    {#if oncancel}<Button variant="ghost" onclick={oncancel}>{en.categories.cancel}</Button>{/if}
  </div>
</form>

<style>
  form {
    display: grid;
    grid-template-columns: 1fr 1fr auto;
    align-items: start;
    gap: var(--space-3);
    padding: var(--space-2) 0;
  }

  .buttons {
    display: flex;
    gap: var(--space-2);
    /* line up with the inputs, under the field labels */
    margin-top: var(--label-offset);
  }
</style>
