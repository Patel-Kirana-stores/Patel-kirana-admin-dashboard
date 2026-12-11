<script lang="ts">
  import { en } from '../i18n/en';
</script>

<!-- Column labels for the product table; the rows carry their own names. -->
<div class="head" aria-hidden="true">
  <span>{en.prices.columns.product}</span>
  <span>{en.prices.columns.size}</span>
  <span>{en.prices.columns.checked}</span>
  <span class="num">{en.prices.columns.price}</span>
  <span></span>
</div>

<style>
  .head {
    display: grid;
    grid-template-columns: var(--table-columns);
    gap: var(--space-4);
    padding: var(--space-2) var(--space-6);
    border-top: var(--border-width) solid var(--border);
    border-bottom: var(--border-width) solid var(--border);
    background: var(--surface-sunken);
    font: var(--type-caps);
    letter-spacing: var(--tracking-caps);
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .num {
    text-align: right;
  }
</style>
