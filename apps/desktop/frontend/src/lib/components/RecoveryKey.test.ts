import { fireEvent, render, screen } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { en, fieldMessage } from '../i18n/en';
import { settingsText } from '../i18n/settings';
import { fail } from '../test/fixtures';

const access = { makeRecoveryKey: vi.fn() };
vi.mock('../api/access', () => access);

const { default: RecoveryKeyDialog } = await import('./RecoveryKeyDialog.svelte');
const { default: MakeKeyDialog } = await import('./MakeKeyDialog.svelte');

const k = settingsText.keyDialog;
const m = settingsText.makeKey;

beforeEach(() => {
  vi.resetAllMocks();
});

describe('RecoveryKeyDialog', () => {
  it('shows the key and closes only once it is written down', async () => {
    const onclose = vi.fn();
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
    render(RecoveryKeyDialog, { code: '7K2QD-M9XFA-B3C4E-HJ5NP', onclose });
    expect(screen.getByText('7K2QD-M9XFA-B3C4E-HJ5NP')).toBeInTheDocument();
    const done = screen.getByRole('button', { name: k.done });
    expect(done).toBeDisabled();
    await fireEvent.click(screen.getByRole('button', { name: k.copy }));
    expect(writeText).toHaveBeenCalledWith('7K2QD-M9XFA-B3C4E-HJ5NP');
    expect(await screen.findByRole('button', { name: k.copied })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('checkbox', { name: k.written }));
    await fireEvent.click(done);
    expect(onclose).toHaveBeenCalled();
  });

  it('still shows the key when copying fails', async () => {
    Object.defineProperty(navigator, 'clipboard', { value: { writeText: vi.fn().mockRejectedValue(new Error('denied')) }, configurable: true });
    render(RecoveryKeyDialog, { code: 'AAAAA-BBBBB-CCCCC-DDDDD', onclose: vi.fn() });
    await fireEvent.click(screen.getByRole('button', { name: k.copy }));
    expect(screen.getByRole('button', { name: k.copy })).toBeInTheDocument();
    expect(screen.getByText('AAAAA-BBBBB-CCCCC-DDDDD')).toBeInTheDocument();
  });
});

describe('MakeKeyDialog', () => {
  it('asks for the password, says when it is wrong, then hands over the key', async () => {
    const onmade = vi.fn();
    render(MakeKeyDialog, { nudge: true, onclose: vi.fn(), onmade });
    expect(screen.getByText(m.nudge)).toBeInTheDocument();
    const pw = screen.getByLabelText(m.current);
    await fireEvent.input(pw, { target: { value: 'wrong' } });
    access.makeRecoveryKey.mockResolvedValueOnce(fail('validation', { current: 'wrong_password' }));
    await fireEvent.click(screen.getByRole('button', { name: m.make }));
    expect(await screen.findByText(fieldMessage('wrong_password'))).toBeInTheDocument();
    await fireEvent.input(pw, { target: { value: 'Counter@2580' } });
    access.makeRecoveryKey.mockResolvedValueOnce({ ok: true, value: 'AAAAA-BBBBB-CCCCC-DDDDD' });
    await fireEvent.click(screen.getByRole('button', { name: m.make }));
    expect(access.makeRecoveryKey).toHaveBeenLastCalledWith('Counter@2580');
    expect(onmade).toHaveBeenCalledWith('AAAAA-BBBBB-CCCCC-DDDDD');
  });

  it('can wait for later, and shows other failures', async () => {
    const onclose = vi.fn();
    render(MakeKeyDialog, { onclose, onmade: vi.fn() });
    expect(screen.getByText(m.intro)).toBeInTheDocument();
    await fireEvent.input(screen.getByLabelText(m.current), { target: { value: 'x' } });
    access.makeRecoveryKey.mockResolvedValueOnce(fail('storage_unavailable'));
    await fireEvent.click(screen.getByRole('button', { name: m.make }));
    expect(await screen.findByText(en.errors.storage_unavailable)).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: m.later }));
    expect(onclose).toHaveBeenCalled();
  });
});
