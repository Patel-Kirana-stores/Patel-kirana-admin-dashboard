<script lang="ts">
  import type { EntryWarning } from '../api/khata';
  import { en } from '../i18n/en';
  import Icon from './Icon.svelte';

  // The reasons to look twice at an entry, worded from Go's warning codes.
  interface Props {
    warnings: EntryWarning[];
  }

  let { warnings }: Props = $props();
  const w = en.khata.warnings;

  function text(x: EntryWarning): string {
    switch (x.code) {
      case 'duplicate':
        return w.duplicate(x.minutes, x.by);
      case 'unusual':
        return w.unusual(x.typical);
      case 'large':
        return w.large;
      case 'over_limit':
        return w.over_limit(x.limit);
      case 'advance':
        return w.advance(x.advance);
      case 'paise':
        return w.paise;
      default:
        return '';
    }
  }
</script>

<ul class="warnings">
  {#each warnings as x (x.code)}
    <li><Icon name="warning" /><span>{text(x)}</span></li>
  {/each}
</ul>

<style>
  .warnings {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
    font: var(--type-label);
    color: var(--warning);
  }

  li {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
  }

  li :global(svg) {
    flex: none;
  }
</style>
