import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { en } from '../i18n/en';
import { Role } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth';
import { fail, person } from '../test/fixtures';

const people = {
  listPeople: vi.fn(), addPerson: vi.fn(), updatePerson: vi.fn(), setPersonActive: vi.fn(), changePin: vi.fn(), auditLog: vi.fn(),
  lockState: vi.fn(), lock: vi.fn(), unlock: vi.fn(), setup: vi.fn(),
};
vi.mock('../api/people', async (orig) => ({ ...(await orig<typeof import('../api/people')>()), ...people }));
const settings = { getSettings: vi.fn(), setAutoLock: vi.fn(), backupNow: vi.fn(), openBackupFolder: vi.fn() };
vi.mock('../api/settings', () => settings);

const { default: Settings } = await import('./Settings.svelte');
const { toasts } = await import('../feedback/toasts.svelte');
const { dialogs } = await import('../feedback/dialogs.svelte');

const s = en.settings;
const team = [
  person('o1', 'Ramesh', Role.RoleOwner, { isMe: true }),
  person('h1', 'Sunil', Role.RoleHelper),
  person('h2', 'Old Helper', Role.RoleHelper, { active: false, hasPin: false }),
];
const view = {
  autoLock: 10,
  staleDays: 30,
  backupDir: 'C:\\Users\\shop\\backups',
  backups: [{ name: 'store-2026-12-11.db', at: '2026-12-11T05:00:00Z', size: '1.2 MB' }],
};

beforeEach(() => {
  vi.clearAllMocks();
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
  people.listPeople.mockResolvedValue({ ok: true, value: team });
  people.auditLog.mockResolvedValue({ ok: true, value: [{ at: '2026-12-11T05:00:00Z', who: 'Sunil', event: 'pin_failed', detail: '' }, { at: '2026-12-11T05:01:00Z', who: '', event: 'something_new', detail: '' }] });
  people.lockState.mockResolvedValue({ ok: true, value: { needsSetup: false, people: [], me: { id: 'o1', name: 'Ramesh', role: 'owner' }, autoLock: 10 } });
  settings.getSettings.mockResolvedValue({ ok: true, value: view });
});

const last = () => toasts.items.at(-1);

