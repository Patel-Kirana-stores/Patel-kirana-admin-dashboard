import { beforeEach, describe, expect, it, vi } from 'vitest';

const api = vi.hoisted(() => ({
  voiceStatus: vi.fn(),
  hear: vi.fn(),
  record: vi.fn(),
  select: vi.fn(),
  openFind: vi.fn(),
  error: vi.fn(),
  warning: vi.fn(),
}));

vi.mock('../api/voice', () => ({ voiceStatus: api.voiceStatus, hear: api.hear }));
vi.mock('../voice/recorder', () => ({ record: api.record }));
vi.mock('./khata.svelte', () => ({ khata: { select: api.select, openFind: api.openFind } }));
vi.mock('../feedback/toasts.svelte', () => ({ toasts: { error: api.error, warning: api.warning } }));

import { nav } from './nav.svelte';
import { MAX_MS, VoiceState } from './voice.svelte';

const ready = { ok: true, value: { ready: true, folder: 'C:\\shop\\voice' } };
const result = (over: object) => ({ text: 'Sunita 50 udhaar', customerId: '', query: 'Sunita', amount: '50', kind: 'udhaar', method: '', ...over });

function recording() {
  const rec = { stop: vi.fn(() => 'AAAA'), cancel: vi.fn() };
  api.record.mockResolvedValue(rec);
  return rec;
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.useRealTimers();
  api.voiceStatus.mockResolvedValue(ready);
});

describe('VoiceState', () => {
  it('listens, then fills in a sure customer for the check step', async () => {
    const rec = recording();
    api.hear.mockResolvedValue({ ok: true, value: result({ customerId: 'c2' }) });
    const v = new VoiceState();
    await v.toggle();
    expect(v.phase).toBe('listening');
    await v.toggle();
    expect(rec.stop).toHaveBeenCalled();
    expect(api.hear).toHaveBeenCalledWith('AAAA');
    expect(v.phase).toBe('idle');
    expect(nav.tab).toBe('khata');
    expect(api.select).toHaveBeenCalledWith('c2');
    expect(v.take()?.amount).toBe('50');
    expect(v.take()).toBeNull();
  });

  it('puts an unsure name in the search box', async () => {
    recording();
    api.hear.mockResolvedValue({ ok: true, value: result({ query: 'Ramesh', text: 'Ramesh 50' }) });
    const v = new VoiceState();
    await v.start();
    await v.finish();
    expect(api.select).not.toHaveBeenCalled();
    expect(v.query).toBe('Ramesh');
    expect(v.queryVersion).toBe(1);
    expect(api.openFind).toHaveBeenCalled();
    expect(api.warning).toHaveBeenCalledWith(expect.stringContaining('Ramesh 50'));
  });

  it('says where the voice folder goes when it is not installed', async () => {
    api.voiceStatus.mockResolvedValue({ ok: true, value: { ready: false, folder: 'C:\\shop\\voice' } });
    const v = new VoiceState();
    await v.toggle();
    expect(v.phase).toBe('idle');
    expect(api.record).not.toHaveBeenCalled();
    expect(api.error).toHaveBeenCalledWith(expect.any(String), expect.stringContaining('C:\\shop\\voice'));
  });

  it('explains a missing microphone', async () => {
    api.record.mockRejectedValue(new Error('NotAllowedError'));
    const v = new VoiceState();
    await v.start();
    expect(v.phase).toBe('idle');
    expect(api.error).toHaveBeenCalled();
  });

  it('shows the error when Go cannot understand the clip', async () => {
    recording();
    api.hear.mockResolvedValue({ ok: false, code: 'rule', rule: 'voice_nothing_heard' });
    const v = new VoiceState();
    await v.start();
    await v.finish();
    expect(v.phase).toBe('idle');
    expect(api.error).toHaveBeenCalled();
    expect(api.select).not.toHaveBeenCalled();
  });

  it('cancel throws the clip away without sending it', async () => {
    const rec = recording();
    const v = new VoiceState();
    await v.start();
    v.cancel();
    expect(rec.cancel).toHaveBeenCalled();
    expect(v.phase).toBe('idle');
    await v.finish();
    expect(api.hear).not.toHaveBeenCalled();
  });

  it('stops by itself at the longest clip', async () => {
    vi.useFakeTimers();
    recording();
    api.hear.mockResolvedValue({ ok: true, value: result({ customerId: 'c1' }) });
    const v = new VoiceState();
    await v.start();
    await vi.advanceTimersByTimeAsync(MAX_MS);
    expect(api.hear).toHaveBeenCalledTimes(1);
  });

  it('a status failure is shown and nothing records', async () => {
    api.voiceStatus.mockResolvedValue({ ok: false, code: 'locked' });
    const v = new VoiceState();
    await v.start();
    expect(api.record).not.toHaveBeenCalled();
    expect(api.error).toHaveBeenCalled();
  });
});
