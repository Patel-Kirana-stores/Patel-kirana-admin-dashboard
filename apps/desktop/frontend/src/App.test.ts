import { fireEvent, render, screen } from '@testing-library/svelte';
import { tick } from 'svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const appInfo = vi.fn();
const me = vi.fn();
vi.mock('./lib/api/app', () => ({ appInfo, me }));
const search = vi.fn();
const summary = vi.fn();
vi.mock('./lib/api/catalog', () => ({ search, summary, lookup: vi.fn(), stale: vi.fn() }));

const { default: App } = await import('./App.svelte');
const { nav } = await import('./lib/stores/nav.svelte');

beforeEach(() => {
  appInfo.mockReset();
  appInfo.mockResolvedValue({ ok: true, value: { version: '0.1.0', pendingUploads: 0 } });
  me.mockResolvedValue({ ok: true, value: { name: 'Helper', role: 'helper' } });
  search.mockResolvedValue({ ok: true, value: { mode: 'popular', rows: [], total: 0 } });
  summary.mockResolvedValue({ ok: true, value: { products: 0, inactive: 0, stale: 0, staleDays: 30, changesWeek: 0 } });
  nav.show('prices');
});

describe('App', () => {
  it('opens on Prices with the search box focused and the brand visible', async () => {
    render(App);
    await tick();
    expect(screen.getByRole('img', { name: 'Patel Kirana Stores' })).toBeInTheDocument();
    expect(screen.getByRole('complementary')).toHaveTextContent('Patel Kirana Stores');
    expect(screen.getByRole('heading', { name: 'Prices' })).toBeInTheDocument();
    expect(await screen.findAllByText('Helper')).toHaveLength(2); // name and role
    expect(screen.getByRole('status')).toHaveTextContent('All changes saved');
    expect(screen.getByRole('searchbox', { name: 'Search products' })).toHaveFocus();
    expect(screen.getByText('No products yet.')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('switches tabs with Alt+2 and Alt+1 and focuses search with /', async () => {
    render(App);
    await fireEvent.keyDown(window, { key: '2', altKey: true });
    expect(screen.getByText('Pick a customer to see their khata.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Khata' })).toHaveAttribute('aria-current', 'page');

    (document.activeElement as HTMLElement | null)?.blur();
    await fireEvent.keyDown(window, { key: '/' });
    await tick();
    expect(screen.getByRole('searchbox', { name: 'Search customers' })).toHaveFocus();

    await fireEvent.keyDown(window, { key: '1', altKey: true });
    expect(screen.getByRole('searchbox', { name: 'Search products' })).toBeInTheDocument();
  });

  it('switches tabs from the sidebar', async () => {
    render(App);
    await fireEvent.click(screen.getByRole('button', { name: 'Khata' }));
    expect(screen.getByText('No customers yet.')).toBeInTheDocument();
  });

  it('shows a plain-language banner when local data cannot be read', async () => {
    appInfo.mockResolvedValue({ ok: false, code: 'storage_unavailable' });
    render(App);
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't read the shop's data on this laptop.");
  });

  it('ignores keys that are not shortcuts', async () => {
    render(App);
    await fireEvent.keyDown(window, { key: 'x' });
    expect(nav.tab).toBe('prices');
  });
});
