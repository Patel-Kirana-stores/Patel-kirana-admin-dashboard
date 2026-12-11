import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { en } from '../i18n/en';
import { Role } from '../../../bindings/github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth';
import { fail } from '../test/fixtures';

const api = { lockState: vi.fn(), setup: vi.fn(), unlock: vi.fn(), lock: vi.fn() };
vi.mock('../api/people', () => api);

const { session } = await import('../stores/session.svelte');
const { default: Unlock } = await import('./Unlock.svelte');
const { default: Setup } = await import('./Setup.svelte');

const owner = { id: 'o1', name: 'Ramesh', role: Role.RoleOwner, hasPin: true };
const helper = { id: 'h1', name: 'Sunil', role: Role.RoleHelper, hasPin: true };

beforeEach(() => {
  vi.resetAllMocks();
  session.people = [owner, helper];
  session.status = 'locked';
});

afterEach(() => {
  vi.useRealTimers();
});

async function typePin(digits: string): Promise<void> {
  for (const d of digits) await fireEvent.click(screen.getByRole('button', { name: en.unlock.digit(d) }));
}

describe('Unlock', () => {
  it('picks a person, types a PIN on the pad and unlocks', async () => {
    api.unlock.mockResolvedValue({ ok: true, value: helper });
    render(Unlock);
    expect(screen.getByRole('img', { name: 'Patel Kirana Stores' })).toBeInTheDocument();
    expect(screen.getByRole('radio', { name: /Ramesh/ })).toHaveAttribute('aria-checked', 'true');
    await fireEvent.click(screen.getByRole('radio', { name: /Sunil/ }));
    expect(screen.getByLabelText('PIN for Sunil')).toBeInTheDocument();
    const unlock = screen.getByRole('button', { name: en.unlock.unlock });
    await typePin('135');
    expect(unlock).toBeDisabled();
    await typePin('79');
    await fireEvent.click(screen.getByRole('button', { name: en.unlock.backspace }));
    await fireEvent.click(unlock);
    await waitFor(() => {
      expect(api.unlock).toHaveBeenCalledWith('h1', '1357');
    });
    expect(session.status).toBe('unlocked');
  });

  it('takes keyboard digits, says a PIN is wrong, and clears', async () => {
    api.unlock.mockResolvedValue(fail('wrong_pin'));
    render(Unlock);
    const input = screen.getByLabelText('PIN for Ramesh');
    await fireEvent.input(input, { target: { value: '12a345678' } });
    expect(input).toHaveValue('123456');
    await fireEvent.click(screen.getByRole('button', { name: en.unlock.clear }));
    expect(input).toHaveValue('');
    await fireEvent.input(input, { target: { value: '0000' } });
    await fireEvent.keyDown(input, { key: 'Enter' });
    expect(await screen.findByRole('alert')).toHaveTextContent(en.unlock.wrong);
    expect(input).toHaveValue('');
  });

  it('counts down after too many wrong PINs', async () => {
    vi.useFakeTimers();
    api.unlock.mockResolvedValue(fail('pin_locked'));
    api.unlock.mockResolvedValueOnce({ ...fail('pin_locked'), wait: 2 });
    render(Unlock);
    await fireEvent.input(screen.getByLabelText('PIN for Ramesh'), { target: { value: '0000' } });
    await fireEvent.click(screen.getByRole('button', { name: en.unlock.unlock }));
    await vi.advanceTimersByTimeAsync(0);
    expect(screen.getByRole('alert')).toHaveTextContent('Too many wrong PINs');
    expect(screen.getByRole('button', { name: en.unlock.digit('1') })).toBeDisabled();
    await vi.advanceTimersByTimeAsync(1000);
    expect(screen.getByRole('alert')).toHaveTextContent('1 s');
    await vi.advanceTimersByTimeAsync(1000);
    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.getByRole('button', { name: en.unlock.digit('1') })).toBeEnabled();
  });

  it('shows just the name when one person can unlock', () => {
    session.people = [owner];
    render(Unlock);
    expect(screen.queryByRole('radio')).toBeNull();
    expect(screen.getByText('Ramesh')).toBeInTheDocument();
  });
});

describe('Setup', () => {
  it('shows field errors, then starts the app', async () => {
    api.setup.mockResolvedValueOnce(fail('validation', { pin: 'pin_weak', confirm: 'pin_mismatch' }));
    render(Setup);
    await fireEvent.input(screen.getByLabelText(en.setup.name), { target: { value: 'Ramesh' } });
    await fireEvent.input(screen.getByLabelText(en.setup.pin), { target: { value: '1111' } });
    await fireEvent.click(screen.getByRole('button', { name: en.setup.start }));
    expect(await screen.findByText(en.fields.pin_weak ?? '')).toBeInTheDocument();
    expect(screen.getByText(en.fields.pin_mismatch ?? '')).toBeInTheDocument();
    api.setup.mockResolvedValueOnce(fail('rule'));
    await fireEvent.click(screen.getByRole('button', { name: en.setup.start }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    api.setup.mockResolvedValueOnce({ ok: true, value: { id: 'o1', name: 'Ramesh', role: 'owner' } });
    api.lockState.mockResolvedValue({ ok: true, value: { needsSetup: false, people: [owner], me: owner, autoLock: 10 } });
    await fireEvent.click(screen.getByRole('button', { name: en.setup.start }));
    await waitFor(() => {
      expect(session.status).toBe('unlocked');
    });
    expect(api.setup).toHaveBeenLastCalledWith('Ramesh', '1111', '');
  });
});
