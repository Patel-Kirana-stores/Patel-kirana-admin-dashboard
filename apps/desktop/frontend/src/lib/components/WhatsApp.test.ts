import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { DueRow, MessageView } from '../api/messages';
import { toasts } from '../feedback/toasts.svelte';
import { formatPhone } from '../format';
import { whatsapp } from '../stores/whatsapp.svelte';
import { customerDetail, customerRow, fail, line, ruleFail } from '../test/fixtures';

const api = { preview: vi.fn(), open: vi.fn(), due: vi.fn() };
vi.mock('../api/messages', () => api);

const { default: WhatsAppDialog } = await import('./WhatsAppDialog.svelte');
const { default: DueDialog } = await import('./DueDialog.svelte');
const { default: LedgerList } = await import('./LedgerList.svelte');
const { messageAction } = await import('../stores/khata.svelte');

const target = { customerId: 'c1', entryId: 'e1' };

function view(extra: Partial<MessageView> = {}): { ok: true; value: MessageView } {
  return {
    ok: true,
    value: { kind: 'udhaar', lang: 'mr', customer: 'Ramesh Kumar', phone: '9000000101', text: 'नमस्कार Ramesh Kumar,\n₹320 उधारी', canOpen: true, ...extra },
  };
}

beforeEach(() => {
  vi.resetAllMocks();
  toasts.clear();
  whatsapp.close();
  whatsapp.dueOpen = false;
});

