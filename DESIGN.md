# DESIGN: Patel Kirana Stores, Store Manager

The visual and interaction system for the desktop app (and later the phone app).
Source of truth for tokens: `apps/desktop/frontend/src/styles/tokens.css` mirrors this file. If they differ, this file wins; fix the CSS.

- **What** → [PRD.md](PRD.md) · **How we build it** → [AGENTS.md](AGENTS.md)

---

## 1. Principles

1. **Clean and clear.** One job per screen, large readable text, generous white space. If an element doesn't help someone find a price or record a credit entry, it goes.
2. **Instant, so no loading screens.** Data is local, so screens appear fully drawn. Spinners exist only for network work, and even then only after 300 ms (§8).
3. **Keyboard first, mouse friendly.** A helper must be able to do everything without touching the mouse during rush hour.
4. **The brand is always visible.** "Patel Kirana Stores" appears in the top bar on every screen, on the unlock screen, on statements, printouts and WhatsApp messages.
5. **Light mode only (v1).** Darkest brown and white. No dark theme until someone asks for it.
6. **Trust through honesty.** Sync state is always shown truthfully. Nothing looks saved unless it is saved.

## 2. Brand

- **Name:** Patel Kirana Stores (always written in full in the top bar and documents; "PKS" is never shown to users).
- **Wordmark:** the name set in the UI font at weight 600, white on darkest brown in the top bar, darkest brown on white elsewhere. No logo image is needed for v1; if one is added later it goes left of the wordmark at 24 px height.
- **Colours:** darkest brown and white. Brown is for brand, primary actions and selection. Everything else is white and warm greys.

## 3. Colour tokens

| Token | Hex | Use |
|---|---|---|
| `--brand-900` | `#24150D` | Darkest brown: top bar, primary buttons, focus ring, wordmark on white |
| `--brand-800` | `#3A2418` | Primary button hover |
| `--brand-700` | `#5A3A28` | Primary button active, links |
| `--brand-100` | `#EFE7E1` | Selected row, active tab underline background |
| `--brand-50` | `#F7F3EF` | Row hover |
| `--surface` | `#FFFFFF` | Cards, inputs, dialogs |
| `--page` | `#FAF8F6` | App background behind cards |
| `--text-primary` | `#1E140E` | Body text, prices, amounts |
| `--text-secondary` | `#6B5E55` | Labels, metadata |
| `--text-muted` | `#7A6E66` | Placeholders, hints (still ≥ 4.5:1 on white) |
| `--text-on-brand` | `#FFFFFF` | Text on `--brand-900/800/700` |
| `--border` | `#E7E0DA` | Card and row dividers |
| `--border-strong` | `#D6CCC4` | Input borders, button outlines |
| `--success` / `--success-bg` | `#146C3A` / `#E3F4EA` | Saved to cloud, payment received |
| `--warning` / `--warning-bg` | `#93370D` / `#FEF0C7` | Offline-waiting, stale price |
| `--danger` / `--danger-bg` | `#B42318` / `#FDECEA` | Errors, sync problem, reversal |
| `--info` / `--info-bg` | `#1D4F91` / `#E8F0FB` | Uploading |
| `--text-on-brand-inactive` | `#D9CCC2` | Inactive top-bar tabs (§5) |

Rules:
- Text colour on a tinted background is that status's strong colour (`--warning` on `--warning-bg`), never black.
- **Udhaar amounts** are `--text-primary` with a `+`; **Received** amounts are `--success` with a `−`. Never rely on colour alone: the sign and the word are always shown.
- Brown backgrounds only ever carry white text (contrast ≈ 17:1).

## 4. Typography

No web fonts: they cost load time. Use the Windows system fonts, which also cover Indian scripts.

```css
--font-ui: "Segoe UI Variable Text", "Segoe UI", "Nirmala UI", system-ui, sans-serif;
--font-num: "Segoe UI Variable Text", "Segoe UI", system-ui, sans-serif; /* with tabular-nums */
```

`Nirmala UI` ships with Windows and renders Devanagari, Gujarati and other Indian scripts, so aliases and Hindi strings work offline.

| Token | Size / line-height / weight | Use |
|---|---|---|
| `--type-amount` | 28 / 34 / 600 | Balance due |
| `--type-title` | 20 / 28 / 600 | Screen titles, wordmark |
| `--type-heading` | 16 / 24 / 600 | Card titles |
| `--type-body` | 15 / 22 / 400 | Rows, inputs, buttons (default) |
| `--type-label` | 13 / 18 / 400 | Labels, metadata, badges |

- Minimum size 13 px. Weights used: 400 and 600 only.
- All prices and amounts use `font-variant-numeric: tabular-nums` and right alignment in lists.
- Money format: `₹1,240` with Indian grouping (`en-IN`: `₹1,24,000`). Show paise only if non-zero (`₹12.50`).
- Dates: "Today 10:42", "Yesterday", "8 Dec", "8 Dec 2025" (year only when not the current year).
- Sentence case everywhere ("Add customer", not "Add Customer").

## 5. Layout and spacing

