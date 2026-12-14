import { describe, expect, it } from 'vitest';
import { encode } from './recorder';

describe('encode', () => {
  it('turns float samples into 16-bit little-endian PCM', () => {
    const b64 = encode([new Float32Array([0, 1, -1]), new Float32Array([2, 0.5])]);
    const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
    const view = new DataView(bytes.buffer);
    expect(bytes.length).toBe(10);
    expect([0, 2, 4, 6, 8].map((i) => view.getInt16(i, true))).toEqual([0, 32767, -32768, 32767, 16383]);
  });

  it('handles nothing recorded', () => {
    expect(encode([])).toBe('');
  });
});
