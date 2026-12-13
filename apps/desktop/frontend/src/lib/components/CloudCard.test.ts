import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { CloudView } from '../api/cloud';
import { shop } from '../stores/shop.svelte';
import CloudCard from './CloudCard.svelte';
import Sidebar from './Sidebar.svelte';

const api = vi.hoisted(() => ({ connectCloud: vi.fn(), disconnectCloud: vi.fn(), cloudStatus: vi.fn() }));
vi.mock('../api/cloud', () => api);
const ask = vi.hoisted(() => vi.fn());
vi.mock('../feedback/dialogs.svelte', () => ({ dialogs: { ask } }));
const toasts = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }));
vi.mock('../feedback/toasts.svelte', () => ({ toasts }));

const view = (v: Partial<CloudView>): CloudView => ({ state: 'off', pending: 0, refused: 0, lastSync: '', ...v });
const ok = <T,>(value: T) => ({ ok: true as const, value });
const URL_ = 'postgresql://postgres.abc:pw@aws-0-ap-south-1.pooler.supabase.com:5432/postgres';

beforeEach(() => { shop.setCloud(view({})); });
afterEach(() => vi.clearAllMocks());

describe('CloudCard', () => {
  it('connects with a pasted connection string and clears it', async () => {
    api.connectCloud.mockResolvedValue(ok(view({ state: 'ok', pending: 4 })));
    render(CloudCard);
    expect(screen.getByRole('status')).toHaveTextContent('Not connected');
    const field = screen.getByLabelText(/Connection string/);
    expect(field).toHaveAttribute('type', 'password');
    await fireEvent.input(field, { target: { value: URL_ } });
    await fireEvent.click(screen.getByRole('button', { name: 'Connect' }));
    expect(api.connectCloud).toHaveBeenCalledWith(URL_);
    expect(toasts.success).toHaveBeenCalledWith('Connected to the cloud', expect.any(String));
    expect(await screen.findByText(/4 changes waiting/)).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Connected');
  });

  it('checks the string before calling Go, and shows Go’s refusal', async () => {
    render(CloudCard);
    const field = screen.getByLabelText(/Connection string/);
    await fireEvent.input(field, { target: { value: 'https://supabase.com/dashboard' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Connect' }));
    expect(api.connectCloud).not.toHaveBeenCalled();
    expect(screen.getByText(/starts with postgresql:\/\//)).toBeInTheDocument();

    api.connectCloud.mockResolvedValue({ ok: false, code: 'rule', rule: 'cloud_unreachable', fields: {}, importError: null, wait: 0 });
    await fireEvent.input(field, { target: { value: URL_ } });
    await fireEvent.click(screen.getByRole('button', { name: 'Connect' }));
    expect(await screen.findByText(/Couldn’t connect/)).toBeInTheDocument();
  });

  it('shows the last upload and refused rows, and disconnects only after asking', async () => {
    shop.setCloud(view({ state: 'ok', pending: 0, refused: 2, lastSync: '2026-12-13T09:30:00Z' }));
    render(CloudCard);
    expect(screen.getByText(/Last upload/)).toHaveTextContent('Nothing waiting');
    expect(screen.getByText(/2 changes refused/)).toBeInTheDocument();
    ask.mockResolvedValueOnce({ ok: false });
    await fireEvent.click(screen.getByRole('button', { name: 'Disconnect' }));
    expect(api.disconnectCloud).not.toHaveBeenCalled();
    ask.mockResolvedValueOnce({ ok: true });
    api.disconnectCloud.mockResolvedValue(ok(view({})));
    await fireEvent.click(screen.getByRole('button', { name: 'Disconnect' }));
    expect(api.disconnectCloud).toHaveBeenCalled();
    expect(toasts.success).toHaveBeenCalledWith('Disconnected from the cloud');
  });

  it('says when the cloud can’t be reached', () => {
    shop.setCloud(view({ state: 'failing', pending: 1 }));
    render(CloudCard);
    expect(screen.getByRole('status')).toHaveTextContent('Can’t reach the cloud');
    expect(screen.getByText(/Nothing uploaded yet · 1 change waiting/)).toBeInTheDocument();
  });
});

describe('Sidebar sync line', () => {
  const base = { active: 'prices' as const, onselect: vi.fn(), person: 'R', role: 'owner', onquick: vi.fn(), onsignout: vi.fn() };
  it.each([
    [{ pendingUploads: 0, cloud: 'ok' }, 'All changes saved Saved in the cloud'],
    [{ pendingUploads: 2, cloud: 'ok' }, '2 changes to upload Uploading to the cloud'],
    [{ pendingUploads: 2, cloud: 'failing' }, '2 changes to upload Can’t reach the cloud. Will retry.'],
    [{ pendingUploads: 2, cloud: 'off' }, '2 changes to upload Cloud sync is not set up yet'],
    [{ pendingUploads: 0, cloud: 'off' }, 'All changes saved On this laptop'],
    [{ pendingUploads: 3, cloud: 'ok', refused: 1 }, '1 change refused by the cloud See Settings > Cloud copy'],
  ])('%o', (props, text) => {
    render(Sidebar, { ...base, ...props });
    expect(screen.getByRole('status')).toHaveTextContent(text);
  });
});
