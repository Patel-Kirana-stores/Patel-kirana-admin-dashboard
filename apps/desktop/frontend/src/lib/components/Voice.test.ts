import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { VoiceStatus } from '../api/voice';
import { VoiceCheck } from '../voice/check.svelte';
import VoiceCard from './VoiceCard.svelte';
import VoiceCheckDialog from './VoiceCheckDialog.svelte';

const api = vi.hoisted(() => ({ voiceStatus: vi.fn(), connectVoice: vi.fn(), disconnectVoice: vi.fn(), hear: vi.fn(), prepare: vi.fn(), listen: vi.fn(), onWake: vi.fn(() => () => undefined) }));
vi.mock('../api/voice', () => api);
const ask = vi.hoisted(() => vi.fn());
vi.mock('../feedback/dialogs.svelte', () => ({ dialogs: { ask } }));
const toasts = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn(), warning: vi.fn() }));
vi.mock('../feedback/toasts.svelte', () => ({ toasts }));

const ACCOUNT = '0123456789abcdef0123456789abcdef';
const TOKEN = 'tok_EXAMPLE-only-for-tests-123';
const status = (v: Partial<VoiceStatus>): VoiceStatus => ({ ready: true, laptop: true, cloud: false, account: '', folder: 'C:\\voice', wake: false, ...v });
const ok = <T,>(value: T) => ({ ok: true as const, value });
const row = (id: string, name: string) => ({ id, name, phone: '9876543210', note: '', balance: '₹40', state: 'due', dueDays: 1, overLimit: false, limit: '', active: true });

afterEach(() => vi.clearAllMocks());

describe('VoiceCard', () => {
  it('connects Cloudflare with an account ID and a hidden token', async () => {
    api.voiceStatus.mockResolvedValue(ok(status({})));
    api.connectVoice.mockResolvedValue(ok(status({ cloud: true, account: 'cdef' })));
    render(VoiceCard);
    expect(await screen.findByRole('status')).toHaveTextContent('Cloudflare not connected');
    expect(screen.getByText(/installed/)).toBeInTheDocument();
    const token = screen.getByLabelText(/API token/);
    expect(token).toHaveAttribute('type', 'password');
    await fireEvent.click(screen.getByRole('button', { name: 'Connect' }));
    expect(api.connectVoice).not.toHaveBeenCalled();
    expect(screen.getByText(/32 letters and digits/)).toBeInTheDocument();
    await fireEvent.input(screen.getByLabelText(/Account ID/), { target: { value: ACCOUNT } });
    await fireEvent.input(token, { target: { value: TOKEN } });
    await fireEvent.click(screen.getByRole('button', { name: 'Connect' }));
    expect(api.connectVoice).toHaveBeenCalledWith(ACCOUNT, TOKEN);
    expect(toasts.success).toHaveBeenCalledWith('Cloudflare connected', expect.any(String));
    expect(screen.getByRole('status')).toHaveTextContent('…cdef');
  });

  it('shows Cloudflare’s refusal and disconnects after asking', async () => {
    api.voiceStatus.mockResolvedValue(ok(status({})));
    api.connectVoice.mockResolvedValue({ ok: false, code: 'rule', rule: 'voice_cloud_refused', fields: {}, importError: null, wait: 0 });
    render(VoiceCard);
    await fireEvent.input(await screen.findByLabelText(/Account ID/), { target: { value: ACCOUNT } });
    await fireEvent.input(screen.getByLabelText(/API token/), { target: { value: TOKEN } });
    await fireEvent.click(screen.getByRole('button', { name: 'Connect' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('refused');

    api.connectVoice.mockResolvedValue({ ok: false, code: 'validation', rule: '', fields: { token: 'invalid' }, importError: null, wait: 0 });
    await fireEvent.click(screen.getByRole('button', { name: 'Connect' }));
    expect(await screen.findByText('Paste the whole token.')).toBeInTheDocument();
  });

  it('switches “Okay Khata” on and off, and remembers it', async () => {
    api.voiceStatus.mockResolvedValue(ok(status({ cloud: true, account: 'cdef' })));
    api.listen.mockResolvedValue(ok(status({ wake: false })));
    localStorage.removeItem('pks.voice.wake');
    render(VoiceCard);
    const box = await screen.findByRole('checkbox', { name: /Okay Khata/ });
    expect(box).toBeChecked();
    await fireEvent.click(box);
    expect(localStorage.getItem('pks.voice.wake')).toBe('off');
    expect(api.listen).toHaveBeenLastCalledWith(false);
    await fireEvent.click(box);
    expect(api.listen).toHaveBeenLastCalledWith(true);
  });

  it('disconnects only when the owner says yes', async () => {
    api.voiceStatus.mockResolvedValue(ok(status({ cloud: true, account: 'cdef' })));
    api.disconnectVoice.mockResolvedValue(ok(status({})));
    render(VoiceCard);
    ask.mockResolvedValueOnce({ ok: false });
    await fireEvent.click(await screen.findByRole('button', { name: 'Disconnect' }));
    expect(api.disconnectVoice).not.toHaveBeenCalled();
    ask.mockResolvedValueOnce({ ok: true });
    await fireEvent.click(screen.getByRole('button', { name: 'Disconnect' }));
    expect(api.disconnectVoice).toHaveBeenCalled();
    expect(await screen.findByRole('status')).toHaveTextContent('not connected');
  });
});

describe('VoiceCheckDialog', () => {
  it('asks which Ramesh, answered with a number key, and offers to add a new name', async () => {
    const list = new VoiceCheck('Ramesh 50 udhaar, Mohan 20 udhaar', [
      { customerId: '', query: 'Ramesh', amount: '50', kind: 'udhaar', method: '', choices: [row('c1', 'Ramesh Kumar'), row('c3', 'Ramesh Patel')] },
      { customerId: '', query: 'Mohan', amount: '20', kind: 'udhaar', method: '', choices: [] },
    ]);
    render(VoiceCheckDialog, { list });
    expect(screen.getByText('Check 2 entries')).toBeInTheDocument();
    expect(screen.getByText('Heard: “Ramesh 50 udhaar, Mohan 20 udhaar”')).toBeInTheDocument();
    expect(screen.getByText('Which Ramesh?')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Ramesh Patel · …3210 · Owes ₹40/ })).toBeInTheDocument();
    expect(screen.getByText('No customer called Mohan')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Add Mohan as a new customer' })).toBeInTheDocument();
    await fireEvent.keyDown(screen.getByRole('dialog'), { key: '2' });
    expect(list.rows[0]?.customer?.name).toBe('Ramesh Patel');
    expect(screen.getByRole('button', { name: 'Save all 2' })).toBeInTheDocument();
    await fireEvent.click(screen.getAllByRole('button', { name: 'Payment' })[0] as HTMLElement);
    expect(screen.getAllByRole('button', { name: 'UPI' })).toHaveLength(1);
    await fireEvent.click(screen.getAllByRole('button', { name: 'Remove this entry' })[1] as HTMLElement);
    expect(list.rows).toHaveLength(1);
    expect(await screen.findByRole('button', { name: 'Save entry' })).toBeInTheDocument();
  });
});
