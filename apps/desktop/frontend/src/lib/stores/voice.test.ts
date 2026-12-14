import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const api = vi.hoisted(() => ({
  voiceStatus: vi.fn(),
  hear: vi.fn(),
  prepare: vi.fn(),
  listen: vi.fn(),
  onWake: vi.fn(),
  chime: vi.fn(),
  record: vi.fn(),
  select: vi.fn(),
  error: vi.fn(),
  warning: vi.fn(),
}));

vi.mock('../api/voice', () => ({ voiceStatus: api.voiceStatus, hear: api.hear, prepare: api.prepare, listen: api.listen, onWake: api.onWake }));
vi.mock('../voice/chime', () => ({ chime: api.chime }));
vi.mock('../voice/recorder', () => ({ record: api.record }));
vi.mock('./khata.svelte', () => ({ khata: { select: api.select } }));
vi.mock('../feedback/toasts.svelte', () => ({ toasts: { error: api.error, warning: api.warning } }));

import type { VoiceEntry } from '../api/voice';
import { nav } from './nav.svelte';
import { MAX_SECONDS, VoiceState } from './voice.svelte';

const status = (over: object = {}) => ({ ok: true, value: { ready: true, laptop: true, cloud: true, account: 'cdef', folder: 'C:\\shop\\voice', ...over } });
const row = (id: string, name: string) => ({ id, name, phone: '', note: '', balance: '₹0', state: 'settled', dueDays: 0, overLimit: false, limit: '', active: true });
const entry = (over: Partial<VoiceEntry> = {}): VoiceEntry => ({ customerId: '', query: 'Sunita', amount: '50', kind: 'udhaar', method: '', choices: [], ...over });
const heard = (entries: VoiceEntry[], text = 'Sunita 50 udhaar') => ({ ok: true, value: { text, engine: 'cloud', ms: 900, entries } });

function recording() {
  const rec = { stop: vi.fn(() => 'AAAA'), cancel: vi.fn() };
  api.record.mockResolvedValue(rec);
  return rec;
}

beforeEach(() => {
  vi.clearAllMocks();
  api.voiceStatus.mockResolvedValue(status());
});

afterEach(() => {
  vi.useRealTimers();
});

