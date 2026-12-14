# PRD: Patel Kirana Stores, Store Manager

Version 1.0 · 2026-12-11 · Owner: Patel Kirana Stores

- **What** we are building → this file
- **How it looks** → [DESIGN.md](DESIGN.md)
- **How we build it** → [AGENTS.md](AGENTS.md)

---

## 1. Summary

A Windows desktop app for the counter laptop, with a phone app later, that answers the two questions asked all day at Patel Kirana Stores:

1. **"What's the price now?"**
2. **"How much does this customer owe?"**

It answers them instantly, works with no internet or power, and never loses a khata (credit book) entry. It **replaces the paper khata book completely**, so everything is written in one place, never two.

## 2. Context

- Patel Kirana Stores is a **counter-service** kirana. Customers ask, and staff fetch from the shelves behind the counter. It is not a self-service mart: no barcode billing, no queues. Each interaction lasts seconds.
- The shop is small and everyone knows where things are, so **item locations and shelf maps are out of scope**.
- Regular customers sometimes take goods on credit (*udhaar*), e.g. a ₹110 purchase when they only have ₹100. Today this goes in a paper book.
- **Internet and electricity are unreliable.** The app must keep working through both and catch up on its own.

## 3. Users

| User | Can do |
|---|---|
| **Owner** (Patel family) | Everything: prices, reversals, reports, settings, devices, backups |
| **Helper** (family or staff at the counter) | Search prices, add khata entries, add customers. Cannot change prices, reverse entries or change settings. Reports visible only if the owner allows it. |
| **Customer** (indirect) | Receives WhatsApp confirmations and statements (P1), only after opting in |

## 4. Goals and success metrics

| Goal | Metric |
|---|---|
| Price lookup faster than asking around | Keystroke to results ≤ 30 ms; typical lookup ≤ 3 s end to end |
| Khata entry faster than writing in the book | Pick customer + amount + save ≤ 5 s |
| Never lose an entry | 0 lost and 0 duplicated entries, proven by automated sync and crash tests and a monthly restore drill |
| Works without internet or power | 100 % of P0 features work offline; sync catches up automatically |
| Paper book retired | Paper khata closed on launch day and not used again within 30 days |
| Prices stay current | < 5 % of active products have a price older than 30 days |

## 5. Non-goals (v1)

- Barcode scanning, POS billing, GST invoices
- Shelf maps or item locations
- Online ordering and delivery
- Full accounting, payroll
- A multi-store UI. The **data model is multi-store-ready** (`store_id` everywhere) so the product can later serve other stores.

## 6. Features

Priorities: **P0** = needed for launch, **P1** = soon after launch, **P2** = later.

### F1 Price lookup (P0)
- The search box is focused on launch and whenever `/` or `Ctrl+K` is pressed.
- Matches product name (English and Marathi), brand, size and **aliases** (local-language names in any script, common misspellings, e.g. "namak" → Tata salt 1 kg). Case- and accent-insensitive, typo-tolerant (1 edit for words of 4+ characters).
- Each result shows the name with the Marathi name under it, brand and category, size, selling price, MRP (if different) and "price checked N days ago", with a warning when older than 30 days.
- **Browse category by category:** chips for each category and its subcategories, with counts, narrow the list; a search runs inside the chosen category. The list shows 25 products a page with "1–25 of 64" and Previous / Next (also `PgUp` / `PgDn`).
- **Voice entry** (ADR 0011–0013): say **"PKS"** (the letters; "Okay Khata" also works; Windows listens offline for just those words), or press `F3` or **Speak** on the Khata screen, and say one or more entries in plain words: "Ramesh took 330 udhaar, Sunita paid 200 UPI". It works in Hinglish, Hindi, Marathi and English, including the counter's Marathi: "कांबळेचे 200 रुपये मांडा", "पटेलनी 500 दिले", "जाधवांकडून साडेतीनशे रोख आले" (name endings, polite plurals, Marathi numbers such as दोनशे and अडीचशे). Cloudflare Workers AI understands it in seconds (free up to about 2,500 entries a day); without internet, the laptop model does (slower). A single sure entry opens at the check. Otherwise a check list asks "Which Ramesh?" (1–3) or offers to add a new customer, then **Save all**. Nothing is saved or added without the owner.

**Acceptance:** with 3,000 products, results update in ≤ 30 ms per keystroke on the reference laptop (§7). No network call is involved.

