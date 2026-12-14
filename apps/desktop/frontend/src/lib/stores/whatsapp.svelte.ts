// Which WhatsApp message is being previewed, if any. Any screen or toast
// asks for one; App shows the dialog. Kept tiny so the start-up bundle
// doesn't carry the dialog itself.
import type { MessageTarget } from '../api/messages';
import { nav } from './nav.svelte';

export class WhatsAppState {
  target = $state<MessageTarget | null>(null);
  /** the reminders list is open */
  dueOpen = $state(false);
  /** counts messages opened, so screens showing a ledger can refresh */
  sent = $state(0);

  /** where the cursor was when the preview opened */
  private returnTo: HTMLElement | null = null;

  /** preview shows the message for an entry, or a reminder when entryId is ''. */
  preview(customerId: string, entryId: string): void {
    const el = document.activeElement;
    this.returnTo = el instanceof HTMLElement && el !== document.body ? el : null;
    this.target = { customerId, entryId };
  }

  /**
   * close hides the preview and puts the cursor back where it was. A
   * toast's button is gone by then, so the cursor goes to the search box,
   * ready for the next customer.
   */
  close(): void {
    this.target = null;
    const el = this.returnTo;
    this.returnTo = null;
    setTimeout(() => {
      if (el?.isConnected) el.focus();
      else nav.focusSearch();
    }, 0);
  }

  opened(): void {
    this.sent += 1;
  }
}

/** whatsapp is the app's one message preview state. */
export const whatsapp = new WhatsAppState();
