// Records the microphone at 16 kHz mono for the speech engine. Audio stays
// in this window until it is handed to Go; nothing goes on the network.

import { SAMPLE_RATE } from './rate';
import { SilenceWatch } from './silence';

export { SAMPLE_RATE };

const WORKLET = `registerProcessor('pks-capture', class extends AudioWorkletProcessor {
  process(inputs) {
    const ch = inputs[0] && inputs[0][0];
    if (ch) this.port.postMessage(ch.slice(0));
    return true;
  }
});`;

export interface Recording {
  /** stop ends the recording and returns the clip for Go */
  stop(): string;
  /** cancel ends the recording and throws the clip away */
  cancel(): void;
}

export interface Listeners {
  /** the person spoke, then paused: time to stop */
  onpause?: () => void;
  /** nothing was said at all */
  onnothing?: () => void;
}

export async function record(on: Listeners = {}): Promise<Recording> {
  const stream = await navigator.mediaDevices.getUserMedia({
    audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true, autoGainControl: true },
  });
  const ctx = new AudioContext({ sampleRate: SAMPLE_RATE });
  const source = ctx.createMediaStreamSource(stream);
  // The worklet copies each block of samples to this window. It is built
  // from a string so it ships inside the app's own bundle.
  const url = URL.createObjectURL(new Blob([WORKLET], { type: 'text/javascript' }));
  try {
    await ctx.audioWorklet.addModule(url);
  } finally {
    URL.revokeObjectURL(url);
  }
  const node = new AudioWorkletNode(ctx, 'pks-capture');
  const chunks: Float32Array[] = [];
  const watch = new SilenceWatch();
  let told = false;
  node.port.onmessage = (e: MessageEvent<Float32Array>) => {
    chunks.push(e.data);
    const heard = watch.feed(e.data);
    if (told || heard === 'listening') return;
    told = true;
    if (heard === 'done') on.onpause?.();
    else on.onnothing?.();
  };
  source.connect(node);
  const end = (): void => {
    node.port.onmessage = null;
    node.disconnect();
    source.disconnect();
    for (const t of stream.getTracks()) t.stop();
    void ctx.close();
  };
  return {
    stop() {
      end();
      return encode(chunks);
    },
    cancel: end,
  };
}

/** encode turns float samples into 16-bit little-endian PCM in base64. */
export function encode(chunks: Float32Array[]): string {
  let n = 0;
  for (const c of chunks) n += c.length;
  const bytes = new Uint8Array(n * 2);
  const view = new DataView(bytes.buffer);
  let i = 0;
  for (const c of chunks) {
    for (const s of c) {
      const v = Math.max(-1, Math.min(1, s));
      view.setInt16(i, v < 0 ? v * 0x8000 : v * 0x7fff, true);
      i += 2;
    }
  }
  let bin = '';
  for (let j = 0; j < bytes.length; j += 0x8000) {
    bin += String.fromCharCode(...bytes.subarray(j, j + 0x8000));
  }
  return btoa(bin);
}
