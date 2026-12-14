<script lang="ts">
  import { en } from '../i18n/en';
  import { voice } from '../stores/voice.svelte';
  import type { VoiceCheck } from '../voice/check.svelte';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';
  import VoiceCheckRow from './VoiceCheckRow.svelte';

  // ADR 0012: everything voice wasn't sure of, to check before saving.
  // 1–3 answer the first "Which one?"; Ctrl+Enter saves all.
  interface Props {
    list: VoiceCheck;
  }

  let { list }: Props = $props();
  const t = en.voice.check;

  async function save(): Promise<void> {
    if (await list.save()) voice.closeCheck();
  }

  function onkeydown(e: KeyboardEvent): void {
    if (e.key === 'Enter' && e.ctrlKey) {
      e.preventDefault();
      void save();
      return;
    }
    const n = Number(e.key);
    const row = list.open;
    if (!row || e.ctrlKey || e.altKey || !(n >= 1 && n <= row.choices.length)) return;
    if (e.target instanceof HTMLInputElement) return;
    e.preventDefault();
    const c = row.choices[n - 1];
    if (c) list.edit(row, { customer: c });
  }
</script>

<Dialog title={t.title(list.rows.length)} onclose={() => { voice.closeCheck(); }} {onkeydown}>
  <div class="muted">{t.heard(list.text)}</div>
  <ul>
    {#each list.rows as row (row.key)}
      <VoiceCheckRow {list} {row} />
    {/each}
  </ul>
  {#if list.message}<div class="warn" role="status">{list.message}</div>{/if}
  <div class="foot">
    <span class="muted">{t.keys}</span>
    <Button variant="ghost" onclick={() => { voice.closeCheck(); }}>{en.voice.cancel}</Button>
    <Button variant="primary" disabled={list.busy || list.rows.length === 0} onclick={() => void save()}>
      {list.busy ? t.saving : list.lookedTwice ? t.saveAnyway : t.save(list.rows.length)}
    </Button>
  </div>
</Dialog>

<style>
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .muted {
    color: var(--text-secondary);
  }

  .warn {
    margin-top: var(--space-3);
    color: var(--warning);
  }

  .foot {
    display: flex;
    gap: var(--space-3);
    align-items: center;
    justify-content: flex-end;
    margin-top: var(--space-4);
  }

  .foot .muted {
    margin-right: auto;
  }
</style>
