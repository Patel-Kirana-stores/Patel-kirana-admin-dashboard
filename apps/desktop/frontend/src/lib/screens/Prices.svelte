<script lang="ts">
  import Card from '../components/Card.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import SearchBox from '../components/SearchBox.svelte';
  import { en } from '../i18n/en';
  import { nav } from '../stores/nav.svelte';

  let query = $state('');
</script>

<Card>
  <SearchBox
    bind:value={query}
    size="large"
    label={en.prices.searchLabel}
    placeholder={en.prices.searchPlaceholder}
    focusRequest={nav.focusSearchRequest}
    autofocus
  />
  <EmptyState text={en.prices.empty} />
</Card>
