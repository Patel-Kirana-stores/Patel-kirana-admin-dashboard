<script lang="ts">
  import mark from '../../assets/logo-mark.svg';
  import { en } from '../i18n/en';

  // The brown half of the sign-in and setup screens (DESIGN.md §6.1).
</script>

<aside class="panel">
  <img src={mark} alt="" width="56" height="56" />
  <div class="words">
    <p class="name">{en.brand}</p>
    <p class="tag">{en.signIn.tagline}</p>
  </div>
</aside>

<style>
  .panel {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    padding: var(--space-8);
    background: var(--brand-700);
    color: var(--text-on-brand);
  }

  img {
    width: var(--signin-mark-size);
    height: var(--signin-mark-size);
    border-radius: var(--radius-lg);
    box-shadow: 0 0 0 1px var(--brand-500);
  }

  .words {
    display: grid;
    gap: var(--space-2);
  }

  p {
    margin: 0;
  }

  .name {
    font: var(--type-hero);
  }

  .tag {
    color: var(--brand-200);
  }
</style>
