import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { dialogs } from '../feedback/dialogs.svelte';
import { DURATIONS, MAX_TOASTS, toasts } from '../feedback/toasts.svelte';
import { en } from '../i18n/en';
import ConfirmDialog from './ConfirmDialog.svelte';
import Toaster from './Toaster.svelte';

beforeEach(() => {
  toasts.clear();
  while (dialogs.current) dialogs.cancel();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('toasts', () => {
  it('shows each tone, keeps at most three, and hides itself', async () => {
    vi.useFakeTimers();
    render(Toaster);
    toasts.success('Saved', 'Tata Salt');
    toasts.error('Could not save');
    toasts.warning('Over the limit');
    toasts.show({ tone: 'info', text: 'Locked' });
    await vi.advanceTimersByTimeAsync(0);
    expect(toasts.items).toHaveLength(MAX_TOASTS);
    expect(screen.queryByText('Saved')).toBeNull();
    expect(screen.getByRole('alert')).toHaveTextContent('Could not save');
    await vi.advanceTimersByTimeAsync(DURATIONS.info + 1);
    expect(screen.queryByText('Locked')).toBeNull();
    expect(screen.getByText('Could not save')).toBeInTheDocument();
    await vi.advanceTimersByTimeAsync(DURATIONS.error);
    expect(toasts.items).toHaveLength(0);
  });

  it('runs an action once and can be dismissed', async () => {
    render(Toaster);
    const run = vi.fn();
    toasts.show({ text: '₹50 udhaar added', action: { label: 'Undo', run } });
    await fireEvent.click(await screen.findByRole('button', { name: 'Undo' }));
    expect(run).toHaveBeenCalledOnce();
    expect(screen.queryByText('₹50 udhaar added')).toBeNull();
    toasts.success('Saved');
    await fireEvent.click(await screen.findByRole('button', { name: en.feedback.dismiss }));
    expect(toasts.items).toHaveLength(0);
  });
});

describe('dialogs', () => {
  it('queues requests and answers them in order', async () => {
    const a = dialogs.ask({ title: 'First', confirm: 'OK' });
    const b = dialogs.alert('Second', 'Body');
    expect(dialogs.current?.title).toBe('First');
    dialogs.answer({ ok: true, reason: '', pin: '' });
    expect((await a).ok).toBe(true);
    expect(dialogs.current?.title).toBe('Second');
    dialogs.cancel();
    await b;
    expect(dialogs.current).toBeNull();
    dialogs.answer({ ok: true, reason: '', pin: '' }); // nothing open: ignored
  });

  it('confirms a danger question with facts, or cancels it', async () => {
    const answer = dialogs.ask({ title: 'Remove Sita?', body: 'She leaves the list.', facts: [['Owes', '₹0']], confirm: 'Remove', tone: 'danger' });
    const req = dialogs.current;
    if (!req) throw new Error('no dialog');
    render(ConfirmDialog, { req });
    expect(screen.getByRole('dialog', { name: 'Remove Sita?' })).toBeInTheDocument();
    expect(screen.getByText('₹0')).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Remove' }));
    expect(await answer).toEqual({ ok: true, reason: '', pin: '' });
    const second = dialogs.ask({ title: 'Again?', confirm: 'Yes', cancel: 'No' });
    const req2 = dialogs.current;
    if (!req2) throw new Error('no dialog');
    render(ConfirmDialog, { req: req2 });
    await fireEvent.click(screen.getByRole('button', { name: 'No' }));
    expect((await second).ok).toBe(false);
  });

  it('needs a reason and PIN, and keeps the reason when the check fails', async () => {
    const check = vi.fn().mockResolvedValueOnce('Wrong PIN.').mockResolvedValueOnce(null);
    const answer = dialogs.ask({ title: 'Reverse entry', confirm: 'Reverse', reason: { label: 'Reason' }, pin: { label: 'Owner PIN' }, check });
    const req = dialogs.current;
    if (!req) throw new Error('no dialog');
    render(ConfirmDialog, { req });
    await fireEvent.click(screen.getByRole('button', { name: 'Reverse' }));
    expect(screen.getByText(en.feedback.reasonRequired)).toBeInTheDocument();
    expect(screen.getByText(en.feedback.pinRequired)).toBeInTheDocument();
    expect(check).not.toHaveBeenCalled();
    await fireEvent.input(screen.getByLabelText('Reason'), { target: { value: ' typed twice ' } });
    await fireEvent.input(screen.getByLabelText('Owner PIN'), { target: { value: '0000' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Reverse' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Wrong PIN.');
    expect(screen.getByLabelText('Reason')).toHaveValue(' typed twice ');
    expect(screen.getByLabelText('Owner PIN')).toHaveValue('');
    await fireEvent.input(screen.getByLabelText('Owner PIN'), { target: { value: '1357' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Reverse' }));
    await waitFor(async () => {
      expect(await answer).toEqual({ ok: true, reason: 'typed twice', pin: '1357' });
    });
    expect(check).toHaveBeenLastCalledWith({ ok: true, reason: 'typed twice', pin: '1357' });
  });
});
