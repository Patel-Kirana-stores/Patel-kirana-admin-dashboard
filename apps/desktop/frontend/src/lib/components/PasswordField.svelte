<script lang="ts">
  import { en } from '../i18n/en';
  import Icon from './Icon.svelte';

  // A password box with a show/hide eye (DESIGN.md §6.1). The eye is not
  // in the Tab order twice: it is one button after the box.
  interface Props {
    label: string;
    value: string;
    error?: string;
    hint?: string;
    autofocus?: boolean;
    autocomplete?: 'current-password' | 'new-password';
    input?: HTMLInputElement;
    disabled?: boolean;
  }

  let { label, value = $bindable(), error = '', hint = '', autofocus = false, autocomplete = 'current-password', input = $bindable(), disabled = false }: Props = $props();
  const id = $props.id();
  let shown = $state(false);
  const describedBy = $derived([hint && `${id}-hint`, error && `${id}-error`].filter(Boolean).join(' ') || undefined);
</script>

<div class="field">
  <label for={id}>{label}</label>
  <div class="control">
    <!-- svelte-ignore a11y_autofocus -->
    <input
      {id}
      bind:this={input}
      bind:value
      type={shown ? 'text' : 'password'}
      {autofocus}
      {autocomplete}
      {disabled}
      maxlength="128"
      spellcheck="false"
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={describedBy}
    />
    <button
      type="button"
      class="eye"
      aria-label={shown ? en.signIn.hide : en.signIn.show}
      aria-pressed={shown}
      title={shown ? en.signIn.hide : en.signIn.show}
      onclick={() => { shown = !shown; input?.focus(); }}
    ><Icon name={shown ? 'eyeOff' : 'eye'} /></button>
  </div>
  {#if hint}<p id="{id}-hint" class="hint">{hint}</p>{/if}
  {#if error}<p id="{id}-error" class="error">{error}</p>{/if}
</div>

<style>
  .field {
    display: grid;
    gap: var(--space-1);
  }

  label {
    font: var(--type-label);
    font-weight: var(--weight-strong);
    color: var(--text-secondary);
  }

  .control {
    position: relative;
  }

  input {
    width: 100%;
    height: var(--control-height);
    padding: 0 calc(var(--control-height) + var(--space-1)) 0 var(--space-3);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface);
  }

  input[aria-invalid='true'] {
    border-color: var(--danger);
  }

  .eye {
    position: absolute;
    top: 0;
    right: 0;
    display: grid;
    place-items: center;
    width: var(--control-height);
    height: var(--control-height);
    border: 0;
    border-radius: var(--radius);
    background: transparent;
    color: var(--text-muted);
    cursor: pointer;
  }

  .eye:hover {
    color: var(--text-primary);
  }

  .hint,
  .error {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .error {
    color: var(--danger);
  }
</style>
