import { beforeEach, describe, expect, it, vi } from 'vitest';
import { toasts } from '../feedback/toasts.svelte';
import { en } from '../i18n/en';
import { fail } from '../test/fixtures';

const api = { accessState: vi.fn(), setup: vi.fn(), signIn: vi.fn(), signOut: vi.fn() };
vi.mock('../api/access', () => api);
const Khata = { Pick: vi.fn() };
vi.mock('../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services', () => ({ Khata }));

const { Session } = await import('./session.svelte');
const { me } = await import('./me.svelte');
const { pick } = await import('../api/khata');

const owner = { id: 'o1', name: 'Ramesh', role: 'owner' };

function state(extra: object = {}) {
  return { ok: true, value: { needsSetup: false, me: null, expired: false, hasRecoveryKey: true, ...extra } };
}

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  me.set(null);
  api.signOut.mockResolvedValue({ ok: true, value: undefined });
});

describe('Session', () => {
  it('starts on setup, signed out or signed in as Go says', async () => {
    const s = new Session();
    api.accessState.mockResolvedValue(state({ needsSetup: true }));
    await s.load();
    expect(s.status).toBe('setup');
    api.accessState.mockResolvedValue(state({ expired: true }));
    await s.load();
    expect(s.status).toBe('signedOut');
    expect(s.expired).toBe(true);
    api.accessState.mockResolvedValue(state({ me: owner }));
    await s.load();
    expect(s.status).toBe('signedIn');
    expect(me.name).toBe('Ramesh');
    expect(s.generation).toBe(1);
  });

  it('keeps the failure when Go cannot answer', async () => {
    const s = new Session();
    api.accessState.mockResolvedValue(fail('storage_unavailable'));
    await s.load();
    expect(s.status).toBe('loading');
    expect(s.failure).toBe('storage_unavailable');
  });

  it('sets up and signs in with a welcome toast', async () => {
    const s = new Session();
    api.setup.mockResolvedValueOnce(fail('validation', { login: 'login_format' }));
    const form = { name: 'Ramesh', login: 'r', email: '', password: 'x', confirm: 'x' };
    expect(await s.setup(form)).toMatchObject({ fields: { login: 'login_format' } });
    expect(s.status).toBe('loading');
    api.setup.mockResolvedValueOnce({ ok: true, value: { me: owner, recoveryKey: 'AAAAA-BBBBB-CCCCC-DDDDD' } });
    expect(await s.setup(form)).toBeNull();
    expect(s.newKey).toBe('AAAAA-BBBBB-CCCCC-DDDDD');
    s.keyShown();
    expect(s.newKey).toBeNull();
    expect(s.status).toBe('signedIn');
    expect(toasts.items.at(-1)?.text).toBe(en.setup.done('Ramesh'));
  });

  it('signs in, clears the expired note, and signs out with a toast', async () => {
    const s = new Session();
    api.accessState.mockResolvedValue(state({ expired: true }));
    await s.load();
    api.signIn.mockResolvedValueOnce(fail('bad_sign_in'));
    expect(await s.signIn('ramesh', 'nope')).toMatchObject({ code: 'bad_sign_in' });
    expect(s.status).toBe('signedOut');
    api.signIn.mockResolvedValueOnce({ ok: true, value: owner });
    expect(await s.signIn('ramesh', 'right')).toBeNull();
    expect(s.status).toBe('signedIn');
    expect(s.expired).toBe(false);
    expect(toasts.items.at(-1)?.text).toBe(en.signIn.welcome('Ramesh'));
    await s.signOut();
    expect(s.status).toBe('signedOut');
    expect(me.name).toBe('');
    expect(toasts.items.at(-1)?.text).toBe(en.signIn.signedOutToast);
  });

  it('stays signed in and shows an error when signing out fails', async () => {
    const s = new Session();
    api.accessState.mockResolvedValue(state({ me: owner }));
    await s.load();
    api.signOut.mockResolvedValueOnce(fail('storage_unavailable'));
    await s.signOut();
    expect(s.status).toBe('signedIn');
    expect(toasts.items.at(-1)?.tone).toBe('error');
  });

  it('goes to sign in when Go says the session ended', async () => {
    const s = new Session();
    api.accessState.mockResolvedValue(state({ me: owner }));
    await s.load();
    Khata.Pick.mockRejectedValue(Object.assign(new Error('x'), { cause: { code: 'locked' } }));
    await pick('');
    expect(s.status).toBe('signedOut');
    expect(s.expired).toBe(true);
    expect(toasts.items.at(-1)?.text).toBe(en.signIn.expiredToast);
  });
});
