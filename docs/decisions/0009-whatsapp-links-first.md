# 0009: WhatsApp messages open in the owner's WhatsApp first

Date: 2026-12-13 · Status: accepted

## Context

The owner wants every udhaar, payment and correction sent to the customer on
WhatsApp, in English or Marathi, plus reminders to customers who have owed for
30 days. The official WhatsApp Business Cloud API needs a Meta business
account, approved templates and a dedicated number, which the shop does not
have yet. There is no cloud server: the laptop syncs straight to the database
(free hosting), so nothing could queue or retry API sends.

## Decision

- **Go words every message** (`internal/whatsapp`), from the entry and the
  balance just after it, in English or Marathi (digits stay 1 2 3). Every
  message names Patel Kirana Stores and says thank you once.
- **The owner previews, then WhatsApp opens** through a `wa.me` link with the
  text typed in. The owner presses Send in WhatsApp; the app never sends by
  itself. Go opens the link through Windows, so the frontend still never
  touches the network (AGENTS.md §4).
- **Offered, not forced:** a WhatsApp button on the saved-entry toast (beside
  Undo), on every ledger line, and Remind in the reminders list. A customer
  without a mobile number gets no button.
- **The laptop remembers** which message was opened when
  (`whatsapp_opened`, local only, never synced; no text or phone number is
  stored), to mark lines as sent and show "Reminded 3 Dec". The last language
  used is offered first.
- **Reminders are owner-triggered** from a list of customers owing 30 days or
  more (measured from when the balance last went from settled to owing).
- **Test builds open nothing:** the server-mode build used for click-throughs
  and Playwright replaces the link opener with one that only logs.

## Consequences

- Messages come from the owner's own WhatsApp number, free, with no template
  approval; each one needs a click in WhatsApp.
- Delivery and read status are not tracked; "sent" means "opened in WhatsApp".
- The Cloud API (PRD F8) can come later as a second sender behind the same
  preview: the texts become its templates, and the opt-in rule applies then.
