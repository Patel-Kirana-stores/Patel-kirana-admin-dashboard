// Typed wrappers over the generated Voice service bindings (ADR 0011, 0012).
import { Events } from '@wailsio/runtime';
import { Voice } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type { CustomerRow, VoiceEntry as Entry, VoiceStatus } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type { VoiceStatus };

/** VoiceEntry is one entry heard; choices is never null. */
export type VoiceEntry = Omit<Entry, 'choices'> & { choices: CustomerRow[] };

export interface VoiceResult {
  text: string;
  engine: string;
  ms: number;
  entries: VoiceEntry[];
}

export function voiceStatus(): Promise<Result<VoiceStatus>> {
  return call(() => Voice.Status());
}

/** prepare gets the laptop model ready while the person speaks; nothing waits on it. */
export function prepare(): void {
  void Voice.Prepare().catch(() => undefined);
}

/** hear sends one clip (16 kHz mono 16-bit, base64) to Go to understand. */
export function hear(audio: string): Promise<Result<VoiceResult>> {
  return call(async () => {
    const r = await Voice.Hear({ audio });
    return { text: r.text, engine: r.engine, ms: r.ms, entries: (r.entries ?? []).map((e) => ({ ...e, choices: e.choices ?? [] })) };
  });
}

/** listen switches the wake-phrase ("PKS") listener on or off (ADR 0013). */
export function listen(on: boolean): Promise<Result<VoiceStatus>> {
  return call(() => Voice.Listen(on));
}

/** onWake calls back each time the wake phrase ("PKS") is heard; returns the unsubscribe. */
export function onWake(callback: () => void): () => void {
  return Events.On('voice:wake', () => { callback(); });
}

export function connectVoice(account: string, token: string): Promise<Result<VoiceStatus>> {
  return call(() => Voice.Connect({ account, token }));
}

export function disconnectVoice(): Promise<Result<VoiceStatus>> {
  return call(() => Voice.Disconnect());
}
