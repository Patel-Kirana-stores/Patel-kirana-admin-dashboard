<script lang="ts">
  import { ICON_PATHS, type IconName } from '../icons';

  interface Props {
    name: IconName;
    /** a label makes the icon meaningful; without one it is decorative */
    label?: string;
    size?: 'row' | 'nav';
  }

  let { name, label, size = 'row' }: Props = $props();
</script>

<svg
  class="icon {size}"
  viewBox="0 0 24 24"
  role={label ? 'img' : undefined}
  aria-label={label}
  aria-hidden={label ? undefined : 'true'}
>
  {#each ICON_PATHS[name] as d (d)}<path {d} />{/each}
</svg>

<style>
  .icon {
    flex: none;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.75;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .row {
    width: var(--icon-row);
    height: var(--icon-row);
  }

  .nav {
    width: var(--icon-nav);
    height: var(--icon-nav);
  }
</style>
