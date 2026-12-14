import { afterEach, describe, expect, it, vi } from 'vitest';
import { nav } from './nav.svelte';
import { WhatsAppState } from './whatsapp.svelte';

afterEach(() => {
  vi.useRealTimers();
  document.body.innerHTML = '';
});

describe('WhatsAppState focus', () => {
  it('puts the cursor back on the button that opened the preview', () => {
    vi.useFakeTimers();
    const w = new WhatsAppState();
    const button = document.createElement('button');
    document.body.append(button);
    button.focus();
    w.preview('c1', 'e1');
    expect(w.target).toEqual({ customerId: 'c1', entryId: 'e1' });
    document.body.focus();
    const before = nav.focusSearchRequest;
    w.close();
    vi.runAllTimers();
    expect(w.target).toBeNull();
    expect(document.activeElement).toBe(button);
    expect(nav.focusSearchRequest).toBe(before);
  });

  it('goes to the search box when that button is gone (a toast)', () => {
    vi.useFakeTimers();
    const w = new WhatsAppState();
    const button = document.createElement('button');
    document.body.append(button);
    button.focus();
    w.preview('c1', 'e1');
    button.remove();
    const before = nav.focusSearchRequest;
    w.close();
    vi.runAllTimers();
    expect(nav.focusSearchRequest).toBe(before + 1);
  });

  it('counts opened messages', () => {
    const w = new WhatsAppState();
    w.opened();
    w.opened();
    expect(w.sent).toBe(2);
  });
});
