<script lang="ts">
  import mark from '../../assets/logo-mark.svg';
  import { en } from '../i18n/en';
</script>

<div class="logo">
  <img src={mark} alt={en.brand} width="32" height="32" />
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
    color: var(--text-primary);
  }

  .tag {
    font: var(--type-label);
    color: var(--text-muted);
  }
</style>
