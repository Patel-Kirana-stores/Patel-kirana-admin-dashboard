<script lang="ts">
  import { account, type AccountView } from '../api/access';
  import { failureMessage } from '../api/errors';
  import { toasts } from '../feedback/toasts.svelte';
  import { formatWhen } from '../format';
  import { settingsText } from '../i18n/settings';
  import { session } from '../stores/session.svelte';
  import AccountDialog from './AccountDialog.svelte';
  import Button from './Button.svelte';
  import Card from './Card.svelte';
  import MakeKeyDialog from './MakeKeyDialog.svelte';
  import PasswordDialog from './PasswordDialog.svelte';

  interface Props {
    /** after a change that writes to the security log */
    onchange?: () => void;
  }

  let { onchange }: Props = $props();
  const t = settingsText;
  let view = $state<AccountView | null>(null);
  let open = $state<'details' | 'password' | 'key' | null>(null);

  $effect(() => {
    void account().then((r) => {
      if (r.ok) view = r.value;
      else toasts.error(failureMessage(r));
    });
  });
</script>

<Card heading={t.account}>
  <p class="intro">{t.accountHint}</p>
  {#if view}
    <dl>
      <dt>{t.name}</dt><dd>{view.name}</dd>
      <dt>{t.login}</dt><dd>{view.login}</dd>
      <dt>{t.email}</dt><dd class:muted={!view.email}>{view.email || t.noEmail}</dd>
      <dt>{t.session}</dt><dd>{formatWhen(view.sessionEnds)}</dd>
      <dt>{t.recovery}</dt><dd class:muted={!view.recoveryMade}>{view.recoveryMade ? t.recoveryMade(formatWhen(view.recoveryMade)) : t.recoveryNone}</dd>
    </dl>
  {/if}
  <div class="buttons">
    <Button small icon="pencil" disabled={!view} onclick={() => { open = 'details'; }}>{t.editAccount}</Button>
    <Button small icon="key" onclick={() => { open = 'password'; }}>{t.changePassword}</Button>
    <Button small icon="key" onclick={() => { open = 'key'; }}>{t.newKey}</Button>
    <Button small variant="ghost" icon="logout" onclick={() => void session.signOut()}>{t.signOut}</Button>
  </div>
</Card>

{#if open === 'details' && view}
  <AccountDialog
    {view}
    onclose={() => { open = null; }}
    onsaved={(v: AccountView) => { view = v; open = null; toasts.success(t.toasts.accountSaved); onchange?.(); }}
  />
{:else if open === 'key'}
  <MakeKeyDialog onclose={() => { open = null; }} onmade={(k: string) => { open = null; session.keyMade(k); void account().then((r) => { if (r.ok) view = r.value; }); onchange?.(); }} />
{:else if open === 'password'}
  <PasswordDialog onclose={() => { open = null; }} onsaved={() => { open = null; toasts.success(t.toasts.passwordChanged); onchange?.(); }} />
{/if}

<style>
  .intro {
    margin: 0;
    color: var(--text-secondary);
  }

  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-2) var(--space-6);
    margin: 0;
  }

  dt {
    color: var(--text-secondary);
  }

  dd {
    margin: 0;
    font-weight: var(--weight-medium);
    overflow-wrap: anywhere;
  }

  .muted {
    font-weight: var(--weight-regular);
    color: var(--text-muted);
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
</style>