- Spacing scale (px): 4, 8, 12, 16, 20, 24, 32. Tokens `--space-1` … `--space-7`.
- Radius: `--radius-sm` 6 px (chips), `--radius` 8 px (inputs, buttons), `--radius-lg` 12 px (cards, dialogs).
- Overlays: `--panel-width` 440 px (product panel), `--dialog-width` 720 px (dialogs), `--backdrop` `rgb(36 21 13 / 0.2)` behind dialogs.
- Borders: 1 px. **No shadows** except dialogs (`0 8px 24px rgb(36 21 13 / 0.12)`).
- Minimum window 1024×640; designed for 1366×768 (most common Indian laptop screen), scales to 1920×1080.
- Content max width 1200 px, centred.
- Click targets ≥ 36 px tall (buttons/inputs 40 px).

### App shell

```
┌────────────────────────────────────────────────────────────────────┐
│ Patel Kirana Stores   Prices  Khata  Invoices  Reports    ● All saved  Owner ▾ │  ← 56 px, --brand-900, white text
├────────────────────────────────────────────────────────────────────┤
│                                                                    │
│   [ card ]                [ card ]                                 │  ← --page background, 24 px padding
│                                                                    │
└────────────────────────────────────────────────────────────────────┘
```

- Top bar: wordmark left (always), tabs, then sync badge and the signed-in person on the right.
- Active tab: white text with a 2 px white underline; inactive tabs: `#D9CCC2` text (a solid colour, never opacity on text).
- No sidebar in v1. Four tabs only (Prices, Khata, Invoices from P1, Reports from P1); Settings sits in the person menu.

## 6. Screens

### 6.1 Unlock
White page, centred card: wordmark "Patel Kirana Stores" at `--type-title`, person picker (owner and helpers), 4–6 digit PIN pad (keyboard digits work), "Unlock" primary button. Wrong PIN: shake-free inline error "Wrong PIN. Try again." After 5 wrong tries, 30 s wait shown as a countdown.

### 6.2 Prices (home)
- One full-width card with a 48 px search input (placeholder "Search: surf, namak, biscuit") and the results list below.
- Result row: name + size (left), "Check price · 41d ago" in `--warning` when stale or "4d ago" in `--text-muted`, selling price right-aligned at weight 600, MRP struck through only if higher than selling price.
- Empty search shows the 8 most-searched products. No results: "No match. Try a brand or local name." and, for the owner, an "Add product" button.
- Owner sees an edit icon on hover/focus of each row; `Enter` on a focused row opens the product panel.
- Owner toolbar between the search box and the list, right-aligned: "Stale prices · N" (ghost, only when N > 0), "Import CSV" (ghost), "Add product" (secondary). The left side of that bar labels the list ("Most looked up" or "N products"). Helpers see only the label.
- **Stale mode** replaces the list with the products not checked in N days (N from a 7/14/30/60/90 select, saved in Settings too), most looked up first, each with a "Checked" button; "Back to search" or typing returns to search.
- **Import CSV** opens a `Dialog`: choose file → summary ("12 new · 40 price updates · 3 unchanged · 2 with problems"), ignored columns, a table of rows (line, product, old → new price, status and problem) with problem rows on `--danger-bg` → "Import N products". Nothing is saved until that button.

### 6.3 Product panel (owner)
Right-side panel (440 px) over the list, not a new page. Fields in this order: name, brand, size, selling price, MRP, purchase price, aliases (chips input), category, supplier, active. "Mark price checked" secondary button. Price history list at the bottom. Save: primary button; `Ctrl+S` saves; `Esc` closes (asks only if there are unsaved changes).

### 6.4 Khata
Two columns: customers (left, 360 px) and customer detail (right).
- **Customer list:** search box, then rows with name, note and balance (right). Toggle "Dues only". Sort: name · amount · oldest due.
- **Customer detail:** name and phone at top; quick entry row: `₹ [amount]` input, **Udhaar** (primary, brown), **Received** (secondary); chips ₹10 ₹20 ₹50 ₹100 below; optional note link. Balance due at `--type-amount`. Ledger list below: time · type · note, amount with sign, sync icon (laptop = waiting, cloud tick = saved to cloud). Owner sees "Reverse" in the row's menu.
- **Quick entry from anywhere:** `F2` opens a small dialog: customer type-ahead → amount → `U`/`R` keys or buttons.

### 6.5 Reverse entry dialog (owner)
Shows the original entry, a required reason field, and the resulting balance. Danger-styled confirm button "Reverse ₹110". Requires owner PIN if a helper is signed in.

### 6.6 Settings (person menu)
Store details, people and PINs, devices (revoke), backups (last local backup, last cloud sync, "Back up now", "Open backup folder"), stale-price days, auto-lock minutes, WhatsApp (P1).

## 7. Components

