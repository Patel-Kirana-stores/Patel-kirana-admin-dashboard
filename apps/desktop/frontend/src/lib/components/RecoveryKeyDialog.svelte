<script lang="ts">
  import { settingsText } from '../i18n/settings';
  import Button from './Button.svelte';
  import Dialog from './Dialog.svelte';

  interface Props {
    /** the key, shown only this once */
    code: string;
    onclose: () => void;
  }

  let { code, onclose }: Props = $props();
  const t = settingsText.keyDialog;
  let written = $state(false);
  let copied = $state(false);

  async function copy(): Promise<void> {
    try {
      await navigator.clipboard.writeText(code);
      copied = true;
    } catch {
      copied = false; // the key is on screen to write down either way
    }
  }
</script>

<Dialog title={t.title} size="small" {onclose}>
  <div class="stack">
    <p>{t.intro}</p>
    <output class="recovery-key">{code}</output>
    <label><input type="checkbox" bind:checked={written} /> {t.written}</label>
    <div class="actions">
      <Button small onclick={() => void copy()}>{copied ? t.copied : t.copy}</Button>
      <Button variant="primary" icon="key" disabled={!written} onclick={onclose}>{t.done}</Button>
    </div>
  </div>
</Dialog>