describe('WhatsAppDialog', () => {
  it('shows the message in the language used last, and switches language', async () => {
    api.preview.mockImplementation((_t: unknown, lang: string) =>
      Promise.resolve(lang === 'en' ? view({ lang: 'en', text: 'Namaste Ramesh Kumar,\n₹320 added' }) : view()),
    );
    render(WhatsAppDialog, { props: { target, onclose: vi.fn(), onopened: vi.fn() } });
    expect(await screen.findByTestId('whatsapp-text')).toHaveTextContent('₹320 उधारी');
    expect(api.preview).toHaveBeenCalledWith(target, '');
    expect(screen.getByText('Ramesh Kumar')).toBeInTheDocument();
    expect(screen.getByText('90000 00101')).toBeInTheDocument();
    expect(screen.getByText('Udhaar')).toBeInTheDocument();
    expect(screen.getByRole('radio', { name: 'मराठी' })).toHaveAttribute('aria-checked', 'true');
    await fireEvent.click(screen.getByRole('radio', { name: 'English' }));
    await waitFor(() => {
      expect(screen.getByTestId('whatsapp-text')).toHaveTextContent('₹320 added');
    });
    expect(screen.getByRole('radio', { name: 'English' })).toHaveAttribute('aria-checked', 'true');
    expect(screen.getByTestId('whatsapp-text')).toHaveAttribute('lang', 'en');
  });

  it('opens WhatsApp in the chosen language, toasts and closes', async () => {
    api.preview.mockResolvedValue(view());
    api.open.mockResolvedValue(view());
    const onclose = vi.fn();
    const onopened = vi.fn();
    render(WhatsAppDialog, { props: { target, onclose, onopened } });
    await fireEvent.click(await screen.findByRole('button', { name: 'Open WhatsApp' }));
    expect(api.open).toHaveBeenCalledWith(target, 'mr');
    await waitFor(() => {
      expect(onclose).toHaveBeenCalledOnce();
    });
    expect(onopened).toHaveBeenCalledOnce();
    expect(toasts.items[0]).toMatchObject({ tone: 'success', text: 'WhatsApp opened for Ramesh Kumar' });
    expect(toasts.items[0]?.detail).toContain('Nothing is sent until you do');
  });

  it('opens on Enter', async () => {
    api.preview.mockResolvedValue(view());
    api.open.mockResolvedValue(view());
    render(WhatsAppDialog, { props: { target, onclose: vi.fn(), onopened: vi.fn() } });
    const text = await screen.findByTestId('whatsapp-text');
    await fireEvent.keyDown(text, { key: 'Enter' });
    expect(api.open).toHaveBeenCalledOnce();
  });

  it('cannot open without a mobile number, and says why', async () => {
    api.preview.mockResolvedValue(view({ phone: '', canOpen: false }));
    render(WhatsAppDialog, { props: { target, onclose: vi.fn(), onopened: vi.fn() } });
    expect(await screen.findByRole('note')).toHaveTextContent('no mobile number');
    expect(screen.getByRole('button', { name: 'Open WhatsApp' })).toBeDisabled();
    const text = screen.getByTestId('whatsapp-text');
    await fireEvent.keyDown(text, { key: 'Enter' });
    expect(api.open).not.toHaveBeenCalled();
  });

  it('shows a failure to open and stays open', async () => {
    api.preview.mockResolvedValue(view());
    api.open.mockResolvedValue(ruleFail('no_phone'));
    const onclose = vi.fn();
    render(WhatsAppDialog, { props: { target, onclose, onopened: vi.fn() } });
    await fireEvent.click(await screen.findByRole('button', { name: 'Open WhatsApp' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Add one to send on WhatsApp');
    expect(onclose).not.toHaveBeenCalled();
  });

  it('cancel closes without opening', async () => {
    api.preview.mockResolvedValue(view());
    const onclose = vi.fn();
    render(WhatsAppDialog, { props: { target, onclose, onopened: vi.fn() } });
    await fireEvent.click(await screen.findByRole('button', { name: 'Cancel' }));
    expect(onclose).toHaveBeenCalled();
    expect(api.open).not.toHaveBeenCalled();
  });

  it('says when the message cannot be written', async () => {
    api.preview.mockResolvedValue(fail('not_found'));
    render(WhatsAppDialog, { props: { target, onclose: vi.fn(), onopened: vi.fn() } });
    expect(await screen.findByRole('alert')).toHaveTextContent('no longer exists');
    expect(screen.queryByRole('button', { name: 'Open WhatsApp' })).toBeNull();
  });
});

describe('DueDialog', () => {
  const row = (id: string, name: string, extra: Partial<DueRow> = {}, phone = '9000000101'): DueRow => ({
    customer: customerRow(id, name, { balance: '₹780', state: 'due', dueDays: 41, phone }),
    lastReminded: '',
    ...extra,
  });

  it('lists customers owing 30+ days and opens a reminder preview', async () => {
    api.due.mockResolvedValue({ ok: true, value: [row('c1', 'Mohammed'), row('c2', 'Rakesh', { lastReminded: '2026-12-01T05:00:00Z' }, '')] });
    render(DueDialog, { onclose: vi.fn() });
    expect(await screen.findByText('Mohammed')).toBeInTheDocument();
    expect(screen.getByText('41 days · Not reminded yet')).toBeInTheDocument();
    expect(screen.getByText(/Reminded 1 Dec/)).toBeInTheDocument();
    expect(screen.getByText('No mobile number')).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: 'Remind' })).toHaveLength(1);
    await fireEvent.click(screen.getByRole('button', { name: 'Remind' }));
    expect(whatsapp.target).toEqual({ customerId: 'c1', entryId: '' });
  });

  it('reloads after a reminder was opened', async () => {
    api.due.mockResolvedValue({ ok: true, value: [row('c1', 'Mohammed')] });
    render(DueDialog, { onclose: vi.fn() });
    await screen.findByText('Mohammed');
    whatsapp.opened();
    await waitFor(() => {
      expect(api.due).toHaveBeenCalledTimes(2);
    });
  });

  it('says when nobody is due, or the list cannot be read', async () => {
    api.due.mockResolvedValue({ ok: true, value: [] });
    const first = render(DueDialog, { onclose: vi.fn() });
    expect(await screen.findByText('Nobody has owed for 30 days or more.')).toBeInTheDocument();
    first.unmount();
    api.due.mockResolvedValue(fail('storage_unavailable'));
    render(DueDialog, { onclose: vi.fn() });
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});

describe('LedgerList WhatsApp buttons', () => {
  it('offers WhatsApp on every line when there is a phone, marking sent ones', async () => {
    render(LedgerList, { lines: [line('e1', { messaged: true }), line('e2', { amount: '₹90' })], total: 2, customerId: 'c1', hasPhone: true });
    const sent = screen.getByRole('button', { name: 'Sent on WhatsApp. Send Udhaar ₹50 on WhatsApp' });
    expect(sent).toHaveClass('sent');
    const fresh = screen.getByRole('button', { name: 'Send Udhaar ₹90 on WhatsApp' });
    expect(fresh).not.toHaveClass('sent');
    await fireEvent.click(fresh);
    expect(whatsapp.target).toEqual({ customerId: 'c1', entryId: 'e2' });
  });

  it('hides WhatsApp without a phone', () => {
    render(LedgerList, { lines: [line('e1')], total: 1, customerId: 'c1', hasPhone: false });
    expect(screen.queryByRole('button', { name: /WhatsApp/ })).toBeNull();
  });
});

describe('messageAction', () => {
  const saved = (phone: string) => ({
    entryId: 'e9', kind: 'udhaar', amount: '₹10', overLimit: false, canUndo: true, replayed: false,
    customer: customerDetail('c1', 'Ramesh', {}, { phone }),
  });

  it('is a WhatsApp button only when the customer has a phone', () => {
    expect(messageAction(saved(''), 'second')).toEqual({});
    const a = messageAction(saved('9000000101'), 'second');
    expect(a.second?.label).toBe('WhatsApp');
    a.second?.run();
    expect(whatsapp.target).toEqual({ customerId: 'c1', entryId: 'e9' });
    expect(messageAction(saved('9000000101'), 'action').action?.label).toBe('WhatsApp');
  });
});

describe('toast second button', () => {
  it('runs only the button pressed', async () => {
    const undo = vi.fn();
    const send = vi.fn();
    const { default: Toaster } = await import('./Toaster.svelte');
    render(Toaster);
    toasts.show({ text: 'Saved', action: { label: 'Undo', run: undo }, second: { label: 'WhatsApp', run: send } });
    const button = await screen.findByRole('button', { name: 'WhatsApp' });
    // Two buttons sit under the message so it keeps its width.
    expect(button.closest('.text')).not.toBeNull();
    expect(screen.getByRole('button', { name: 'Undo' }).closest('.actions')).toBe(button.closest('.actions'));
    await fireEvent.click(button);
    expect(send).toHaveBeenCalledOnce();
    expect(undo).not.toHaveBeenCalled();
    expect(toasts.items).toHaveLength(0);
  });
});

describe('formatPhone', () => {
  it('spaces a mobile number and leaves anything else alone', () => {
    expect(formatPhone('9000000101')).toBe('90000 00101');
    expect(formatPhone('12345')).toBe('12345');
  });
});
