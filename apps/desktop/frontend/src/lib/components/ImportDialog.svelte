<script lang="ts">
  import { importProducts, previewImport, type ImportPreview, type ImportRow, type ImportSummary } from '../api/catalog';
  import type { Failure } from '../api/result';
  import { en, fieldMessage } from '../i18n/en';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';

  interface Props {
    onclose: () => void;
    onimported: () => void;
  }

  let { onclose, onimported }: Props = $props();

  let text = '';
  let preview = $state<ImportPreview | null>(null);
  let summary = $state<ImportSummary | null>(null);
  let problem = $state('');
  let busy = $state(false);

  const toSave = $derived(preview ? preview.new + preview.updated : 0);

  function message(f: Failure): string {
    const ie = f.importError;
    if (!ie) return en.errors[f.code];
    return (en.import.errors[ie.code] ?? en.errors.import) + (ie.line ? en.import.atLine(ie.line) : '');
  }

  async function onchange(e: Event & { currentTarget: HTMLInputElement }): Promise<void> {
    const file = e.currentTarget.files?.[0];
    if (!file) return;
    busy = true;
    problem = '';
    preview = null;
    text = await file.text();
    const r = await previewImport(text);
    busy = false;
    if (r.ok) preview = r.value;
    else problem = message(r);
  }

  async function save(): Promise<void> {
    busy = true;
    const r = await importProducts(text);
    busy = false;
    if (r.ok) {
      summary = r.value;
      onimported();
    } else {
      problem = message(r);
    }
  }

  function rowProblem(r: ImportRow): string {
    return r.errors
      .map((e) => (e.code === 'duplicate_row' && r.duplicateOf ? en.import.sameAs(r.duplicateOf) : fieldMessage(e.code)))
      .join(' ');
  }
</script>

<Dialog title={en.import.title} {onclose}>
  {#if summary}
    <p role="status">{en.import.done(summary.new, summary.updated, summary.skipped)}</p>
    <div class="actions"><Button variant="primary" onclick={onclose}>{en.import.close}</Button></div>
  {:else}
    <p class="intro">{en.import.intro}</p>
    <label class="file">
      {en.import.choose}
      <input type="file" accept=".csv,text/csv" {onchange} disabled={busy} />
    </label>
    <p class="problem" role="alert">{problem}</p>
    {#if preview}
      <p>{en.import.summary(preview.new, preview.updated, preview.unchanged, preview.invalid)}</p>
      {#if preview.ignoredColumns.length > 0}<p class="muted">{en.import.ignored(preview.ignoredColumns.join(', '))}</p>{/if}
      <div class="table">
        <table>
          <thead>
            <tr><th>{en.import.line}</th><th>{en.import.product}</th><th>{en.import.price}</th><th>{en.import.status}</th></tr>
          </thead>
          <tbody>
            {#each preview.rows as r (r.line)}
              <tr class:invalid={r.status === 'invalid'}>
                <td>{r.line}</td>
                <td>{r.name} <span class="muted">{r.size}</span></td>
                <td class="num">{r.oldPrice && r.status === 'update' ? `${r.oldPrice} → ` : ''}{r.price}</td>
                <td>{en.import.statuses[r.status] ?? r.status}{#if r.errors.length}: {rowProblem(r)}{/if}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      {#if toSave === 0}<p class="muted">{en.import.nothing}</p>{/if}
    {/if}
    <div class="actions">
      <Button onclick={onclose}>{en.import.cancel}</Button>
      {#if preview && toSave > 0}
        <Button variant="primary" disabled={busy} onclick={save}>{en.import.importButton(toSave)}</Button>
      {/if}
    </div>
  {/if}
</Dialog>

<style>
  p {
    margin: 0 0 var(--space-3);
  }

  .intro,
  .muted {
    font: var(--type-label);
    color: var(--text-muted);
  }

  .file {
    display: grid;
    gap: var(--space-1);
    margin-bottom: var(--space-3);
    font-weight: var(--weight-strong);
  }

  .problem {
    color: var(--danger);
  }

  .problem:empty {
    display: none;
  }

  .table {
    max-height: 40vh;
    margin-bottom: var(--space-3);
    overflow-y: auto;
    border: var(--border-width) solid var(--border);
    border-radius: var(--radius);
  }

  table {
    width: 100%;
    border-collapse: collapse;
    font: var(--type-label);
  }

  th,
  td {
    padding: var(--space-2) var(--space-3);
    border-bottom: var(--border-width) solid var(--border);
    text-align: left;
  }

  .num {
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  tr.invalid td {
    background: var(--danger-bg);
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
