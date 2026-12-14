import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { DayClose } from '../api/khata';
import { fail } from '../test/fixtures';

const api = { day: vi.fn() };
vi.mock('../api/khata', async (orig) => ({ ...(await orig<typeof import('../api/khata')>()), ...api }));

const { default: DayDialog } = await import('./DayDialog.svelte');

const report = (back: number, extra: Partial<DayClose> = {}): { ok: true; value: DayClose } => ({
  ok: true,
  value: {
    date: `2026-12-${13 - back}T00:00:00+05:30`, back, given: '₹200', givenCount: 2, received: '₹80', receivedCount: 1,
    cash: '₹50', upi: '₹30', receivedOther: '', newCustomers: ['Ramesh', 'Sunita'], ...extra,
  },
});

beforeEach(() => {
  vi.resetAllMocks();
});

describe('DayDialog', () => {
  it('shows today, and steps back a day and forward again', async () => {
    api.day.mockImplementation((back: number) => Promise.resolve(report(back, back ? { newCustomers: [], receivedOther: '₹10' } : {})));
    render(DayDialog, { onclose: vi.fn() });
    expect(await screen.findByRole('dialog', { name: 'Today, 13 Dec 2026' })).toBeInTheDocument();
    for (const text of ['₹200', '₹80', '₹50', '₹30', '2 entries', '1 entry', 'Ramesh, Sunita']) {
      expect(screen.getByText(text)).toBeInTheDocument();
    }
    expect(screen.queryByText('Not recorded')).toBeNull();
    expect(screen.getByRole('button', { name: 'Later day' })).toBeDisabled();
    await fireEvent.click(screen.getByRole('button', { name: 'Earlier day' }));
    expect(await screen.findByRole('dialog', { name: 'Yesterday, 12 Dec 2026' })).toBeInTheDocument();
    expect(screen.getByText('Not recorded')).toBeInTheDocument();
    expect(screen.getByText('None')).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Earlier day' }));
    expect(await screen.findByRole('dialog', { name: '11 Dec 2026' })).toBeInTheDocument();
    await fireEvent.click(screen.getByRole('button', { name: 'Later day' }));
    await waitFor(() => {
      expect(api.day).toHaveBeenLastCalledWith(1);
    });
  });

  it('says when the figures cannot be read', async () => {
    api.day.mockResolvedValue(fail('storage_unavailable'));
    render(DayDialog, { onclose: vi.fn() });
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't read the shop's data");
  });
});
