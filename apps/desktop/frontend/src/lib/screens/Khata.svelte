<script lang="ts">
  import Card from '../components/Card.svelte';
  import EmptyState from '../components/EmptyState.svelte';
  import PageHeader from '../components/PageHeader.svelte';
  import SearchBox from '../components/SearchBox.svelte';
  import { en } from '../i18n/en';
  import { nav } from '../stores/nav.svelte';

  let query = $state('');
</script>

<div class="page">
  <PageHeader title={en.khata.title} subtitle={en.khata.subtitle} />
  <div class="columns">
    <Card heading={en.khata.customersHeading}>
      <SearchBox
        bind:value={query}
        label={en.khata.searchLabel}
        placeholder={en.khata.searchPlaceholder}
        focusRequest={nav.focusSearchRequest}
      />
      <EmptyState text={en.khata.noCustomers} />
    </Card>
    <Card>
      <EmptyState text={en.khata.pickCustomer} />
    </Card>
  </div>
</div>

<style>
  .page {
    display: grid;
    gap: var(--space-6);
  }

  .columns {
    display: grid;
    grid-template-columns: var(--khata-list-width) minmax(0, 1fr);
    gap: var(--space-6);
    align-items: start;
  }
</style>
