// The lock screen's state (PRD F5): first-run setup, locked, unlocked, and
// the idle timer. Go is the authority: it refuses every call once locked,
// and call() tells this store when that happens.
import { lock as lockCall, lockState, setup as setupCall, unlock as unlockCall, type PersonPick } from '../api/people';
import { onLocked, type Failure } from '../api/result';
import { toasts } from '../feedback/toasts.svelte';
import { en, type ErrorCode } from '../i18n/en';
import { me, type Person } from './me.svelte';

export type Status = 'loading' | 'setup' | 'locked' | 'unlocked';

/** Timers are injectable so tests drive the idle clock. */
export interface Timers {
  set: (fn: () => void, ms: number) => number;
  clear: (id: number) => void;
}

const browserTimers: Timers = {
  set: (fn, ms) => window.setTimeout(fn, ms),
  clear: (id) => {
    window.clearTimeout(id);
  },
};

export class Session {
  status = $state<Status>('loading');
  people = $state<PersonPick[]>([]);
  autoLock = $state(10);
  failure = $state<ErrorCode | null>(null);
  /** bumped on every unlock, so screens reload their data */
  generation = $state(0);
  private idle: number | null = null;

  constructor(private timers: Timers = browserTimers) {
    onLocked(() => {
      if (this.status === 'unlocked') this.locked(en.unlock.idleToast);
    });
  }

  async load(): Promise<void> {
    const r = await lockState();
    if (!r.ok) {
      this.failure = r.code;
      return;
    }
    this.failure = null;
    this.people = r.value.people;
    this.autoLock = r.value.autoLock;
    if (r.value.needsSetup) {
      this.status = 'setup';
    } else if (r.value.me) {
      this.signedIn(r.value.me);
    } else {
      this.status = 'locked';
    }
  }

  async setup(name: string, pin: string, confirm: string): Promise<Failure | null> {
    const r = await setupCall(name, pin, confirm);
    if (!r.ok) return r;
    this.signedIn(r.value);
    await this.load();
    return null;
  }

  async unlock(personId: string, pin: string): Promise<Failure | null> {
    const r = await unlockCall(personId, pin);
    if (!r.ok) return r;
    this.signedIn(r.value);
    toasts.success(en.unlock.welcome(r.value.name));
    return null;
  }

  /** lock signs out now (the Lock button or Ctrl+L). */
  async lock(): Promise<void> {
    await lockCall();
    this.locked(en.unlock.lockedToast);
    await this.load();
  }

  /** touch restarts the idle timer; the app calls it on every key or click. */
  touch(): void {
    if (this.status !== 'unlocked') return;
    if (this.idle !== null) this.timers.clear(this.idle);
    this.idle = this.timers.set(() => {
      void this.idleOut();
    }, this.autoLock * 60_000);
  }

  setAutoLock(minutes: number): void {
    this.autoLock = minutes;
    this.touch();
  }

  private async idleOut(): Promise<void> {
    if (this.status !== 'unlocked') return;
    await lockCall();
    this.locked(en.unlock.idleToast);
  }

  private signedIn(m: Person): void {
    me.set(m);
    this.status = 'unlocked';
    this.generation += 1;
    this.touch();
  }

  private locked(message: string): void {
    if (this.idle !== null) this.timers.clear(this.idle);
    this.idle = null;
    me.set(null);
    this.status = 'locked';
    toasts.show({ tone: 'info', text: message });
  }
}

export const session = new Session();
