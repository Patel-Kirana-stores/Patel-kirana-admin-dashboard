import { afterEach, describe, expect, it, vi } from 'vitest';
import { Role } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth';

const fn = () => vi.fn();
const Khata = {
  Overview: fn(), Pick: fn(), Customer: fn(), AddCustomer: fn(), UpdateCustomer: fn(), SetCustomerActive: fn(),
  Check: fn(), Similar: fn(), AddEntry: fn(), AddOpening: fn(), Reverse: fn(), Undo: fn(),
};
const People = {
  State: fn(), Setup: fn(), Unlock: fn(), Lock: fn(), List: fn(), Add: fn(), Update: fn(), SetActive: fn(), ChangePIN: fn(), Audit: fn(),
};
const Settings = { Get: fn(), SetAutoLock: fn(), BackupNow: fn(), OpenBackupFolder: fn() };
vi.mock('../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services', () => ({ Khata, People, Settings }));

const khata = await import('./khata');
const people = await import('./people');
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
    expect(Khata.Check).toHaveBeenCalledWith({ customerId: 'c1', kind: 'udhaar', amount: '50', note: 'atta', entryId: '', confirmed: false });
    const saved = { entryId: 'e1', customer: detail };
    for (const [name, call] of [
      ['AddEntry', () => khata.addEntry({ customerId: 'c1', kind: 'received', amount: '20', note: 'cash', entryId: 'e1', confirmed: true })],
      ['AddOpening', () => khata.addOpening('c1', true, '100', '')],
      ['Reverse', () => khata.reverse('c1', 'e1', 'wrong', '1357')],
      ['Undo', () => khata.undo('c1', 'e1')],
    ] as const) {
      Khata[name].mockResolvedValue(saved);
      await expect(call()).resolves.toMatchObject({ ok: true, value: { entryId: 'e1', customer: { lines: [] } } });
    }
    expect(Khata.Reverse).toHaveBeenCalledWith({ customerId: 'c1', entryId: 'e1', reason: 'wrong', pin: '1357' });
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

describe('people wrappers', () => {
  it('map roles and nulls', async () => {
    People.State.mockResolvedValue({ needsSetup: false, people: null, me: null, autoLock: 10 });
    await expect(people.lockState()).resolves.toEqual({ ok: true, value: { needsSetup: false, people: [], me: null, autoLock: 10 } });
    People.Add.mockResolvedValue(null);
    await expect(people.addPerson('Sunil', 'helper', '1357', '1357')).resolves.toEqual({ ok: true, value: [] });
    expect(People.Add).toHaveBeenCalledWith({ name: 'Sunil', role: Role.RoleHelper, pin: '1357', confirm: '1357' });
    People.Update.mockResolvedValue([{ id: 'p1' }]);
    await people.updatePerson('p1', 'Ramesh', 'owner');
    expect(People.Update).toHaveBeenCalledWith('p1', 'Ramesh', Role.RoleOwner);
    for (const name of ['List', 'SetActive', 'Audit'] as const) People[name].mockResolvedValue(null);
    await expect(people.listPeople()).resolves.toEqual({ ok: true, value: [] });
    await expect(people.setPersonActive('p1', false)).resolves.toEqual({ ok: true, value: [] });
    await expect(people.auditLog()).resolves.toEqual({ ok: true, value: [] });
  });

  it('pass PINs through and errors back', async () => {
    People.Setup.mockResolvedValue({ id: 'o1', name: 'Ramesh', role: 'owner' });
    await expect(people.setup('Ramesh', '1357', '1357')).resolves.toMatchObject({ ok: true });
    People.Unlock.mockRejectedValue(goError({ code: 'pin_locked', wait: 30 }));
    await expect(people.unlock('o1', '0000')).resolves.toMatchObject({ ok: false, code: 'pin_locked', wait: 30 });
    People.Lock.mockResolvedValue(undefined);
    await expect(people.lock()).resolves.toMatchObject({ ok: true });
    People.ChangePIN.mockRejectedValue(goError({ code: 'validation', fields: [{ field: 'pin', code: 'pin_weak' }] }));
    await expect(people.changePin('o1', '1357', '1111', '1111')).resolves.toMatchObject({ ok: false, fields: { pin: 'pin_weak' } });
  });
});

describe('settings wrappers', () => {
  it('turn a null backup list into an array', async () => {
    const v = { autoLock: 10, staleDays: 30, backupDir: 'D:\\b', backups: null };
    for (const [name, call] of [
      ['Get', () => settings.getSettings()],
      ['SetAutoLock', () => settings.setAutoLock(5)],
      ['BackupNow', () => settings.backupNow()],
    ] as const) {
      Settings[name].mockResolvedValue(v);
      await expect(call()).resolves.toMatchObject({ ok: true, value: { backups: [] } });
    }
    Settings.OpenBackupFolder.mockRejectedValue(goError({ code: 'internal' }));
    await expect(settings.openBackupFolder()).resolves.toMatchObject({ ok: false, code: 'internal' });
  });
});
