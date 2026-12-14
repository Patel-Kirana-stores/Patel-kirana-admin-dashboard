// Voice entry (ADR 0011, 0012): F3 or Speak starts listening, F3, Enter or
// Done stops, and Go says what was heard. One entry for a sure customer
// opens their check step filled in; anything else (several entries, two
// Rameshes, a new name) opens the check list. Nothing saves without the
// person confirming.
import { failureMessage } from '../api/errors';
import { hear, listen, onWake, prepare, voiceStatus, type VoiceResult } from '../api/voice';
import { toasts } from '../feedback/toasts.svelte';
import { en } from '../i18n/en';
import { VoiceCheck } from '../voice/check.svelte';
import { chime } from '../voice/chime';
import { record, type Recording } from '../voice/recorder';
import { khata } from './khata.svelte';
import { nav } from './nav.svelte';
import type { VoiceEntry } from '../api/voice';

/** The longest clip, in seconds; Go refuses longer. Listening normally
 * ends at the first pause. */
export const MAX_SECONDS = 29;

/** Where the wake-phrase choice is kept on this laptop. */
export const WAKE_KEY = 'pks.voice.wake';

export type Phase = 'idle' | 'listening' | 'thinking';

export class VoiceState {
  phase = $state<Phase>('idle');
  /** seconds spent listening, or understanding */
  seconds = $state(0);
  /** how long understanding should take, for the progress bar */
  expect = $state(3);
  cloud = $state(false);
  /** a filled-in entry waiting for the khata screen to open its customer */
  pending = $state<VoiceEntry | null>(null);
  /** entries to check before saving */
  check = $state<VoiceCheck | null>(null);
  /** listening for the wake phrase ("PKS") */
  wake = $state(false);
  private rec: Recording | null = null;
  private timer: ReturnType<typeof setInterval> | undefined;
  private unsubscribe: (() => void) | null = null;

  /** wanted is the owner's choice for the wake phrase; on unless switched off. */
  get wanted(): boolean {
    return localStorage.getItem(WAKE_KEY) !== 'off';
  }

  /** arm starts listening for the wake phrase ("PKS") after sign-in, if wanted. */
  async arm(): Promise<void> {
    this.unsubscribe ??= onWake(() => void this.woken());
    const r = await listen(this.wanted);
    this.wake = r.ok && r.value.wake;
  }

  /** disarm stops listening for the wake phrase ("PKS") (sign-out). */
  async disarm(): Promise<void> {
    this.unsubscribe?.();
    this.unsubscribe = null;
    this.wake = false;
    await listen(false);
  }

  /** setWanted saves the owner's choice and applies it. */
  async setWanted(on: boolean): Promise<void> {
    localStorage.setItem(WAKE_KEY, on ? 'on' : 'off');
    await this.arm();
  }

  /** woken starts listening when the wake phrase was said and nothing else is open. */
  async woken(): Promise<void> {
    if (this.phase !== 'idle' || this.check || document.querySelector('dialog[open]')) return;
    await chime();
    await this.start();
  }

  /** toggle starts listening, or finishes when already listening. */
  async toggle(): Promise<void> {
    if (this.phase === 'listening') await this.finish();
    else if (this.phase === 'idle') await this.start();
  }

  async start(): Promise<void> {
    if (this.phase !== 'idle') return;
    const st = await voiceStatus();
    if (!st.ok) {
      toasts.error(failureMessage(st));
      return;
    }
    if (!st.value.ready) {
      toasts.error(en.voice.notInstalled, en.voice.notInstalledHint(st.value.folder));
      return;
    }
    this.cloud = st.value.cloud;
    if (!this.cloud) prepare();
    try {
      this.rec = await record({
        onpause: () => void this.finish(),
        onnothing: () => {
          this.cancel();
          toasts.warning(en.voice.nothingSaid);
        },
      });
    } catch {
      toasts.error(en.voice.noMic, en.voice.noMicHint);
      return;
    }
    this.phase = 'listening';
    this.count(() => {
      if (this.seconds >= MAX_SECONDS) void this.finish();
    });
  }

  async finish(): Promise<void> {
    if (this.phase !== 'listening' || !this.rec) return;
    const audio = this.rec.stop();
    this.rec = null;
    // The laptop model takes about a second per second of speech on top
    // of a fixed start; Cloudflare takes a moment whatever the length.
    this.expect = this.cloud ? 3 : Math.round(8 + this.seconds * 0.8);
    this.phase = 'thinking';
    this.count();
    const r = await hear(audio);
    this.stopCount();
    this.phase = 'idle';
    if (!r.ok) {
      toasts.error(failureMessage(r));
      return;
    }
    this.apply(r.value);
  }

  cancel(): void {
    this.stopCount();
    this.rec?.cancel();
    this.rec = null;
    if (this.phase === 'listening') this.phase = 'idle';
  }

  apply(v: VoiceResult): void {
    const [first, ...rest] = v.entries;
    if (!first) {
      toasts.warning(en.voice.nothing(v.text));
      return;
    }
    nav.show('khata');
    if (rest.length === 0 && first.customerId && first.amount && first.kind) {
      this.pending = first;
      void khata.select(first.customerId);
      return;
    }
    this.check = new VoiceCheck(v.text, v.entries);
  }

  closeCheck(): void {
    this.check = null;
    nav.focusSearch();
  }

  /** take hands the pending entry to the khata screen once. */
  take(): VoiceEntry | null {
    const p = this.pending;
    this.pending = null;
    return p;
  }

  private count(each?: () => void): void {
    this.stopCount();
    this.seconds = 0;
    this.timer = setInterval(() => {
      this.seconds += 1;
      each?.();
    }, 1000);
  }

  private stopCount(): void {
    clearInterval(this.timer);
    this.timer = undefined;
  }
}

export const voice = new VoiceState();
