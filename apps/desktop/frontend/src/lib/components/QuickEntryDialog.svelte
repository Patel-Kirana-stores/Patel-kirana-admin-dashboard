<script lang="ts">
  import type { CustomerRow } from '../api/khata';
  import { en } from '../i18n/en';
  import { EntryDraft } from '../stores/entry.svelte';
  import CounterEntry from './CounterEntry.svelte';
  import CustomerFinder from './CustomerFinder.svelte';
  import Dialog from './Dialog.svelte';

  // DESIGN.md §6.4: F2 from anywhere. The same two steps as the Khata
  // screen: type a name, then the amount with U or R and the check, so
  // quick entry is just as safe. Back (or Esc on an empty amount) returns
  // to the name.
  interface Props {
    onclose: () => void;
  }

  let { onclose }: Props = $props();
  const t = en.quick;
  const draft = new EntryDraft();
  let chosen = $state<CustomerRow | null>(null);
  let focusRequest = $state(0);

  function choose(r: CustomerRow): void {
    chosen = r;
    draft.setCustomer(r.id);
    queueMicrotask(() => (focusRequest += 1));
  }

  function back(): void {
    chosen = null;
    draft.setCustomer(null);
  }
</script>

<Dialog title={t.title} {onclose}>
  {#if chosen}
    <CounterEntry row={chosen} {draft} {focusRequest} onsaved={onclose} onleave={back} />
  {:else}
    <CustomerFinder label={t.customer} placeholder={t.customerPlaceholder} size="normal" onchoose={choose} />
  {/if}
</Dialog>
