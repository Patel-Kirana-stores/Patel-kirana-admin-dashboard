import { beforeEach, describe, expect, it, vi } from 'vitest';
import { toasts } from '../feedback/toasts.svelte';
import { fail } from '../test/fixtures';

const api = { lockState: vi.fn(), setup: vi.fn(), unlock: vi.fn(), lock: vi.fn() };
vi.mock('../api/people', () => api);
const Khata = { Pick: vi.fn() };
vi.mock('../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services', () => ({ Khata }));

const { Session } = await import('./session.svelte');
const { me } = await import('./me.svelte');
const { pick } = await import('../api/khata');

const owner = { id: 'o1', name: 'Ramesh', role: 'owner' };

function fakeTimers() {
  const pending = new Map<number, { fn: () => void; ms: number }>();
  let next = 1;
  return {
    pending,
    set: (fn: () => void, ms: number) => {
      pending.set(next, { fn, ms });
      return next++;
    },
    clear: (id: number) => {
      pending.delete(id);
    },
    fire() {
      const all = [...pending.values()];
      pending.clear();
      for (const t of all) t.fn();
    },
  };
}

function state(extra: object = {}) {
  return { ok: true, value: { needsSetup: false, people: [owner], me: null, autoLock: 10, ...extra } };
}

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  me.set(null);
  api.lock.mockResolvedValue({ ok: true, value: undefined });
});

describe('Session', () => {
  it('starts on setup, locked or unlocked as Go says', async () => {
    const s = new Session(fakeTimers());
    api.lockState.mockResolvedValue(state({ needsSetup: true }));
    await s.load();
    expect(s.status).toBe('setup');
    api.lockState.mockResolvedValue(state());
    await s.load();
    expect(s.status).toBe('locked');
    api.lockState.mockResolvedValue(state({ me: owner, autoLock: 5 }));
    await s.load();
    expect(s.status).toBe('unlocked');
    expect(s.autoLock).toBe(5);
    expect(me.name).toBe('Ramesh');
    api.lockState.mockResolvedValue(fail('storage_unavailable'));
    await s.load();
    expect(s.failure).toBe('storage_unavailable');
  });

  it('unlocks with a welcome, bumps the generation, and returns failures', async () => {
    const s = new Session(fakeTimers());
    api.unlock.mockResolvedValueOnce(fail('wrong_pin'));
    expect((await s.unlock('o1', '0000'))?.code).toBe('wrong_pin');
    expect(s.status).toBe('loading');
    api.unlock.mockResolvedValueOnce({ ok: true, value: owner });
    expect(await s.unlock('o1', '1357')).toBeNull();
    expect(s.status).toBe('unlocked');
    expect(s.generation).toBe(1);
    expect(toasts.items.at(-1)?.text).toContain('Ramesh');
  });

  it('sets up the owner', async () => {
    const s = new Session(fakeTimers());
    api.setup.mockResolvedValueOnce(fail('validation', { pin: 'pin_weak' }));
    expect((await s.setup('Ramesh', '1111', '1111'))?.fields).toEqual({ pin: 'pin_weak' });
    api.setup.mockResolvedValueOnce({ ok: true, value: owner });
    api.lockState.mockResolvedValue(state({ me: owner }));
    expect(await s.setup('Ramesh', '1357', '1357')).toBeNull();
    expect(s.status).toBe('unlocked');
  });

  it('locks after the idle time, and activity restarts the clock', async () => {
    const t = fakeTimers();
    const s = new Session(t);
    s.touch(); // locked: no timer
    expect(t.pending.size).toBe(0);
    api.unlock.mockResolvedValue({ ok: true, value: owner });
    await s.unlock('o1', '1357');
    expect([...t.pending.values()][0]?.ms).toBe(10 * 60_000);
    s.setAutoLock(2);
    expect(t.pending.size).toBe(1);
    expect([...t.pending.values()][0]?.ms).toBe(2 * 60_000);
    t.fire();
    await vi.waitFor(() => {
      expect(s.status).toBe('locked');
    });
    expect(api.lock).toHaveBeenCalled();
    expect(me.name).toBe('');
    expect(toasts.items.at(-1)?.tone).toBe('info');
  });

  it('locks on request and when Go says the session ended', async () => {
    const s = new Session(fakeTimers());
    api.unlock.mockResolvedValue({ ok: true, value: owner });
    api.lockState.mockResolvedValue(state());
    await s.unlock('o1', '1357');
    await s.lock();
    expect(s.status).toBe('locked');
    await s.unlock('o1', '1357');
    Khata.Pick.mockRejectedValue(Object.assign(new Error('x'), { cause: { code: 'locked' } }));
    await pick('r');
    expect(s.status).toBe('locked');
  });
});
