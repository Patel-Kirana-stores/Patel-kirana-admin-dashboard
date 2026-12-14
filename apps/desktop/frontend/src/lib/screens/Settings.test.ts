import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { en, fieldMessage } from '../i18n/en';
import { settingsText } from '../i18n/settings';
import { fail } from '../test/fixtures';

const access = {
  account: vi.fn(), updateAccount: vi.fn(), changePassword: vi.fn(), auditLog: vi.fn(),
  accessState: vi.fn(), signIn: vi.fn(), signOut: vi.fn(), setup: vi.fn(),
};
vi.mock('../api/access', () => access);
const settings = { getSettings: vi.fn(), backupNow: vi.fn(), openBackupFolder: vi.fn() };
vi.mock('../api/settings', () => settings);
vi.mock('../api/updates', () => ({
  updateState: vi.fn().mockResolvedValue({ ok: true, value: { current: '0.1.0', enabled: false, latest: '', notes: '', ready: false, checking: false, checked: '', failed: false } }),
  checkForUpdate: vi.fn(),
  restartToUpdate: vi.fn(),
}));

const { default: Settings } = await import('./Settings.svelte');
const { toasts } = await import('../feedback/toasts.svelte');
const { dialogs } = await import('../feedback/dialogs.svelte');
const { session } = await import('../stores/session.svelte');
const { me } = await import('../stores/me.svelte');

const s = settingsText;
const acct = { name: 'Ramesh', login: 'ramesh', email: '', sessionStarted: '2026-12-11T05:00:00Z', sessionEnds: '2026-12-26T05:00:00Z' };
const view = {
  staleDays: 30,
  backupDir: 'C:\\Users\\shop\\backups',
  backups: [{ name: 'store-2026-12-11.db', at: '2026-12-11T05:00:00Z', size: '1.2 MB' }],
};

beforeEach(() => {
  vi.clearAllMocks();
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
  me.set({ id: 'o1', name: 'Ramesh', role: 'owner' });
  access.account.mockResolvedValue({ ok: true, value: acct });
  access.auditLog.mockResolvedValue({ ok: true, value: [{ at: '2026-12-11T05:00:00Z', who: 'Ramesh', event: 'sign_in_failed', detail: '' }, { at: '2026-12-11T05:01:00Z', who: '', event: 'something_new', detail: '' }] });
  access.signOut.mockResolvedValue({ ok: true, value: undefined });
  settings.getSettings.mockResolvedValue({ ok: true, value: view });
});

const last = () => toasts.items.at(-1);

