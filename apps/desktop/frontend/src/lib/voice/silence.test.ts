import { describe, expect, it } from 'vitest';
import { NOTHING_MS, PAUSE_MS, SilenceWatch, type Heard } from './silence';

// 128 samples at 16 kHz: 8 ms, the size the AudioWorklet hands over.
const block = (level: number) => new Float32Array(128).fill(level);
const feed = (w: SilenceWatch, level: number, ms: number): Heard[] => Array.from({ length: Math.ceil(ms / 8) }, () => w.feed(block(level)));

describe('SilenceWatch', () => {
  it('stops after speech and then a pause', () => {
    const w = new SilenceWatch();
    feed(w, 0.003, 300);
    expect(feed(w, 0.2, 1500)).not.toContain('done');
    const pause = feed(w, 0.003, PAUSE_MS + 16);
    expect(pause.at(-1)).toBe('done');
    expect(pause.slice(0, -3)).not.toContain('done');
  });

  it('a short breath between entries does not stop it', () => {
    const w = new SilenceWatch();
    feed(w, 0.003, 300);
    feed(w, 0.2, 1000);
    expect(feed(w, 0.003, 700)).not.toContain('done');
    expect(feed(w, 0.2, 1000)).not.toContain('done');
  });

  it('a click is not speech', () => {
    const w = new SilenceWatch();
    feed(w, 0.003, 300);
    feed(w, 0.5, 40);
    expect(feed(w, 0.003, PAUSE_MS + 100)).not.toContain('done');
  });

  it('says so when nothing is said', () => {
    const w = new SilenceWatch();
    expect(feed(w, 0.004, NOTHING_MS + 16)).toContain('nothing');
  });

  it('a noisy shop needs louder speech, but still hears it', () => {
    const w = new SilenceWatch();
    feed(w, 0.02, 300);
    expect(feed(w, 0.04, 2000)).not.toContain('done');
    feed(w, 0.15, 800);
    expect(feed(w, 0.02, PAUSE_MS + 16)).toContain('done');
  });

  it('stops even when the microphone turns the room noise up in the pause', () => {
    const w = new SilenceWatch();
    feed(w, 0.003, 300);
    feed(w, 0.2, 1500);
    expect(feed(w, 0.035, PAUSE_MS + 16)).toContain('done');
  });

  it('starting to speak at once still works', () => {
    const w = new SilenceWatch();
    feed(w, 0.2, 1500);
    expect(feed(w, 0.003, PAUSE_MS + 16)).toContain('done');
  });
});
