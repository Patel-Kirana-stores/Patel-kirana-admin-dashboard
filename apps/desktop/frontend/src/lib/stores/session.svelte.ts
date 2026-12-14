// The sign-in state (PRD F5): first-run setup, signed out, signed in. Go is
// the authority: the session lasts at most 15 days and ends after 7 days
// unused, Go refuses every call once it ends, and call() tells this store.
import { accessState, recover as recoverCall, setup as setupCall, signIn as signInCall, signOut as signOutCall, type SetupForm } from '../api/access';
import { onLocked, type Failure } from '../api/result';
import { toasts } from '../feedback/toasts.svelte';
import { en, type ErrorCode } from '../i18n/en';
import { me, type Person } from './me.svelte';

export type Status = 'loading' | 'setup' | 'signedOut' | 'signedIn';

export class Session {
  status = $state<Status>('loading');
  /** the last session ended by age; the sign-in screen says so */
  expired = $state(false);
  failure = $state<ErrorCode | null>(null);
  /** bumped on every sign-in, so screens reload their data */
  generation = $state(0);
  /** a recovery key exists; when not, the app offers to make one */
  hasRecoveryKey = $state(true);
  /** a new recovery key to show once, then forget */
  newKey = $state<string | null>(null);

  constructor() {
    onLocked(() => {
      if (this.status === 'signedIn') {
        this.signedOut(en.signIn.expiredToast);
        this.expired = true;
      }
    });
  }

  async load(): Promise<void> {
    const r = await accessState();
    if (!r.ok) {
      this.failure = r.code;
      return;
    }
    this.failure = null;
    this.expired = r.value.expired;
    this.hasRecoveryKey = r.value.hasRecoveryKey;
    if (r.value.needsSetup) this.status = 'setup';
    else if (r.value.me) this.signedIn(r.value.me);
    else this.status = 'signedOut';
  }

  async setup(f: SetupForm): Promise<Failure | null> {
    const r = await setupCall(f);
    if (!r.ok) return r;
    this.signedIn(r.value.me);
    this.keyMade(r.value.recoveryKey);
    toasts.success(en.setup.done(r.value.me.name));
    return null;
  }

  /** recover sets a new password with the recovery key and signs in. */
  async recover(key: string, password: string, confirm: string): Promise<Failure | null> {
    const r = await recoverCall(key, password, confirm);
    if (!r.ok) return r;
    this.expired = false;
    this.signedIn(r.value.me);
    this.keyMade(r.value.recoveryKey);
    toasts.success(en.signIn.welcome(r.value.me.name));
    return null;
  }

  /** keyMade shows a new recovery key once. */
  keyMade(key: string): void {
    this.hasRecoveryKey = true;
    this.newKey = key;
  }

  keyShown(): void {
    this.newKey = null;
  }

  async signIn(login: string, password: string): Promise<Failure | null> {
    const r = await signInCall(login, password);
    if (!r.ok) return r;
    this.expired = false;
    this.signedIn(r.value);
    toasts.success(en.signIn.welcome(r.value.name));
    return null;
  }

  /** signOut ends the session now (the Sign out button or Ctrl+L). */
  async signOut(): Promise<void> {
    const r = await signOutCall();
    if (!r.ok) {
      toasts.error(en.errors[r.code]);
      return;
    }
    this.signedOut(en.signIn.signedOutToast);
  }

  private signedIn(m: Person): void {
    me.set(m);
    this.status = 'signedIn';
    this.generation += 1;
  }

  private signedOut(message: string): void {
    me.set(null);
    this.status = 'signedOut';
    toasts.show({ tone: 'info', text: message });
  }
}

export const session = new Session();
