// Voice entry (ADR 0011): F3 or the Speak button starts listening, F3,
// Enter or Done stops, and Go says what was heard. A sure customer opens
// their amount step filled in, at the check; otherwise the name goes in
// the search box. Nothing is saved without the usual Enter.
import { failureMessage } from '../api/errors';
import { hear, voiceStatus, type VoiceResult } from '../api/voice';
import { toasts } from '../feedback/toasts.svelte';
import { en } from '../i18n/en';
import { record, type Recording } from '../voice/recorder';
import { khata } from './khata.svelte';
import { nav } from './nav.svelte';

/** The longest clip, in ms; Go refuses longer. */
export const MAX_MS = 14_000;

export type Phase = 'idle' | 'listening' | 'thinking';

export class VoiceState {
  phase = $state<Phase>('idle');
  /** a filled-in entry waiting for the khata screen to open its customer */
  pending = $state<VoiceResult | null>(null);
  /** a heard name for the search box, and a counter so the same name lands twice */
  query = $state('');
  queryVersion = $state(0);
  private rec: Recording | null = null;
  private timer: ReturnType<typeof setTimeout> | undefined;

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
    try {
      this.rec = await record();
    } catch {
      toasts.error(en.voice.noMic, en.voice.noMicHint);
      return;
    }
    this.phase = 'listening';
    this.timer = setTimeout(() => void this.finish(), MAX_MS);
  }

  async finish(): Promise<void> {
    if (this.phase !== 'listening' || !this.rec) return;
    clearTimeout(this.timer);
    const audio = this.rec.stop();
    this.rec = null;
    this.phase = 'thinking';
    const r = await hear(audio);
    this.phase = 'idle';
    if (!r.ok) {
      toasts.error(failureMessage(r));
      return;
    }
    this.apply(r.value);
  }

  cancel(): void {
    clearTimeout(this.timer);
    this.rec?.cancel();
    this.rec = null;
    if (this.phase === 'listening') this.phase = 'idle';
  }

  apply(v: VoiceResult): void {
    nav.show('khata');
    if (v.customerId) {
      this.pending = v;
      void khata.select(v.customerId);
      return;
    }
    this.query = v.query;
    this.queryVersion += 1;
    khata.openFind();
    toasts.warning(en.voice.choose(v.text));
  }

  /** take hands the pending entry to the khata screen once. */
  take(): VoiceResult | null {
    const p = this.pending;
    this.pending = null;
    return p;
  }
}

export const voice = new VoiceState();
