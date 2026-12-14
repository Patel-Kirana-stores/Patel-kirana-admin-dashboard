import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { tick } from 'svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from './lib/test/fixtures';

const appInfo = vi.fn();
vi.mock('./lib/api/app', () => ({ appInfo }));
const list = vi.fn();
const summary = vi.fn();
vi.mock('./lib/api/catalog', () => ({ list, summary, lookup: vi.fn(), stale: vi.fn(), UNSORTED: 'none' }));
const access = { accessState: vi.fn(), signOut: vi.fn(), signIn: vi.fn(), setup: vi.fn() };
vi.mock('./lib/api/access', () => access);
const khataApi = { overview: vi.fn(), customer: vi.fn(), pick: vi.fn() };
vi.mock('./lib/api/khata', async (orig) => ({ ...(await orig<typeof import('./lib/api/khata')>()), ...khataApi }));

const { default: App } = await import('./App.svelte');
const { nav } = await import('./lib/stores/nav.svelte');
const { dialogs } = await import('./lib/feedback/dialogs.svelte');

const helper = { id: 'h1', name: 'Sunil', role: 'helper' };
const owner = { id: 'o1', name: 'Ramesh', role: 'owner' };
const metrics = { due: '₹0', owing: 0, givenToday: '₹0', givenCount: 0, receivedToday: '₹0', receivedCount: 0, customers: 0, overLimit: 0 };

function signedIn(m: typeof helper | null, needsSetup = false, expired = false): void {
  access.accessState.mockResolvedValue({ ok: true, value: { needsSetup, me: m, expired, hasRecoveryKey: true } });
}

beforeEach(() => {
  vi.resetAllMocks();
  appInfo.mockResolvedValue({ ok: true, value: { version: '0.1.0', pendingUploads: 0 } });
  list.mockResolvedValue({ ok: true, value: page([], { catalog: 0 }) });
  summary.mockResolvedValue({ ok: true, value: { products: 0, inactive: 0, stale: 0, staleDays: 30, changesWeek: 0 } });
  khataApi.overview.mockResolvedValue({ ok: true, value: { metrics, rows: [], counts: { all: 0, dues: 0, removed: 0 } } });
  khataApi.pick.mockResolvedValue({ ok: true, value: [] });
  access.signOut.mockResolvedValue({ ok: true, value: undefined });
  signedIn(helper);
  nav.show('prices');
});

describe('App', () => {
  it('opens on Products with the search box focused and the brand visible', async () => {
    render(App);
    expect(await screen.findByRole('heading', { name: 'Products' })).toBeInTheDocument();
    await tick();
    expect(screen.getByRole('img', { name: 'Patel Kirana Stores' })).toBeInTheDocument();
    expect(screen.getByText('Sunil')).toBeInTheDocument();
    expect(screen.getByRole('searchbox', { name: 'Search products' })).toHaveFocus();
    expect(screen.getByText('No products yet. Add one, or import a CSV file.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /^Settings/ })).toBeNull();
  });

  it('shows first-run setup, then the sign-in screen with the brand', async () => {
    signedIn(null, true);
    const { unmount } = render(App);
    expect(await screen.findByRole('heading', { name: 'Set up the shop' })).toBeInTheDocument();
    expect(screen.getByLabelText('Login ID')).toBeInTheDocument();
    unmount();
    signedIn(null, false, true);
    render(App);
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
    expect(screen.getByText('Patel Kirana Stores')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('For safety, sign in again');
  });

  it('switches tabs with Alt+2 and Alt+1 and focuses search with /', async () => {
    render(App);
    await screen.findByRole('heading', { name: 'Products' });
    await fireEvent.keyDown(window, { key: '2', altKey: true });
    expect(await screen.findByRole('searchbox', { name: 'Whose khata?' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /^Khata/ })).toHaveAttribute('aria-current', 'page');

    (document.activeElement as HTMLElement | null)?.blur();
    await fireEvent.keyDown(window, { key: '/' });
    await tick();
    await waitFor(() => {
      expect(screen.getByRole('searchbox', { name: 'Whose khata?' })).toHaveFocus();
    });

    await fireEvent.keyDown(window, { key: '1', altKey: true });
    expect(screen.getByRole('searchbox', { name: 'Search products' })).toBeInTheDocument();
  });

  it('opens quick entry with F2 and signs out with Ctrl+L', async () => {
    render(App);
    await screen.findByRole('heading', { name: 'Products' });
    await fireEvent.keyDown(window, { key: 'F2' });
    expect(await screen.findByRole('dialog', { name: 'Quick entry' })).toBeInTheDocument();
    await fireEvent.keyDown(window, { key: 'Escape' });
    signedIn(null);
    await fireEvent.keyDown(window, { key: 'l', ctrlKey: true });
    await waitFor(() => {
      expect(access.signOut).toHaveBeenCalled();
    });
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
  });

  it('shows Settings to the owner', async () => {
    signedIn(owner);
    render(App);
    const settings = await screen.findByRole('button', { name: /^Settings/ });
    expect(settings).toBeInTheDocument();
  });

  it('shows a plain-language banner when local data cannot be read', async () => {
    appInfo.mockResolvedValue({ ok: false, code: 'storage_unavailable', fields: {}, importError: null, rule: '', wait: 0 });
    render(App);
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't read the shop's data on this laptop.");
  });

  it('ignores keys that are not shortcuts, and every shortcut while a dialog is open', async () => {
    render(App);
    await screen.findByRole('heading', { name: 'Products' });
    await fireEvent.keyDown(window, { key: 'x' });
    expect(nav.tab).toBe('prices');
    void dialogs.ask({ title: 'Sure?', confirm: 'Yes' });
    await tick();
    await fireEvent.keyDown(window, { key: '2', altKey: true });
    expect(nav.tab).toBe('prices');
    dialogs.cancel();
  });
});