### F2 Products and prices (P0, owner only)
- Add or edit a product on its own page: name, Marathi name, **category**, brand, size/unit, selling price, MRP; behind "More details": cost price, local names (aliases), supplier, shown/hidden.
- **The owner makes the categories** and subcategories (English and Marathi names), and renames or deletes them; deleting keeps the products, not sorted (ADR 0008). The app **suggests a category from the products already sorted**; the owner confirms or changes it in a two-step picker. CSV import matches existing category names and suggests the rest.
- **Mark price checked** without changing the price (resets the staleness clock).
- **Price history** per product: who, when, old → new, source (manual, import, invoice). History is never overwritten.
- **Stale prices** list: not checked in 30 days (configurable), most-searched first; a one-line notice above the list says how many.
- CSV import for the initial catalogue, with a preview and row-level errors before anything is saved.

**Acceptance:** every price change writes a history row. Helpers cannot edit products, and this is enforced in the Go engine, not only hidden in the UI. A category that doesn't exist is refused when saving a product. Listing a page with category counts takes ≤ 2 ms for 3,000 products.

### F3 Khata, the customer credit book (P0)
- **Customer:** name, phone (optional), note (nickname, locality), WhatsApp opt-in with date (P1), optional credit limit (warning only, never blocks).
- **Counter flow, one step at a time** (DESIGN.md §6.4): type a name (only the best five matches show; empty = five most recent; "Add new customer" when nobody matches) → amount (↑/↓ ±₹10, Shift ±₹100, shown in words) and an optional note → **Udhaar given** (`U`) or **Payment received** (`R`) → a **check** with balance before → after (a payment also says **Cash** or **UPI**: cash unless changed, keys `C` / `U`) → `Enter` saves → back to the name box. Works fully by keyboard; the same steps open from any screen with `F2`.
- **Safe saves:** nothing saves without the check step, and `Enter` alone on the amount never saves. Go warns about the same entry within 10 minutes, five times the customer's usual amount (median of their last 20, once they have 3 entries and the amount is ₹500+), ₹10,000 or more, going over the credit limit, paying more than is owed (the rest becomes an advance) and paise; a warned entry needs `Ctrl+Enter`. Each check gives the entry an ID that saves once, so a double press or a retry can't add it twice.
- **Day summary** (Khata → Day summary): udhaar given, payments received split into cash and UPI, and new customers, for today or any earlier day; reversed entries are left out.
- **Namesakes:** adding a customer whose name matches an existing one (same letters, or one letter apart in names of 8+ letters) shows them first; adding anyway needs a note to tell them apart.
- **Balance** is always the sum of entries, shown large. The ledger lists entries newest first, each with its sync state (on laptop / in cloud).
- **Corrections:** **Reverse** adds an opposite entry linked to the original, with a required reason. For a slip just made, the owner can **Undo** it within 2 minutes (toast button or `Ctrl+Z`, after a confirm; a reversal with the reason "Undone right after entry"). Entries are **never edited or deleted**. Every reversal and undo goes to the security log.
- **Removing a customer** hides them from lists (owner, after a confirm) and is allowed only when the balance is zero; their entries stay. The owner can bring them back.
- **Opening balances:** on launch day, each customer's balance from the paper book is entered once as an *opening balance* entry, and the paper book is closed.
- **Dues list:** all customers with a balance above zero, sortable by amount and by age of the oldest unpaid credit.
- **Statement** (P1): date range, opening balance, entries, closing balance; print or PDF.

**Acceptance:** an entry is saved locally in ≤ 20 ms and visible at once; it survives a forced kill and a power loss after it's shown as saved; a reversal needs a reason.

### F4 Offline-first sync and backups (P0)
- All data lives locally in SQLite. Every change also goes to an **outbox**.
- A background worker pushes the outbox when online and pulls changes from other devices. It retries with backoff and is idempotent by entry ID, so nothing is lost or saved twice.
- **Sync badge** with four states: *All saved* · *Offline, N waiting* · *Uploading N* · *Problem* (click for details).
- Warning when entries have waited longer than 6 hours (configurable).
- **Backups:** a daily local backup file (keep 30); cloud database daily backups + point-in-time recovery; a nightly encrypted dump to a second provider.
- **Restore:** on a new laptop's first-run screen, paste the cloud connection string; the whole shop downloads, is checked against the cloud's totals, and opens after a restart (ADR 0015).

**Acceptance:** a randomised offline/online/kill test suite shows zero lost and zero duplicated records.

### F5 Access control (P0)
- **First run:** the owner creates the store's cloud account and registers this laptop.
- **One owner, login ID and password** (ADR 0007): no helpers, roles, PINs or auto-lock. First run asks the owner's name, a login ID, an optional email and a password (8+ characters; common passwords refused), hashed with argon2id. 5 wrong passwords → 30 s wait, doubling up to 1 hour, kept across restarts.
- **Session:** stays signed in while the app is used, across restarts; ends 15 days after signing in, after 7 days without use, or on **Sign out** (`Ctrl+L`).
- **Settings → Your login:** edit name, login ID and email (needs the current password), change password, sign out.
- **Forgot password:** a recovery key, shown once at setup and replaced each time it is used, sets a new password from the sign-in screen (ADR 0014).
- **Security log** of sign-ins, wrong passwords, pauses, login changes, reversals and undos, visible to the owner.
- **Devices** in Settings. The owner can see and revoke any device.

