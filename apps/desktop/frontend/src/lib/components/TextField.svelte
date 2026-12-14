<script lang="ts">
  import { en } from '../i18n/en';

  interface Props {
    label: string;
    value: string;
    error?: string;
    hint?: string;
    /** shown inside the field, e.g. "₹" */
    prefix?: string;
    inputmode?: 'text' | 'decimal' | 'numeric' | 'tel';
    type?: 'text' | 'password' | 'tel';
    placeholder?: string;
    maxlength?: number;
    autofocus?: boolean;
    optional?: boolean;
    input?: HTMLInputElement;
  }

  let {
    label,
    value = $bindable(),
    error = '',
    hint = '',
    prefix = '',
    inputmode = 'text',
    type = 'text',
    placeholder = '',
    maxlength,
    autofocus = false,
    optional = false,
    input = $bindable(),
  }: Props = $props();

  const id = $props.id();
  const describedBy = $derived([hint && `${id}-hint`, error && `${id}-error`].filter(Boolean).join(' ') || undefined);
</script>

<div class="field">
  <label for={id}>
    {label}{#if optional}<span class="optional">&nbsp;· {en.product.optional}</span>{/if}
  </label>
  <div class="control">
    {#if prefix}<span class="prefix" aria-hidden="true">{prefix}</span>{/if}
    <!-- svelte-ignore a11y_autofocus -->
    <input
      {id}
      bind:this={input}
      bind:value
      class:prefixed={prefix !== ''}
      {inputmode}
      {type}
      {placeholder}
      {maxlength}
      {autofocus}
      autocomplete="off"
      spellcheck="false"
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={describedBy}
    />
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

  .optional {
    font-weight: var(--weight-regular);
  }

  .control {
    position: relative;
  }

  .prefix {
    position: absolute;
    top: 0;
    left: var(--space-3);
    line-height: var(--control-height);
    color: var(--text-secondary);
  }

  input {
    width: 100%;
    height: var(--control-height);
    padding: 0 var(--space-3);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface);
  }

  input.prefixed {
    padding-left: calc(var(--space-3) + var(--space-4));
    font-variant-numeric: tabular-nums;
  }

  input[aria-invalid='true'] {
    border-color: var(--danger);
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
