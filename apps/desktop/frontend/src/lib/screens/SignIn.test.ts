import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { en, fieldMessage } from '../i18n/en';
import { fail } from '../test/fixtures';

const access = { accessState: vi.fn(), signIn: vi.fn(), signOut: vi.fn(), setup: vi.fn() };
vi.mock('../api/access', () => access);

const { default: SignIn } = await import('./SignIn.svelte');
const { default: Setup } = await import('./Setup.svelte');
const { session } = await import('../stores/session.svelte');
const { toasts } = await import('../feedback/toasts.svelte');

const t = en.signIn;
const owner = { id: 'o1', name: 'Ramesh', role: 'owner' };

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  session.status = 'signedOut';
  session.expired = false;
});

afterEach(() => {
  vi.useRealTimers();
});

async function type(login: string, password: string): Promise<void> {
  await fireEvent.input(screen.getByLabelText(t.login), { target: { value: login } });
  await fireEvent.input(screen.getByLabelText(t.password), { target: { value: password } });
}

describe('SignIn', () => {
  it('shows the brand, focuses the login ID and waits for both fields', async () => {
    render(SignIn);
    expect(screen.getByText(en.brand)).toBeInTheDocument();
    expect(screen.getByLabelText(t.login)).toHaveFocus();
    const submit = screen.getByRole('button', { name: t.submit });
    expect(submit).toBeDisabled();
    await fireEvent.input(screen.getByLabelText(t.login), { target: { value: 'ramesh' } });
    expect(submit).toBeDisabled();
    await fireEvent.input(screen.getByLabelText(t.password), { target: { value: 'x' } });
    expect(submit).toBeEnabled();
  });

  it('says plainly when the login ID or password is wrong, and clears the password', async () => {
    render(SignIn);
    await type('ramesh', 'wrong');
    access.signIn.mockResolvedValueOnce(fail('bad_sign_in'));
    await fireEvent.click(screen.getByRole('button', { name: t.submit }));
    expect(await screen.findByRole('alert')).toHaveTextContent(t.wrong);
    expect(screen.getByLabelText(t.password)).toHaveValue('');
    expect(screen.getByLabelText(t.password)).toHaveFocus();
    expect(screen.getByLabelText(t.login)).toHaveValue('ramesh');
  });

  it('counts down a lockout and then lets the owner try again', async () => {
    vi.useFakeTimers();
    render(SignIn);
    await type('ramesh', 'wrong');
    access.signIn.mockResolvedValueOnce({ ...fail('too_many_tries'), wait: 3 });
    await fireEvent.click(screen.getByRole('button', { name: t.submit }));
    await vi.waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(t.tooMany(3));
    });
    expect(screen.getByLabelText(t.password)).toBeDisabled();
    await vi.advanceTimersByTimeAsync(1000);
    expect(screen.getByRole('alert')).toHaveTextContent(t.tooMany(2));
    await vi.advanceTimersByTimeAsync(2000);
    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.getByLabelText(t.password)).toBeEnabled();
  });

  it('signs in on Enter and welcomes the owner', async () => {
    render(SignIn);
    await type('Ramesh', 'Counter@2580');
    access.signIn.mockResolvedValueOnce({ ok: true, value: owner });
    await fireEvent.submit(screen.getByLabelText(t.password));
    await waitFor(() => {
      expect(session.status).toBe('signedIn');
    });
    expect(access.signIn).toHaveBeenCalledWith('Ramesh', 'Counter@2580');
    expect(toasts.items.at(-1)?.text).toBe(t.welcome('Ramesh'));
  });

  it('explains an expired session and the forgot-password help', async () => {
    session.expired = true;
    render(SignIn);
    expect(screen.getByRole('status')).toHaveTextContent(t.expired);
    const forgot = screen.getByRole('button', { name: t.forgot });
    expect(forgot).toHaveAttribute('aria-expanded', 'false');
    await fireEvent.click(forgot);
    expect(forgot).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByText(t.forgotHelp)).toBeInTheDocument();
  });

  it('shows other failures in plain words', async () => {
    render(SignIn);
    await type('ramesh', 'x');
    access.signIn.mockResolvedValueOnce(fail('storage_unavailable'));
    await fireEvent.click(screen.getByRole('button', { name: t.submit }));
    expect(await screen.findByRole('alert')).toHaveTextContent(en.errors.storage_unavailable);
  });
});

describe('Setup', () => {
  const s = en.setup;

  it('sends the whole form and shows each field error under its field', async () => {
    session.status = 'setup';
    render(Setup);
    expect(screen.getByLabelText(s.name)).toHaveFocus();
    await fireEvent.input(screen.getByLabelText(s.name), { target: { value: 'Ramesh' } });
    await fireEvent.input(screen.getByLabelText(s.login), { target: { value: 'r' } });
    await fireEvent.input(screen.getByLabelText(/^Email/), { target: { value: 'nope' } });
    await fireEvent.input(screen.getByLabelText(s.password), { target: { value: 'password' } });
    await fireEvent.input(screen.getByLabelText(s.confirm), { target: { value: 'password' } });
    access.setup.mockResolvedValueOnce(fail('validation', { login: 'login_format', email: 'email_invalid', password: 'password_weak' }));
    await fireEvent.click(screen.getByRole('button', { name: s.start }));
    expect(await screen.findByText(fieldMessage('login_format'))).toBeInTheDocument();
    expect(screen.getByText(fieldMessage('email_invalid'))).toBeInTheDocument();
    expect(screen.getByText(fieldMessage('password_weak'))).toBeInTheDocument();
    expect(access.setup).toHaveBeenCalledWith({ name: 'Ramesh', login: 'r', email: 'nope', password: 'password', confirm: 'password' });

    access.setup.mockResolvedValueOnce(fail('rule'));
    await fireEvent.click(screen.getByRole('button', { name: s.start }));
    expect(await screen.findByRole('alert')).toHaveTextContent(en.errors.rule);

    access.setup.mockResolvedValueOnce({ ok: true, value: owner });
    await fireEvent.click(screen.getByRole('button', { name: s.start }));
    await waitFor(() => {
      expect(session.status).toBe('signedIn');
    });
    expect(toasts.items.at(-1)?.text).toBe(s.done('Ramesh'));
  });
});
