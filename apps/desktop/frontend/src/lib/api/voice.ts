// Typed wrappers over the generated Voice service bindings (ADR 0011).
import { Voice } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import type { VoiceResult, VoiceStatus } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services';
import { call, type Result } from './result';

export type { VoiceResult, VoiceStatus };

export function voiceStatus(): Promise<Result<VoiceStatus>> {
  return call(() => Voice.Status());
}

/** hear sends one clip (16 kHz mono 16-bit, base64) to Go to understand. */
export function hear(audio: string): Promise<Result<VoiceResult>> {
  return call(() => Voice.Hear({ audio }));
}
