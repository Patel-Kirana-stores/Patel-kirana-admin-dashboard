// A short soft tone that says "listening now", after the wake phrase. It ends
// before recording starts, so the recording doesn't hear it.

export async function chime(): Promise<void> {
  try {
    const ctx = new AudioContext();
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.frequency.value = 880;
    gain.gain.setValueAtTime(0.0001, ctx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.15, ctx.currentTime + 0.02);
    gain.gain.exponentialRampToValueAtTime(0.0001, ctx.currentTime + 0.18);
    osc.connect(gain).connect(ctx.destination);
    osc.start();
    osc.stop(ctx.currentTime + 0.2);
    await new Promise((r) => setTimeout(r, 250));
    await ctx.close();
  } catch {
    // No sound device: listening still starts; the bar shows it.
  }
}