| Component | Notes |
|---|---|
| `Button` | Variants: `primary` (brown bg, white text), `secondary` (white bg, `--border-strong`), `ghost` (no border), `danger`. One primary per area. 40 px tall. |
| `Input` / `Select` | 40 px, white, 1 px `--border-strong`, 8 px radius; focus = 2 px `--brand-900` ring. Errors under the field in `--danger`, linked with `aria-describedby`. |
| `AmountInput` | `₹` prefix, digits only, max ₹10,00,000 per entry; `Enter` submits. |
| `QuickChips` | ₹10 ₹20 ₹50 ₹100; sets the amount, doesn't save. |
| `SearchBox` | 48 px, search icon, clear button, `/` and `Ctrl+K` focus. Debounce 0 ms (local search is fast enough). |
| `ResultRow`, `LedgerRow`, `CustomerRow` | 44 px min height, 1 px top divider, hover `--brand-50`, selected `--brand-100`, keyboard focus ring. |
| `SyncBadge` | 4 states (§3 colours): All saved (cloud-check icon) · Offline, N waiting (wifi-off) · Uploading N (refresh, rotating only while active) · Problem (alert; click opens details). |
| `Toast` | Bottom-right, 4 s, one at a time; for confirmations like "₹110 udhaar added for Ramesh P." with an Undo for 5 s (owner) that creates a reversal. |
| `Dialog` | Native `<dialog>` opened with `showModal()` (focus trap and `Esc` for free), centred, `--dialog-width` max, 12 px radius, `--backdrop` behind it; the only element with a shadow. |
| `TextField` | `Input` with label, optional "(optional)" tag, `₹` prefix for prices, hint or error underneath. |
| `ChipsInput` | Aliases: `Enter` or `,` adds a chip, `Backspace` on empty input removes the last, × removes one; duplicates ignored. |
| `ResultList` / `ProductLine` | The Prices list (`role="listbox"`, driven from the search box with `aria-activedescendant`) and its row, shared with the stale list. |
| `ProductPanel` | §6.3. Status line ("Saved.", "Price marked as checked.") under the buttons, `aria-live="polite"`. Unsaved changes + `Esc`/× → inline "Discard unsaved changes?" with Discard (danger) / Keep editing. |
| `PriceHistory` | Newest first: "₹28 → ₹30 · MRP ₹30 → ₹32", then "8 Dec · CSV import by Owner". |
| `StaleView` | §6.2 stale mode. |
| `EmptyState` | One line of text and at most one button. |
| `Card` | White surface, 1 px `--border`, `--radius-lg`, 24 px padding, optional `--type-heading` title. Holds each screen's content. |
| `ErrorBanner` | Full-width strip under the top bar, `--danger` on `--danger-bg`, `role="alert"`. Only for "the app can't work" errors (local data unreadable); everything else is inline. |
| `PinPad` | 3×4 grid of 56 px keys, digits shown as dots. |

Icons: Tabler outline icons, imported individually as inline SVG (no icon font), 18 px in rows, 20 px in the top bar, `currentColor`.

App icon (taskbar, window, installer): a white shopfront with an awning on a `--brand-900` rounded square, no letters. Drawn by `scripts/appicon.py`.

## 8. Loading and motion

The app is local-first, so most things never load. These rules keep it feeling instant:

1. **Local reads and writes show no loader.** Search, khata entries, customer lists, saving: the result just appears.
2. **Network work** (invoice scan, WhatsApp send, first-run download) shows progress **inline, inside the component that started it**, and only if it takes longer than **300 ms**. Never a full-screen overlay; the rest of the app stays usable.
3. **First-run download** is the only blocking screen: a progress bar with real counts ("Downloading customers 120 / 340").
4. **No skeleton screens** for local data. If a local query is slow enough to need one, fix the query.
5. **Motion:** 120–150 ms, `ease-out`, opacity and transform only. Nothing bounces or slides across the screen. The panel slides in 16 px + fades.
6. `prefers-reduced-motion: reduce` → no movement, opacity changes only.
7. The window paints the shell (top bar + empty card frames) before data arrives; data arrives within 100 ms.

## 9. Keyboard map

| Key | Action |
|---|---|
| `/` or `Ctrl+K` | Focus search |
| `↑ ↓` / `Enter` | Move through results / open |
| `Esc` | Clear search, close panel or dialog |
| `F2` | Quick khata entry from anywhere |
| `U` / `R` (in quick entry) | Udhaar / Received |
| `Ctrl+S` | Save in product panel |
| `Ctrl+L` | Lock now |
| `Alt+1…4` | Switch tabs |

## 10. Accessibility

- WCAG 2.2 AA contrast for all text (tokens above already pass on white).
- Visible focus ring (2 px `--brand-900`, 2 px white offset) on every interactive element.
- Real `<button>`, `<input>`, `<a>` elements only; labels on every field; errors announced via `aria-live="polite"`.
- Tab order follows visual order; dialogs trap focus and return it on close.

## 11. Copy and tone

- Short, plain, friendly English (Hindi strings in P1). Speak as the app, not as a person.
- Buttons are verbs: "Add customer", "Save price", "Reverse ₹110".
- Errors say what happened and what to do: "Couldn't upload. Your entries are safe on this laptop and will upload when the internet is back."
- Use shop words people use: **Udhaar**, **Received**, **Khata**, **MRP**.

## 12. Changing this file

New tokens, components or screens are documented here in the same change that adds them, with a screenshot in the PR.