describe('Settings', () => {
  it('shows the login, backups and the security log', async () => {
    render(Settings);
    expect(await screen.findByText('ramesh')).toBeInTheDocument();
    expect(screen.getByText(s.noEmail)).toBeInTheDocument();
    expect(await screen.findByText('store-2026-12-11.db')).toBeInTheDocument();
    const log = screen.getByRole('region', { name: s.activity });
    expect(within(log).getByText(s.events.sign_in_failed ?? '')).toBeInTheDocument();
    expect(within(log).getByText('something_new')).toBeInTheDocument();
  });

  it('edits the details, needing the current password, and shows field errors', async () => {
    render(Settings);
    await screen.findByText('ramesh');
    await fireEvent.click(screen.getByRole('button', { name: s.editAccount }));
    const d = await screen.findByRole('dialog', { name: s.accountDialog.title });
    const save = within(d).getByRole('button', { name: s.accountDialog.save });
    expect(save).toBeDisabled();
    await fireEvent.input(within(d).getByLabelText(s.accountDialog.login), { target: { value: 'r' } });
    await fireEvent.input(within(d).getByLabelText(s.accountDialog.current), { target: { value: 'wrong' } });
    access.updateAccount.mockResolvedValueOnce(fail('validation', { login: 'login_format', current: 'wrong_password' }));
    await fireEvent.click(save);
    expect(await within(d).findByText(fieldMessage('login_format'))).toBeInTheDocument();
    expect(within(d).getByText(fieldMessage('wrong_password'))).toBeInTheDocument();
    expect(within(d).getByLabelText(s.accountDialog.current)).toHaveValue('');

    await fireEvent.input(within(d).getByLabelText(s.accountDialog.name), { target: { value: 'Ramesh Bhai' } });
    await fireEvent.input(within(d).getByLabelText(s.accountDialog.login), { target: { value: 'rb' } });
    await fireEvent.input(within(d).getByLabelText(s.accountDialog.current), { target: { value: 'Counter@2580' } });
    access.updateAccount.mockResolvedValueOnce({ ok: true, value: { ...acct, name: 'Ramesh Bhai', login: 'rb' } });
    await fireEvent.click(save);
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(access.updateAccount).toHaveBeenLastCalledWith('Ramesh Bhai', 'rb', '', 'Counter@2580');
    expect(screen.getByText('rb')).toBeInTheDocument();
    expect(me.name).toBe('Ramesh Bhai');
    expect(last()?.text).toBe(s.toasts.accountSaved);
  });

  it('changes the password and can cancel', async () => {
    render(Settings);
    await screen.findByText('ramesh');
    await fireEvent.click(screen.getByRole('button', { name: s.changePassword }));
    let d = await screen.findByRole('dialog', { name: s.passwordDialog.title });
    await fireEvent.click(within(d).getByRole('button', { name: s.passwordDialog.cancel }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    await fireEvent.click(screen.getByRole('button', { name: s.changePassword }));
    d = await screen.findByRole('dialog', { name: s.passwordDialog.title });
    await fireEvent.input(within(d).getByLabelText(s.passwordDialog.current), { target: { value: 'Counter@2580' } });
    await fireEvent.input(within(d).getByLabelText(s.passwordDialog.password), { target: { value: 'short' } });
    await fireEvent.input(within(d).getByLabelText(s.passwordDialog.confirm), { target: { value: 'short' } });
    access.changePassword.mockResolvedValueOnce(fail('validation', { password: 'password_short' }));
    await fireEvent.click(within(d).getByRole('button', { name: s.passwordDialog.save }));
    expect(await within(d).findByText(fieldMessage('password_short'))).toBeInTheDocument();
    expect(within(d).getByLabelText(s.passwordDialog.current)).toHaveValue('Counter@2580');
    access.changePassword.mockResolvedValueOnce(fail('storage_unavailable'));
    await fireEvent.click(within(d).getByRole('button', { name: s.passwordDialog.save }));
    expect(await within(d).findByRole('alert')).toHaveTextContent(en.errors.storage_unavailable);
    access.changePassword.mockResolvedValueOnce(fail('validation', { current: 'wrong_password' }));
    await fireEvent.click(within(d).getByRole('button', { name: s.passwordDialog.save }));
    await waitFor(() => {
      expect(within(d).getByLabelText(s.passwordDialog.current)).toHaveFocus();
    });
    expect(within(d).getByLabelText(s.passwordDialog.current)).toHaveValue('');
    await fireEvent.input(within(d).getByLabelText(s.passwordDialog.current), { target: { value: 'Counter@2580' } });
    const loads = access.auditLog.mock.calls.length;
    access.changePassword.mockResolvedValueOnce({ ok: true, value: undefined });
    await fireEvent.click(within(d).getByRole('button', { name: s.passwordDialog.save }));
    await waitFor(() => {
      expect(last()?.text).toBe(s.toasts.passwordChanged);
    });
    expect(screen.queryByRole('dialog')).toBeNull();
    await waitFor(() => {
      expect(access.auditLog.mock.calls.length).toBe(loads + 1);
    });
  });

  it('shows and hides the password with the eye button', async () => {
    render(Settings);
    await screen.findByText('ramesh');
    await fireEvent.click(screen.getByRole('button', { name: s.changePassword }));
    const d = await screen.findByRole('dialog', { name: s.passwordDialog.title });
    const box = within(d).getByLabelText(s.passwordDialog.current);
    expect(box).toHaveAttribute('type', 'password');
    const eye = within(d).getAllByRole('button', { name: en.signIn.show })[0];
    if (!eye) throw new Error('no eye');
    await fireEvent.click(eye);
    expect(box).toHaveAttribute('type', 'text');
    expect(eye).toHaveAttribute('aria-pressed', 'true');
    expect(eye).toHaveAccessibleName(en.signIn.hide);
  });

  it('signs out from the account card', async () => {
    render(Settings);
    await screen.findByText('ramesh');
    await fireEvent.click(screen.getByRole('button', { name: s.signOut }));
    await waitFor(() => {
      expect(access.signOut).toHaveBeenCalled();
    });
    expect(session.status).toBe('signedOut');
  });

  it('backs up now and opens the folder, reporting failures', async () => {
    render(Settings);
    await screen.findByText('store-2026-12-11.db');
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
    access.account.mockResolvedValue(fail('forbidden'));
    access.auditLog.mockResolvedValue({ ok: true, value: [] });
    render(Settings);
    await waitFor(() => {
      expect(last()?.text).toBe(en.errors.forbidden);
    });
    expect(await screen.findByText(s.noActivity)).toBeInTheDocument();
  });
});