describe('Settings', () => {
  it('lists people, backups and the security log', async () => {
    render(Settings);
    expect(await screen.findByText('Ramesh')).toBeInTheDocument();
    expect(screen.getByText(s.you)).toBeInTheDocument();
    expect(screen.getByText('Helper · No PIN · Removed')).toBeInTheDocument();
    expect(await screen.findByText('store-2026-12-11.db')).toBeInTheDocument();
    expect(screen.getByText(view.backupDir)).toBeInTheDocument();
    expect(await screen.findByText(s.events.pin_failed ?? '')).toBeInTheDocument();
    expect(screen.getByText('something_new')).toBeInTheDocument();
    // you can't remove yourself
    const me = screen.getByText('Ramesh').closest('li');
    expect(me && within(me).queryByRole('button', { name: s.remove })).toBeNull();
  });

  it('adds a person with a PIN, showing Go’s field errors first', async () => {
    render(Settings);
    await fireEvent.click(await screen.findByRole('button', { name: s.addPerson }));
    const d = await screen.findByRole('dialog', { name: s.personDialog.addTitle });
    await fireEvent.input(within(d).getByLabelText(s.personDialog.name), { target: { value: 'Pooja' } });
    await fireEvent.input(within(d).getByLabelText(s.personDialog.pin), { target: { value: '1234' } });
    await fireEvent.input(within(d).getByLabelText(s.personDialog.confirm), { target: { value: '1234' } });
    people.addPerson.mockResolvedValueOnce(fail('validation', { pin: 'pin_weak' }));
    await fireEvent.click(within(d).getByRole('button', { name: s.personDialog.add }));
    expect(await within(d).findByText(en.fields.pin_weak ?? '')).toBeInTheDocument();
    people.addPerson.mockResolvedValueOnce({ ok: true, value: [...team, person('h3', 'Pooja', Role.RoleHelper)] });
    await fireEvent.click(within(d).getByRole('button', { name: s.personDialog.add }));
    expect(await screen.findByText('Pooja')).toBeInTheDocument();
    expect(people.addPerson).toHaveBeenLastCalledWith('Pooja', 'helper', '1234', '1234');
    expect(last()?.text).toBe(s.toasts.personAdded('Pooja'));
  });

  it('edits a role, removes after confirming, and brings someone back', async () => {
    render(Settings);
    const sunil = (await screen.findAllByText('Sunil'))[0]?.closest('li');
    if (!sunil) throw new Error('no row');
    await fireEvent.click(within(sunil).getByRole('button', { name: s.edit }));
    const d = await screen.findByRole('dialog', { name: s.personDialog.editTitle });
    await fireEvent.click(within(d).getByLabelText(s.roles.owner ?? ''));
    people.updatePerson.mockResolvedValueOnce(fail('rule'));
    await fireEvent.click(within(d).getByRole('button', { name: s.personDialog.save }));
    await waitFor(() => {
      expect(last()?.tone).toBe('error');
    });
    people.updatePerson.mockResolvedValueOnce({ ok: true, value: team });
    await fireEvent.click(within(d).getByRole('button', { name: s.personDialog.save }));
    await waitFor(() => {
      expect(people.updatePerson).toHaveBeenLastCalledWith('h1', 'Sunil', 'owner');
    });

    await fireEvent.click(within(sunil).getByRole('button', { name: s.remove }));
    expect(dialogs.current?.title).toBe(s.removePerson.title('Sunil'));
    dialogs.cancel();
    await waitFor(() => {
      expect(dialogs.current).toBeNull();
    });
    expect(people.setPersonActive).not.toHaveBeenCalled();
    people.setPersonActive.mockResolvedValue({ ok: true, value: team });
    await fireEvent.click(within(sunil).getByRole('button', { name: s.remove }));
    dialogs.answer({ ok: true, reason: '', pin: '' });
    await waitFor(() => {
      expect(people.setPersonActive).toHaveBeenCalledWith('h1', false);
    });
    await fireEvent.click(screen.getByRole('button', { name: s.restore }));
    await waitFor(() => {
      expect(people.setPersonActive).toHaveBeenLastCalledWith('h2', true);
    });
    expect(last()?.text).toBe(s.toasts.personRestored('Old Helper'));
  });

  it('changes your own PIN with the current one', async () => {
    render(Settings);
    const ramesh = (await screen.findByText('Ramesh')).closest('li');
    if (!ramesh) throw new Error('no row');
    await fireEvent.click(within(ramesh).getByRole('button', { name: s.changePin }));
    const d = await screen.findByRole('dialog', { name: s.pinDialog.title('Ramesh') });
    await fireEvent.input(within(d).getByLabelText(s.pinDialog.current), { target: { value: '0000' } });
    await fireEvent.input(within(d).getByLabelText(s.pinDialog.pin), { target: { value: '2468' } });
    await fireEvent.input(within(d).getByLabelText(s.pinDialog.confirm), { target: { value: '2468' } });
    people.changePin.mockResolvedValueOnce(fail('validation', { current: 'wrong_pin' }));
    await fireEvent.click(within(d).getByRole('button', { name: s.pinDialog.save }));
    expect(await within(d).findByText(en.fields.wrong_pin ?? '')).toBeInTheDocument();
    expect(within(d).getByLabelText(s.pinDialog.current)).toHaveValue('');
    people.changePin.mockResolvedValueOnce({ ok: true, value: undefined });
    await fireEvent.input(within(d).getByLabelText(s.pinDialog.current), { target: { value: '1357' } });
    await fireEvent.click(within(d).getByRole('button', { name: s.pinDialog.save }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(people.changePin).toHaveBeenLastCalledWith('o1', '1357', '2468', '2468');
    expect(last()?.text).toBe(s.toasts.pinChanged('Ramesh'));
  });

  it('saves the auto-lock time, backs up now and opens the folder', async () => {
    render(Settings);
    const select = await screen.findByLabelText(s.autoLock);
    const save = screen.getByRole('button', { name: s.saveAutoLock });
    expect(save).toBeDisabled();
    await fireEvent.change(select, { target: { value: '5' } });
    settings.setAutoLock.mockResolvedValueOnce(fail('validation', { autoLock: 'minutes_range' }));
    await fireEvent.click(save);
    expect(await screen.findByRole('alert')).toHaveTextContent(en.fields.minutes_range ?? '');
    settings.setAutoLock.mockResolvedValueOnce({ ok: true, value: { ...view, autoLock: 5 } });
    await fireEvent.click(save);
    await waitFor(() => {
      expect(last()?.text).toBe(s.toasts.autoLock(5));
    });

    settings.backupNow.mockResolvedValueOnce(fail('internal'));
    await fireEvent.click(screen.getByRole('button', { name: s.backupNow }));
    await waitFor(() => {
      expect(last()?.tone).toBe('error');
    });
    settings.backupNow.mockResolvedValueOnce({ ok: true, value: { ...view, backups: [{ name: 'store-2026-12-11-101500.db', at: '2026-12-11T10:15:00Z', size: '1.2 MB' }, ...view.backups] } });
    await fireEvent.click(screen.getByRole('button', { name: s.backupNow }));
    expect(await screen.findByText('store-2026-12-11-101500.db')).toBeInTheDocument();
    expect(last()).toMatchObject({ text: s.toasts.backup, detail: 'store-2026-12-11-101500.db' });
    settings.openBackupFolder.mockResolvedValueOnce(fail('internal'));
    await fireEvent.click(screen.getByRole('button', { name: s.openFolder }));
    await waitFor(() => {
      expect(settings.openBackupFolder).toHaveBeenCalled();
    });
  });

  it('reports a refusal to load', async () => {
    settings.getSettings.mockResolvedValue(fail('forbidden'));
    people.listPeople.mockResolvedValue(fail('forbidden'));
    people.auditLog.mockResolvedValue({ ok: true, value: [] });
    render(Settings);
    await waitFor(() => {
      expect(last()?.text).toBe(en.errors.forbidden);
    });
    expect(await screen.findByText(s.noActivity)).toBeInTheDocument();
  });
});