describe('VoiceState', () => {
  it('listens, then opens a sure customer at the check step', async () => {
    const rec = recording();
    api.hear.mockResolvedValue(heard([entry({ customerId: 'c2', choices: [row('c2', 'Sunita Sharma')] })]));
    const v = new VoiceState();
    await v.toggle();
    expect(v.phase).toBe('listening');
    expect(api.prepare).not.toHaveBeenCalled();
    await v.toggle();
    expect(rec.stop).toHaveBeenCalled();
    expect(api.hear).toHaveBeenCalledWith('AAAA');
    expect(v.phase).toBe('idle');
    expect(nav.tab).toBe('khata');
    expect(api.select).toHaveBeenCalledWith('c2');
    expect(v.check).toBeNull();
    expect(v.take()?.amount).toBe('50');
    expect(v.take()).toBeNull();
  });

  it('opens the check list for two Rameshes, a new name, or several entries', () => {
    const v = new VoiceState();
    v.apply(heard([entry({ query: 'Ramesh', choices: [row('c1', 'Ramesh Kumar'), row('c3', 'Ramesh Patel')] })]).value);
    expect(v.check?.rows[0]?.choices).toHaveLength(2);
    expect(api.select).not.toHaveBeenCalled();
    v.apply(heard([entry({ query: 'Mohan' })]).value);
    expect(v.check?.rows[0]?.customer).toBeNull();
    v.apply(heard([entry({ customerId: 'c2', choices: [row('c2', 'Sunita')] }), entry({ customerId: 'c1', choices: [row('c1', 'Ramesh')] })]).value);
    expect(v.check?.rows.map((r) => r.customer?.id)).toEqual(['c2', 'c1']);
    v.closeCheck();
    expect(v.check).toBeNull();
  });

  it('a sure customer with no amount still goes to the check list', () => {
    const v = new VoiceState();
    v.apply(heard([entry({ customerId: 'c2', amount: '', choices: [row('c2', 'Sunita')] })]).value);
    expect(v.check?.rows).toHaveLength(1);
  });

  it('says so when it heard no name or amount', () => {
    const v = new VoiceState();
    v.apply(heard([], 'hello').value);
    expect(api.warning).toHaveBeenCalledWith(expect.stringContaining('hello'));
    expect(v.check).toBeNull();
  });

  it('warms the laptop model when Cloudflare is not connected', async () => {
    api.voiceStatus.mockResolvedValue(status({ cloud: false }));
    recording();
    const v = new VoiceState();
    await v.start();
    expect(api.prepare).toHaveBeenCalled();
    v.cancel();
  });

  it('says how to set it up when neither way is ready', async () => {
    api.voiceStatus.mockResolvedValue(status({ ready: false, cloud: false, laptop: false }));
    const v = new VoiceState();
    await v.toggle();
    expect(v.phase).toBe('idle');
    expect(api.record).not.toHaveBeenCalled();
    expect(api.error).toHaveBeenCalledWith(expect.any(String), expect.stringContaining('C:\\shop\\voice'));
  });

  it('explains a missing microphone, a failed status and a failed clip', async () => {
    api.record.mockRejectedValue(new Error('NotAllowedError'));
    const v = new VoiceState();
    await v.start();
    expect(v.phase).toBe('idle');
    api.voiceStatus.mockResolvedValue({ ok: false, code: 'locked' });
    await v.start();
    recording();
    api.voiceStatus.mockResolvedValue(status());
    api.hear.mockResolvedValue({ ok: false, code: 'rule', rule: 'voice_cloud_unreachable' });
    await v.start();
    await v.finish();
    expect(api.error).toHaveBeenCalledTimes(3);
    expect(api.select).not.toHaveBeenCalled();
  });

  it('stops by itself when the person pauses, or heard nothing', async () => {
    const rec = recording();
    api.hear.mockResolvedValue(heard([]));
    const v = new VoiceState();
    await v.start();
    const on = api.record.mock.calls[0]?.[0] as { onpause: () => void; onnothing: () => void };
    on.onpause();
    await vi.waitFor(() => { expect(v.phase).toBe('idle'); });
    expect(api.hear).toHaveBeenCalledWith('AAAA');
    await v.start();
    const again = api.record.mock.calls[1]?.[0] as { onpause: () => void; onnothing: () => void };
    again.onnothing();
    expect(rec.cancel).toHaveBeenCalled();
    expect(v.phase).toBe('idle');
    expect(api.warning).toHaveBeenCalledWith('Didn’t hear anything. Press F3 and speak.');
  });

  it('“Okay Khata” starts listening, unless something is already open', async () => {
    let wake: () => void = () => undefined;
    const off = vi.fn();
    api.onWake.mockImplementation((cb: () => void) => { wake = cb; return off; });
    api.listen.mockResolvedValue(status({ wake: true }));
    localStorage.removeItem('pks.voice.wake');
    recording();
    const v = new VoiceState();
    await v.arm();
    expect(api.listen).toHaveBeenCalledWith(true);
    expect(v.wake).toBe(true);
    await v.arm();
    expect(api.onWake).toHaveBeenCalledTimes(1);
    wake();
    await vi.waitFor(() => { expect(v.phase).toBe('listening'); });
    expect(api.chime).toHaveBeenCalled();
    wake();
    expect(api.record).toHaveBeenCalledTimes(1);
    v.cancel();
    const dialog = document.createElement('dialog');
    dialog.setAttribute('open', '');
    document.body.append(dialog);
    await v.woken();
    expect(api.record).toHaveBeenCalledTimes(1);
    dialog.remove();
    await v.setWanted(false);
    expect(api.listen).toHaveBeenLastCalledWith(false);
    expect(v.wanted).toBe(false);
    await v.disarm();
    expect(off).toHaveBeenCalled();
    expect(v.wake).toBe(false);
    localStorage.removeItem('pks.voice.wake');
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

  it('counts the seconds, and stops by itself at the longest clip', async () => {
    vi.useFakeTimers();
    recording();
    api.hear.mockResolvedValue(heard([]));
    const v = new VoiceState();
    await v.start();
    await vi.advanceTimersByTimeAsync(3000);
    expect(v.seconds).toBe(3);
    await vi.advanceTimersByTimeAsync((MAX_SECONDS - 3) * 1000);
    expect(api.hear).toHaveBeenCalledTimes(1);
  });

  it('expects the laptop to take longer than Cloudflare', async () => {
    vi.useFakeTimers();
    api.voiceStatus.mockResolvedValue(status({ cloud: false }));
    recording();
    let answer: (v: unknown) => void = () => undefined;
    api.hear.mockReturnValue(new Promise((r) => { answer = r; }));
    const v = new VoiceState();
    await v.start();
    await vi.advanceTimersByTimeAsync(5000);
    const done = v.finish();
    expect(v.phase).toBe('thinking');
    expect(v.expect).toBe(12);
    answer(heard([]));
    await done;
    expect(v.phase).toBe('idle');
  });
});
