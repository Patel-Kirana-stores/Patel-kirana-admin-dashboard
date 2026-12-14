import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { UpdateView } from '../api/updates';
import { settingsText } from '../i18n/settings';
import UpdatesCard from './UpdatesCard.svelte';

const api = vi.hoisted(() => ({ updateState: vi.fn(), checkForUpdate: vi.fn(), restartToUpdate: vi.fn() }));
vi.mock('../api/updates', () => api);
const toasts = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }));
vi.mock('../feedback/toasts.svelte', () => ({ toasts }));

const t = settingsText.updates;
const view = (v: Partial<UpdateView>): UpdateView => ({
  current: '0.1.0', enabled: true, latest: '', notes: '', ready: false, checking: false, checked: '', failed: false, ...v,
});
const ok = <T,>(value: T) => ({ ok: true as const, value });
const refused = { ok: false as const, code: 'storage_unavailable', rule: '', fields: {}, importError: null, wait: 0 };

afterEach(() => vi.clearAllMocks());

describe('UpdatesCard', () => {
  it('checks, then offers to restart into a downloaded version', async () => {
    api.updateState.mockResolvedValue(ok(view({})));
    render(UpdatesCard);
    expect(await screen.findByText(t.version('0.1.0'))).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(t.never);
    expect(screen.queryByRole('button', { name: t.restart })).toBeNull();

    api.checkForUpdate.mockResolvedValueOnce(ok(view({ latest: '0.1.0', checked: '2026-12-14T05:00:00Z' })));
    await fireEvent.click(screen.getByRole('button', { name: t.check }));
    expect(await screen.findByText(new RegExp(t.upToDate))).toBeInTheDocument();

    api.checkForUpdate.mockResolvedValueOnce(ok(view({ latest: '0.2.0', notes: 'Restore from the cloud', ready: true, checked: '2026-12-14T05:00:00Z' })));
    await fireEvent.click(screen.getByRole('button', { name: t.check }));
    expect(await screen.findByText(t.ready('0.2.0'))).toBeInTheDocument();
    expect(screen.getByText('Restore from the cloud')).toBeInTheDocument();

    api.restartToUpdate.mockResolvedValueOnce(refused);
    await fireEvent.click(screen.getByRole('button', { name: t.restart }));
    expect(toasts.error).toHaveBeenCalledTimes(1);
    api.restartToUpdate.mockResolvedValueOnce(ok(undefined));
    await fireEvent.click(screen.getByRole('button', { name: t.restart }));
    expect(api.restartToUpdate).toHaveBeenCalledTimes(2);
    expect(toasts.error).toHaveBeenCalledTimes(1);
  });

  it('says when updates are off, when a check failed, and shows refusals', async () => {
    api.updateState.mockResolvedValueOnce(ok(view({ enabled: false })));
    const first = render(UpdatesCard);
    expect(await screen.findByText(t.off)).toBeInTheDocument();
    expect(screen.queryByRole('button')).toBeNull();
    first.unmount();

    api.updateState.mockResolvedValueOnce(ok(view({ failed: true, checking: true })));
    render(UpdatesCard);
    expect(await screen.findByText(t.failed)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: t.checking })).toBeDisabled();
  });

  it('shows nothing until Go answers, and a toast when a check is refused', async () => {
    api.updateState.mockResolvedValueOnce(refused);
    const first = render(UpdatesCard);
    await Promise.resolve();
    expect(screen.queryByText(t.title)).toBeNull();
    first.unmount();

    api.updateState.mockResolvedValueOnce(ok(view({})));
    api.checkForUpdate.mockResolvedValueOnce(refused);
    render(UpdatesCard);
    await fireEvent.click(await screen.findByRole('button', { name: t.check }));
    expect(toasts.error).toHaveBeenCalledTimes(1);
  });
});
