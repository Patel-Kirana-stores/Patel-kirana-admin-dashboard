<script lang="ts">
  interface Props {
    message: string;
  }

  let { message }: Props = $props();
</script>

<div class="banner" role="alert">{message}</div>

<style>
  .banner {
    padding: var(--space-3) var(--space-6);
    background: var(--danger-bg);
    color: var(--danger);
    border-bottom: var(--border-width) solid var(--border);
  }
</style>
