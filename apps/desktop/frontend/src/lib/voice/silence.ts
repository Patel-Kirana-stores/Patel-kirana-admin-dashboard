// Watches the microphone level so listening ends by itself: speech has
// started once the level stays well above the room's noise, and is over
// after a pause. Done, F3 and Enter still end it at any time.
import { SAMPLE_RATE } from './rate';

/** A pause this long after speaking ends the clip: a breath between two
 * entries is shorter. */
export const PAUSE_MS = 1400;
/** Nothing said for this long: stop and say so. */
export const NOTHING_MS = 8000;
/** The first moments learn how loud the room is. */
const LEARN_MS = 250;
/** Loud blocks needed before it counts as speech, not a cough or a click. */
const SPEECH_MS = 250;
/** The quietest level ever counted as speech, and the room noise allowed. */
const MIN_SPEECH = 0.012;
const MAX_FLOOR = 0.03;

export type Heard = 'listening' | 'done' | 'nothing';

export class SilenceWatch {
  private floor = 0;
  private elapsed = 0;
  private loudMs = 0;
  private quietMs = 0;
  private spoke = false;
  /** how loud this person speaks, so a quiet pause counts even when the
   * microphone turns the room noise up */
  private voice = 0;

  /** feed takes the next block of samples and says whether to stop. */
  feed(block: Float32Array): Heard {
    const ms = (block.length / SAMPLE_RATE) * 1000;
    let sum = 0;
    for (const s of block) sum += s * s;
    const level = Math.sqrt(sum / Math.max(block.length, 1));
    this.elapsed += ms;
    if (this.elapsed <= LEARN_MS) {
      this.floor = Math.min(MAX_FLOOR, Math.max(this.floor, level));
      return 'listening';
    }
    if (level > Math.max(MIN_SPEECH, this.floor * 3, this.voice * 0.25)) {
      this.voice = this.voice === 0 ? level : this.voice * 0.95 + level * 0.05;
      this.loudMs += ms;
      this.quietMs = 0;
      if (this.loudMs >= SPEECH_MS) this.spoke = true;
    } else {
      this.quietMs += ms;
      // The room gets quieter or louder (a fan, a passing bike): follow it.
      this.floor = Math.min(MAX_FLOOR, this.floor * 0.98 + level * 0.02);
    }
    if (this.spoke && this.quietMs >= PAUSE_MS) return 'done';
    if (!this.spoke && this.elapsed >= NOTHING_MS) return 'nothing';
    return 'listening';
  }
}