### F6 Reports (P1)
- Total udhaar outstanding and monthly trend; top and oldest dues; entries per day; price changes this month; stale price count.

### F7 Supplier invoice scan → price update (P1)
- Upload a photo or PDF of a wholesaler's bill. The cloud server sends it to an AI vision model and gets back line items (name, quantity, rate).
- The app matches lines to products. The owner reviews a diff (old → new price, suggested selling price from a margin rule) and approves the rows they want. **Nothing changes without approval.**
- Invoice images are stored in cloud storage and linked to the price history rows they caused.

### Cloud copy (ADR 0010)
Settings > **Cloud copy**: the owner pastes the Supabase connection string once (kept in Windows Credential Manager) and every change uploads in the background, within seconds when online. The sidebar says "All changes saved · Saved in the cloud", "N changes to upload · Uploading", "Can’t reach the cloud. Will retry." or "N changes refused by the cloud". The shop never waits on it. Not built yet: restoring a laptop from the cloud, a second device.

### F8 WhatsApp notifications
**Now (ADR 0009):** after every udhaar, payment, opening balance or correction, the toast and the ledger line offer **WhatsApp**: a preview of the message in English or मराठी, then "Open WhatsApp" opens the owner's WhatsApp with it typed in, to send with one press. Khata > **Reminders** lists customers owing 30 days or more, longest first, with when each was last reminded, and a **Remind** button. Customers without a mobile number get no button. Nothing is ever sent by the app itself.

**Later (P1):**
- Meta WhatsApp Business Cloud API, using the store's dedicated number (one that has never been registered on WhatsApp).
- Utility templates: entry added, payment received, monthly statement, reminder (owner-triggered only, never automatic).
- Sent **only** to customers with a recorded opt-in. All sends go through the cloud server, are queued and retried, and their status (sent, delivered, read, failed) is tracked via webhook.
- Per-customer toggle and a global off switch. Every message carries the name **Patel Kirana Stores**.

### F9 Stock and reorder (P2)
- Mark an item "running low" from a search result; reorder list grouped by supplier.

### F10 Phone app (P2)
- Flutter Android app: price lookup, khata entry, invoice photo, dues. Same sync protocol and API.

### F11 Printing (P2)
- Price labels and customer statements.

## 7. Platform and constraints

- **Counter laptop:** Windows 10/11. Reference device for all budgets: Intel Core i3 (or equivalent), 8 GB RAM, SSD.
- **Internet:** intermittent. **Power:** intermittent; the laptop battery covers short cuts; a small UPS for the router is recommended.
- **Language:** English UI in v1, Hindi UI strings in P1; aliases in any script from day one.
- **Money:** INR, stored as integer paise. **Time:** stored in UTC, shown in Asia/Kolkata.

## 8. Milestones

| # | Milestone | Scope |
|---|---|---|
| M0 | Foundations | Repo, CI, lint, Wails shell with the Patel Kirana Stores top bar, SQLite + migrations, `money` and `ledger` packages with full tests |
| M1 | Prices | Catalogue, search index, product editing, price history, CSV import, stale list |
| M2 | Khata | Customers, entries, reversals, dues list; owner login and sessions (ADR 0007) |
| M3 | Cloud and sync | Go API server, PostgreSQL, owner login, device tokens, outbox push/pull, backups, restore on a new laptop |
| M4 | Launch | Windows installer, signed auto-update, opening-balance entry flow, launch-day checklist, paper book closed |
| M5 | Growth | Invoice scan, WhatsApp, reports, statements |
| M6 | Reach | Phone app, stock and reorder, printing |

## 9. Risks

| Risk | Mitigation |
|---|---|
| Laptop lost while offline with entries not uploaded | "Waiting too long" warning; router UPS; phone app as a second device later |
| Staff drift back to paper | Speed targets, quick chips, keyboard-only flow, no loading screens |
| AI misreads an invoice | Mandatory review screen; never auto-apply |
| WhatsApp template rejected or costs rise | Messages are optional; the app works fully without them |
| Cloud outage | Local-first: the shop is unaffected and sync resumes later |

## 10. Open decisions

- Cloud server host: Fly.io (Mumbai) or Google Cloud Run (asia-south1). Decide at M3.
- ~~Wails v2 or v3~~: decided at M0, **Wails v3** (stable release v3.0.0 shipped 2026-10-26). See `docs/decisions/0001-wails-v3.md`.
- Second backup provider for the nightly dump.
- Which local language follows Hindi for UI strings.
