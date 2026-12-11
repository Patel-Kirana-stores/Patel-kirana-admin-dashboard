<script lang="ts">
  import mark from '../../assets/logo-mark.svg';
  import { en } from '../i18n/en';
</script>

<div class="logo">
  <img src={mark} alt={en.brand} width="36" height="36" />
  <p class="wordmark" aria-hidden="true"><span class="name">{en.brandName}</span> <span class="tag">{en.brandTag}</span></p>
</div>

<style>
  .logo {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }

  img {
    width: var(--logo-size);
    height: var(--logo-size);
    border-radius: var(--radius);
  }

  .wordmark {
    display: grid;
    margin: 0;
  }

  .name {
    font: var(--type-wordmark);
    letter-spacing: -0.01em;
    color: var(--brand-900);
  }

  .tag {
    font: var(--type-caps);
    letter-spacing: 0.22em;
    text-transform: uppercase;
    color: var(--accent-text);
  }
</style>
