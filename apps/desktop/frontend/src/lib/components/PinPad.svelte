<script lang="ts">
  import { en } from '../i18n/en';
  import Icon from './Icon.svelte';

  // DESIGN.md §6.1 and §7 (PinPad): 3×4 keys of 56 px, digits as dots.
  // Keyboard digits work too, through the hidden input that holds focus.
  interface Props {
    value: string;
    label: string;
    max?: number;
    disabled?: boolean;
    error?: string;
    onsubmit: () => void;
    input?: HTMLInputElement;
  }

  let { value = $bindable(), label, max = 6, disabled = false, error = '', onsubmit, input = $bindable() }: Props = $props();
  const id = $props.id();
  const KEYS = ['1', '2', '3', '4', '5', '6', '7', '8', '9'];
  const dots = $derived(Array.from({ length: max }, (_v, i) => i < value.length));

  function press(d: string): void {
    if (disabled || value.length >= max) return;
    value += d;
    input?.focus();
  }

  function back(): void {
    value = value.slice(0, -1);
    input?.focus();
  }

  function oninput(e: Event): void {
    const el = e.currentTarget as HTMLInputElement;
    value = el.value.replace(/\D/g, '').slice(0, max);
    el.value = value;
  }

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Enter') {
      e.preventDefault();
      onsubmit();
    }
  }
</script>

<div class="pinpad">
  <label for={id} class="label">{label}</label>
  <div class="dots" aria-hidden="true">
    {#each dots as filled, i (i)}<span class="dot" class:filled></span>{/each}
  </div>
  <input
    {id}
    bind:this={input}
    class="hidden-input"
    type="password"
    inputmode="numeric"
    autocomplete="off"
    maxlength={max}
    {value}
    {disabled}
    aria-invalid={error ? 'true' : undefined}
    aria-describedby={error ? `${id}-error` : undefined}
    {oninput}
    {onkeydown}
  />
  {#if error}<p id="{id}-error" class="error" role="alert">{error}</p>{/if}
  <div class="keys">
    {#each KEYS as d (d)}
      <button type="button" class="key" {disabled} aria-label={en.unlock.digit(d)} onclick={() => { press(d); }}>{d}</button>
    {/each}
    <button type="button" class="key quiet" {disabled} onclick={() => { value = ''; input?.focus(); }}>{en.unlock.clear}</button>
    <button type="button" class="key" {disabled} aria-label={en.unlock.digit('0')} onclick={() => { press('0'); }}>0</button>
    <button type="button" class="key quiet" {disabled} aria-label={en.unlock.backspace} onclick={back}><Icon name="backspace" /></button>
  </div>
</div>

<style>
  .pinpad {
    display: grid;
    justify-items: center;
    gap: var(--space-4);
  }

  .label {
    font: var(--type-label);
    font-weight: var(--weight-strong);
    color: var(--text-secondary);
  }

  .dots {
    display: flex;
    gap: var(--space-3);
    min-height: var(--pin-dot);
  }

  .dot {
    width: var(--pin-dot);
    height: var(--pin-dot);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius-full);
  }

  .dot.filled {
    border-color: var(--primary);
    background: var(--primary);
  }

  /* Kept focusable and readable by screen readers, out of sight. */
  .hidden-input {
    position: absolute;
    width: 1px;
    height: 1px;
    opacity: 0;
    pointer-events: none;
  }

  .error {
    margin: 0;
    font: var(--type-label);
    color: var(--danger);
    text-align: center;
  }

  .keys {
    display: grid;
    grid-template-columns: repeat(3, var(--pin-key));
    gap: var(--space-2);
  }

  .key {
    display: grid;
    place-items: center;
    height: var(--pin-key);
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
    font: var(--type-title);
    cursor: pointer;
    transition: background-color var(--motion-fast) var(--ease-out);
  }

  .key:hover {
    background: var(--surface-hover);
  }

  .key:active {
    background: var(--surface-selected);
  }

  .key.quiet {
    border-color: transparent;
    font: var(--type-label);
    color: var(--text-secondary);
  }

  .key:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
