import { afterEach, describe, expect, it, vi } from 'vitest';

const fn = () => vi.fn();
const Khata = {
  Overview: fn(), Pick: fn(), Customer: fn(), AddCustomer: fn(), UpdateCustomer: fn(), SetCustomerActive: fn(),
  Check: fn(), Similar: fn(), AddEntry: fn(), AddOpening: fn(), Reverse: fn(), Undo: fn(),
};
const Access = {
  State: fn(), Setup: fn(), SignIn: fn(), SignOut: fn(), Account: fn(), UpdateAccount: fn(), ChangePassword: fn(), Audit: fn(),
};
const Settings = { Get: fn(), BackupNow: fn(), OpenBackupFolder: fn() };
vi.mock('../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services', () => ({ Khata, Access, Settings }));

const khata = await import('./khata');
const access = await import('./access');
const settings = await import('./settings');
const { onLocked } = await import('./result');

afterEach(() => {
  vi.resetAllMocks();
});

const goError = (cause: unknown) => Object.assign(new Error('x'), { cause });
const detail = { row: { id: 'c1' }, form: {}, lines: null, totalLines: 0, hasOpening: false, since: '' };

describe('khata wrappers', () => {
  it('turn Go nulls into arrays', async () => {
    Khata.Overview.mockResolvedValue({ metrics: { customers: 0 }, rows: null, counts: { all: 0 } });
    await expect(khata.overview({ text: '', filter: 'all', sort: 'name' })).resolves.toMatchObject({ ok: true, value: { rows: [] } });
    Khata.Pick.mockResolvedValue(null);
    await expect(khata.pick('r')).resolves.toEqual({ ok: true, value: [] });
    for (const [name, call] of [
      ['Customer', () => khata.customer('c1', 100)],
      ['AddCustomer', () => khata.addCustomer(khata.emptyCustomer('Ramesh'))],
      ['UpdateCustomer', () => khata.updateCustomer('c1', khata.emptyCustomer())],
      ['SetCustomerActive', () => khata.setCustomerActive('c1', false)],
    ] as const) {
      Khata[name].mockResolvedValue(detail);
      await expect(call()).resolves.toMatchObject({ ok: true, value: { lines: [] } });
    }
    expect(Khata.AddCustomer).toHaveBeenCalledWith({ name: 'Ramesh', phone: '', note: '', limit: '', confirmSimilar: false });
    Khata.Similar.mockResolvedValue(null);
    await expect(khata.similar('Ramesh')).resolves.toEqual({ ok: true, value: [] });
    expect(Khata.Similar).toHaveBeenCalledWith('Ramesh', '');
  });

  it('send entry forms and unwrap saved entries', async () => {
    Khata.Check.mockResolvedValue({ entryId: 'e1', warnings: null });
    await expect(khata.check({ customerId: 'c1', kind: 'udhaar', amount: '50', note: 'atta' })).resolves.toMatchObject({ ok: true, value: { warnings: [] } });
    expect(Khata.Check).toHaveBeenCalledWith({ customerId: 'c1', kind: 'udhaar', method: '', amount: '50', note: 'atta', entryId: '', confirmed: false });
    const saved = { entryId: 'e1', customer: detail };
    for (const [name, call] of [
      ['AddEntry', () => khata.addEntry({ customerId: 'c1', kind: 'received', method: 'cash', amount: '20', note: 'cash', entryId: 'e1', confirmed: true })],
      ['AddOpening', () => khata.addOpening('c1', true, '100', '')],
      ['Reverse', () => khata.reverse('c1', 'e1', 'wrong')],
      ['Undo', () => khata.undo('c1', 'e1')],
    ] as const) {
      Khata[name].mockResolvedValue(saved);
      await expect(call()).resolves.toMatchObject({ ok: true, value: { entryId: 'e1', customer: { lines: [] } } });
    }
    expect(Khata.Reverse).toHaveBeenCalledWith({ customerId: 'c1', entryId: 'e1', reason: 'wrong' });
  });

  it('report a locked session to listeners', async () => {
    const heard = vi.fn();
    const off = onLocked(heard);
    Khata.Pick.mockRejectedValue(goError({ code: 'locked' }));
    await expect(khata.pick('x')).resolves.toMatchObject({ ok: false, code: 'locked' });
    expect(heard).toHaveBeenCalledOnce();
    off();
    await khata.pick('x');
    expect(heard).toHaveBeenCalledOnce();
  });
});

describe('access wrappers', () => {
  it('pass forms through and map nulls', async () => {
    Access.State.mockResolvedValue({ needsSetup: false, me: null, expired: true });
    await expect(access.accessState()).resolves.toEqual({ ok: true, value: { needsSetup: false, me: null, expired: true } });
    const form = { name: 'Ramesh', login: 'ramesh', email: '', password: 'Counter@2580', confirm: 'Counter@2580' };
    Access.Setup.mockResolvedValue({ id: 'o1', name: 'Ramesh', role: 'owner' });
    await expect(access.setup(form)).resolves.toMatchObject({ ok: true });
    expect(Access.Setup).toHaveBeenCalledWith(form);
    Access.SignIn.mockResolvedValue({ id: 'o1' });
    await access.signIn('ramesh', 'pw');
    expect(Access.SignIn).toHaveBeenCalledWith('ramesh', 'pw');
    Access.SignOut.mockResolvedValue(undefined);
    await expect(access.signOut()).resolves.toMatchObject({ ok: true });
    Access.Account.mockResolvedValue({ login: 'ramesh' });
    await expect(access.account()).resolves.toMatchObject({ ok: true, value: { login: 'ramesh' } });
    Access.UpdateAccount.mockResolvedValue({ login: 'r2' });
    await access.updateAccount('Ramesh', 'r2', 'r@x.in', 'pw');
    expect(Access.UpdateAccount).toHaveBeenCalledWith({ name: 'Ramesh', login: 'r2', email: 'r@x.in', current: 'pw' });
    Access.ChangePassword.mockResolvedValue(undefined);
    await access.changePassword('a', 'b', 'c');
    expect(Access.ChangePassword).toHaveBeenCalledWith({ current: 'a', password: 'b', confirm: 'c' });
    Access.Audit.mockResolvedValue(null);
    await expect(access.auditLog()).resolves.toEqual({ ok: true, value: [] });
  });

  it('bring the wait back from a lockout', async () => {
    Access.SignIn.mockRejectedValue(goError({ code: 'too_many_tries', wait: 30 }));
    await expect(access.signIn('ramesh', 'x')).resolves.toMatchObject({ ok: false, code: 'too_many_tries', wait: 30 });
    Access.ChangePassword.mockRejectedValue(goError({ code: 'validation', fields: [{ field: 'password', code: 'password_weak' }] }));
    await expect(access.changePassword('a', 'b', 'b')).resolves.toMatchObject({ ok: false, fields: { password: 'password_weak' } });
  });
});

describe('settings wrappers', () => {
  it('turn a null backup list into an array', async () => {
    const v = { staleDays: 30, backupDir: 'D:\\b', backups: null };
    for (const [name, call] of [
      ['Get', () => settings.getSettings()],
      ['BackupNow', () => settings.backupNow()],
    ] as const) {
      Settings[name].mockResolvedValue(v);
      await expect(call()).resolves.toMatchObject({ ok: true, value: { backups: [] } });
    }
    Settings.OpenBackupFolder.mockRejectedValue(goError({ code: 'internal' }));
    await expect(settings.openBackupFolder()).resolves.toMatchObject({ ok: false, code: 'internal' });
  });
});
