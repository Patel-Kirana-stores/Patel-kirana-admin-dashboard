<script lang="ts">
  import { en } from '../i18n/en';

  interface Props {
    label: string;
    values: string[];
    hint?: string;
    error?: string;
  }

  let { label, values = $bindable(), hint = '', error = '' }: Props = $props();

  let draft = $state('');
  const id = $props.id();

  /** add the typed text as a chip, ignoring blanks and duplicates */
  function commit(): void {
    const v = draft.trim();
    draft = '';
    if (v === '' || values.some((x) => x.toLowerCase() === v.toLowerCase())) return;
    values = [...values, v];
  }

  function remove(i: number): void {
    values = values.filter((_, j) => j !== i);
  }

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault();
      commit();
    } else if (e.key === 'Backspace' && draft === '' && values.length > 0) {
      remove(values.length - 1);
    }
  }
</script>

<div class="field">
  <label for={id}>{label}</label>
  <div class="box" class:invalid={error !== ''}>
    {#each values as v, i (v)}
      <span class="chip">
        {v}
        <button type="button" aria-label={en.product.removeAlias(v)} onclick={() => { remove(i); }}>×</button>
      </span>
    {/each}
    <input
      {id}
      bind:value={draft}
      {onkeydown}
      onblur={commit}
      autocomplete="off"
      spellcheck="false"
      aria-describedby="{id}-hint"
      aria-invalid={error ? 'true' : undefined}
    />
  </div>
  <p id="{id}-hint" class="hint" class:error={error !== ''}>{error || hint}</p>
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

  .box {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
    min-height: var(--control-height);
    padding: var(--space-1);
    border: var(--border-width) solid var(--border-strong);
    border-radius: var(--radius);
    background: var(--surface);
  }

  .box:focus-within {
    border-color: var(--primary);
    box-shadow: var(--focus-ring-field);
  }

  .box.invalid {
    border-color: var(--danger);
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    padding: 0 var(--space-1) 0 var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--surface-selected);
  }

  .chip button {
    width: var(--space-6);
    height: var(--space-6);
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    cursor: pointer;
  }

  input {
    flex: 1;
    min-width: 8ch;
    border: 0;
    background: none;
  }

  input:focus-visible {
    box-shadow: none;
  }

  .hint {
    margin: 0;
    font: var(--type-label);
    color: var(--text-muted);
  }

  .hint.error {
    color: var(--danger);
  }
</style>
