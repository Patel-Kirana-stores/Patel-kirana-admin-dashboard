# DESIGN: Patel Kirana Stores, Store Manager

The visual and interaction system for the desktop app (and later the phone app).
Source of truth for tokens: `apps/desktop/frontend/src/styles/tokens.css` mirrors this file. If they differ, this file wins; fix the CSS.

- **What** → [PRD.md](PRD.md) · **How we build it** → [AGENTS.md](AGENTS.md)

---

## 1. Principles

1. **Clean and clear.** One job per screen, large readable text, generous white space. If an element doesn't help someone find a price or record a credit entry, it goes.
2. **Instant, so no loading screens.** Data is local, so screens appear fully drawn. Spinners exist only for network work, and even then only after 300 ms (§8).
3. **Keyboard first, mouse friendly.** A helper must be able to do everything without touching the mouse during rush hour.
4. **The brand is always visible.** "Patel Kirana Stores" (logo and wordmark) heads the sidebar on every screen, on the unlock screen, on statements, printouts and WhatsApp messages.
5. **Light mode only (v1).** Warm brown, saffron and white. No dark theme until someone asks for it.
7. **Looks like a real product.** The app is a dashboard in the style of good SaaS admin tools: sidebar, page header, figures, clean tables. A shop owner should feel they bought a serious tool, not a local utility.
6. **Trust through honesty.** Sync state is always shown truthfully. Nothing looks saved unless it is saved.

## 2. Brand

- **Name:** Patel Kirana Stores, always in full ("PKS" is never shown to users).
- **Logo mark:** a shopfront under a striped saffron-and-cream awning, with an arched door, on a rounded `--brand-650` tile (a light-to-dark diagonal gradient, `#8E5A39` → `#6C4029`). No letters. One geometry in `scripts/appicon.py` produces both `apps/desktop/frontend/src/assets/logo-mark.svg` (the app) and `apps/desktop/build/appicon.png` (taskbar, window, installer; the `.ico` is generated from it). Never redraw, recolour, stretch or add effects to it.
- **Wordmark:** "Patel Kirana" in `--type-wordmark` (`--brand-900`), with "STORES" under it in `--type-caps`, tracked 0.22em, in `--accent-text`. Sits right of the mark with 12 px between. In the app it heads the sidebar at a 36 px mark; on documents and statements the mark is at least 24 px.
- **Colours:** warm brown (`--brand-650`) is the brand: primary buttons, selection, focus. Saffron (`--accent`) is the second brand colour, used sparingly: the logo's awning, the active-page marker, figure-tile icons. Everything else is white and warm greys.
- **Voice:** plain, warm, exact (§11).

## 3. Colour tokens

| Token | Hex | Use |
|---|---|---|
| `--brand-900` | `#2E1B11` | Wordmark, darkest text accents |
| `--brand-800` | `#4F2F1F` | Primary button pressed |
| `--brand-700` | `#6C4029` | Primary button hover, active nav text |
| **`--brand-650`** | **`#7B4A2E`** | **The brand colour** (`--primary`): primary buttons, focus ring, logo tile, keyboard-highlight marker. White on it ≈ 7.3:1 |
| `--brand-600` / `--brand-500` | `#875536` / `#A06A44` | Reserved for charts and illustrations |
| `--brand-300` / `--brand-200` | `#D9B99C` / `#EAD7C5` | Dividers on brand tints, logo windows |
| `--brand-100` | `#F5EBE1` | Selected row, active nav item, product initial badge |
| `--brand-50` | `#FBF6F1` | Hover |
| `--accent` | `#E89A2C` | Saffron: logo awning, active-nav marker. Decoration only, never text on white (2.3:1) |
| `--accent-text` / `--accent-bg` | `#9A5B0A` / `#FDF1DF` | Saffron as text ("STORES", avatar initial) / saffron tint |
| `--surface` | `#FFFFFF` | Cards, sidebar, inputs, dialogs |
| `--surface-sunken` | `#F8F4F0` | Table header row, quiet pills |
| `--page` | `#F6F2EE` | App background behind cards |
| `--text-primary` | `#1F1611` | Body text, prices, amounts |
| `--text-secondary` | `#5E5047` | Labels, metadata |
| `--text-muted` | `#786A60` | Placeholders, hints (still ≥ 4.5:1 on white) |
| `--text-on-brand` | `#FFFFFF` | Text on `--brand-650/700/800` |
| `--border` | `#EBE3DC` | Card and row dividers |
| `--border-strong` | `#D8CCC2` | Input borders, button outlines |
| `--success` / `--success-bg` | `#146C3A` / `#E3F4EA` | Saved, payment received |
| `--warning` / `--warning-bg` | `#93370D` / `#FEF0C7` | Offline-waiting, stale price |
| `--danger` / `--danger-bg` | `#B42318` / `#FDECEA` | Errors, sync problem, reversal |
| `--info` / `--info-bg` | `#1D4F91` / `#E8F0FB` | Uploading, waiting to upload |

Rules:
- Text colour on a tinted background is that status's strong colour (`--warning` on `--warning-bg`), never black.
- **Udhaar amounts** are `--text-primary` with a `+`; **Received** amounts are `--success` with a `−`. Never rely on colour alone: the sign and the word are always shown.
- Brown backgrounds only ever carry white text (≥ 7:1 on `--brand-650` and darker). `--brand-600` and lighter never carry text.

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
| `--type-page-title` | 24 / 32 / 600, display face | Page header title ("Prices") |
| `--type-title` | 20 / 28 / 600, display face | Dialog and panel titles |
| `--type-wordmark` | 17 / 22 / 600, display face | "Patel Kirana" in the logo |
| `--type-heading` | 16 / 24 / 600 | Card titles |
| `--type-body` | 15 / 22 / 400 | Rows, inputs, buttons (default) |
| `--type-label` | 13 / 18 / 400 | Labels, metadata, badges |
| `--type-caps` | 12 / 16 / 600, uppercase, tracked 0.06em | Table column headers, "STORES" |

- `--font-display` (`Segoe UI Variable Display`) for the large sizes above; `--font-ui` for everything else.
- Minimum size 13 px, except 12 px uppercase labels. Weights: 400, 500 (product names, nav items) and 600.
- All prices and amounts use `font-variant-numeric: tabular-nums` and right alignment in lists.
- Money format: `₹1,240` with Indian grouping (`en-IN`: `₹1,24,000`). Show paise only if non-zero (`₹12.50`).
- Dates: "Today 10:42", "Yesterday", "8 Dec", "8 Dec 2025" (year only when not the current year).
- Sentence case everywhere ("Add customer", not "Add Customer").

## 5. Layout and spacing

- Spacing scale (px): 4, 8, 12, 16, 20, 24, 32, 40. Tokens `--space-1` … `--space-8`.
- Radius: `--radius-sm` 6 px (chips), `--radius` 8 px (inputs, buttons, nav items, icon tiles), `--radius-lg` 12 px (cards, tiles, dialogs), `--radius-full` (pills, avatar).
- Borders: 1 px. **Elevation is quiet:** cards, figure tiles and outlined/primary buttons carry `--shadow-card` (a 1–3 px, 5 % brown shadow); the product panel `--shadow-panel`; dialogs `--shadow-dialog`. Nothing else has a shadow.
- Overlays: `--panel-width` 440 px (product panel, full height, right edge), `--dialog-width` 720 px (dialogs), `--backdrop` behind dialogs.
- Minimum window 1024×640; designed for 1366×768 (most common Indian laptop screen), scales to 1920×1080.
- Content max width 1280 px, centred, padded 32 px top / 40 px sides.
- Click targets ≥ 36 px tall (buttons/inputs 40 px, table rows 52 px).

### App shell

```
┌──────────────┬─────────────────────────────────────────────────────────┐
│ [▣] Patel    │  Prices                           [Import CSV] [+ Add]  │ ← page header
│     Kirana   │  Find any product's price in a keystroke…               │
│     STORES   │  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐            │ ← figure tiles
│              │  │Products│ │To check│ │Changes │ │Upload  │            │
│ ▌Prices      │  └────────┘ └────────┘ └────────┘ └────────┘            │
│  Khata       │  ┌───────────────────────────────────────────────────┐  │
│              │  │ 🔍 Search: surf, namak, biscuit                    │  │ ← card: search
│              │  │ PRODUCT        SIZE   LAST CHECKED        PRICE   │  │   + table
│ ┌──────────┐ │  │ [A] Aashirvaad 5 kg   Checked today        ₹265   │  │
│ │✓ Saved   │ │  └───────────────────────────────────────────────────┘  │
│ └──────────┘ │                                                         │
│ (O) Owner    │                                    --page background    │
└──────────────┴─────────────────────────────────────────────────────────┘
  248 px, white
```

- **Sidebar** (`--sidebar-width` 248 px, white, 1 px right border, full height, sticky): logo + wordmark at the top; navigation (icon 20 px + label, 40 px items; hover `--brand-50`; active `--brand-100` with `--brand-700` text and a 3 px saffron marker on the left; the `Alt+N` shortcut appears on hover); at the bottom the sync status card and the signed-in person (initial avatar, name, role).
- **Sync status card:** `--success` on `--success-bg` "All changes saved · On this laptop"; `--info` on `--info-bg` "N changes to upload" while anything waits. From M3 it becomes the `SyncBadge` (§7) with its four states.
- Navigation: Prices, Khata, then Invoices and Reports from P1. Settings sits in the person menu (M2).
- **Page header:** title (`--type-page-title`), one-line subtitle in `--text-secondary`, actions right-aligned (one primary).

## 6. Screens

### 6.1 Unlock
White page, centred card: wordmark "Patel Kirana Stores" at `--type-title`, person picker (owner and helpers), 4–6 digit PIN pad (keyboard digits work), "Unlock" primary button. Wrong PIN: shake-free inline error "Wrong PIN. Try again." After 5 wrong tries, 30 s wait shown as a countdown.

### 6.2 Prices (home)
- **Page header:** "Prices", subtitle; owner actions "Import CSV" (secondary, file icon) and "Add product" (primary, plus icon). Helpers see no actions.
- **Figure tiles** (4 across, `StatTile`): Products (active count; "N inactive" or "All active") · Prices to check (stale count, "Older than N days"; `--warning` icon tile when > 0; for the owner the tile is a button that opens stale mode) · Price changes ("Last 7 days", saffron) · Waiting to upload (outbox count, "Saved on this laptop", info). Figures come from Go (`Catalog.Summary`, `App.Info`).
- **Products card** (flush): a 48 px search input (placeholder "Search: surf, namak, biscuit"), a one-line label ("All 40 products · most looked up first", "120 of 3,000 products · most looked up first · type to search", or "N products"), then the product table edge to edge.
- **Product table:** a `--surface-sunken` header row in `--type-caps` (Product · Size · Last checked · Price), then 52 px rows on `--table-columns`: initial badge (32 px, `--brand-100`) + name (weight 500) with brand under it; size; "Checked today" / "4d ago" in `--text-muted`, or a `--warning` pill "Check price · 41d ago" when stale; selling price right-aligned at weight 600 with the MRP struck through under it only if higher; an edit pencil for the owner on hover/highlight. Hover `--brand-50`; keyboard highlight `--brand-100` with a 3 px `--primary` inset marker. Inactive products (owner only) are dimmed with an "Inactive" pill.
- Empty search lists the most looked-up products first, then the rest A–Z (50 rows). No results: "No match. Try a brand or local name." and, for the owner, an "Add product" button.
- `↑ ↓` from the search box move the highlight; `Enter` picks (owner: opens the product panel).
- **Stale mode** replaces the table with the products not checked in N days (N from a 7/14/30/60/90 select), most looked up first, each with a "Checked" button; "Back to search" or typing returns to search.
- **Import CSV** opens a `Dialog`: choose file → summary ("12 new · 40 price updates · 3 unchanged · 2 with problems"), ignored columns, a table of rows (line, product, old → new price, status and problem) with problem rows on `--danger-bg` → "Import N products". Nothing is saved until that button.

### 6.3 Product panel (owner)
Right-side panel (440 px, full window height, `--shadow-panel`) over the page, not a new page. Fields in this order: name, brand, size, selling price, MRP, purchase price, aliases (chips input), category, supplier, active. "Mark price checked" secondary button. Price history list at the bottom. Save: primary button; `Ctrl+S` saves; `Esc` closes (asks only if there are unsaved changes).

### 6.4 Khata
Page header "Khata", then two columns: customers (left, 360 px) and customer detail (right).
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
| `Button` | Variants: `primary` (`--primary` bg, white text, hover `--primary-hover`, pressed `--primary-active`), `secondary` (white bg, `--border-strong`), `ghost` (no border), `danger`. Optional leading icon. One primary per area. 40 px tall. |
| `Input` / `Select` | 40 px, white, 1 px `--border-strong`, 8 px radius; focus = 2 px `--primary` ring. Errors under the field in `--danger`, linked with `aria-describedby`. |
| `AmountInput` | `₹` prefix, digits only, max ₹10,00,000 per entry; `Enter` submits. |
| `QuickChips` | ₹10 ₹20 ₹50 ₹100; sets the amount, doesn't save. |
| `SearchBox` | 48 px, search icon, clear button, `/` and `Ctrl+K` focus. Debounce 0 ms (local search is fast enough). |
| `LedgerRow`, `CustomerRow` | 52 px min height, 1 px divider, hover `--brand-50`, selected `--brand-100`, keyboard focus ring. |
| `SyncBadge` | 4 states (§3 colours): All saved (cloud-check icon) · Offline, N waiting (wifi-off) · Uploading N (refresh, rotating only while active) · Problem (alert; click opens details). |
| `Toast` | Bottom-right, 4 s, one at a time; for confirmations like "₹110 udhaar added for Ramesh P." with an Undo for 5 s (owner) that creates a reversal. |
| `Dialog` | Native `<dialog>` opened with `showModal()` (focus trap and `Esc` for free), centred, `--dialog-width` max, 12 px radius, `--shadow-dialog`, `--backdrop` behind it. |
| `TextField` | `Input` with label, optional "(optional)" tag, `₹` prefix for prices, hint or error underneath. |
| `ChipsInput` | Aliases: `Enter` or `,` adds a chip, `Backspace` on empty input removes the last, × removes one; duplicates ignored. |
| `ResultList` / `ProductHeader` / `ProductLine` | The product table (§6.2): `role="listbox"` driven from the search box with `aria-activedescendant`; column header row; one product's cells. Shared with the stale list. |
| `ProductPanel` | §6.3. Status line ("Saved.", "Price marked as checked.") under the buttons, `aria-live="polite"`. Unsaved changes + `Esc`/× → inline "Discard unsaved changes?" with Discard (danger) / Keep editing. |
| `PriceHistory` | Newest first: "₹28 → ₹30 · MRP ₹30 → ₹32", then "8 Dec · CSV import by Owner". |
| `StaleView` | §6.2 stale mode. |
| `EmptyState` | One line of text and at most one button. |
| `Card` | White surface, 1 px `--border`, `--radius-lg`, `--shadow-card`, 24 px padding, optional `--type-heading` title. `flush`: no side padding, for tables. |
| `Logo` | Mark (36 px) + wordmark, §2. The mark's alt text is "Patel Kirana Stores". |
| `Sidebar` | §5 app shell. |
| `PageHeader` | §5: title, subtitle, actions. |
| `StatTile` | A figure: 36 px tinted icon tile (brand, accent, warning or info), label, value in `--type-amount` with tabular numbers, hint. Optional button behaviour with a chevron top-right. |
| `Icon` | One Tabler outline icon by name (`src/lib/icons.ts`), 18 px (`row`) or 20 px (`nav`), stroke 1.75, `currentColor`. |
| `ErrorBanner` | Full-width strip at the top of the page area, `--danger` on `--danger-bg`, `role="alert"`. Only for "the app can't work" errors (local data unreadable); everything else is inline. |
| `PinPad` | 3×4 grid of 56 px keys, digits shown as dots. |

Icons: Tabler outline icons (MIT), inlined as SVG paths in `src/lib/icons.ts` (no icon font), 18 px in rows and buttons, 20 px in navigation and figure tiles, `currentColor`.

App icon (taskbar, window, installer): the logo mark (§2), drawn by `scripts/appicon.py`.

## 8. Loading and motion

The app is local-first, so most things never load. These rules keep it feeling instant:

1. **Local reads and writes show no loader.** Search, khata entries, customer lists, saving: the result just appears.
2. **Network work** (invoice scan, WhatsApp send, first-run download) shows progress **inline, inside the component that started it**, and only if it takes longer than **300 ms**. Never a full-screen overlay; the rest of the app stays usable.
3. **First-run download** is the only blocking screen: a progress bar with real counts ("Downloading customers 120 / 340").
4. **No skeleton screens** for local data. If a local query is slow enough to need one, fix the query.
5. **Motion:** 120–150 ms, `ease-out`, opacity and transform only. Nothing bounces or slides across the screen. The panel slides in 16 px + fades.
6. `prefers-reduced-motion: reduce` → no movement, opacity changes only.
7. The window paints the shell (sidebar, page header, empty card frames) before data arrives; data arrives within 100 ms.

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
- Visible focus ring (2 px `--primary`, 2 px white offset) on every interactive element.
- Real `<button>`, `<input>`, `<a>` elements only; labels on every field; errors announced via `aria-live="polite"`.
- Tab order follows visual order; dialogs trap focus and return it on close.

## 11. Copy and tone

- Short, plain, friendly English (Hindi strings in P1). Speak as the app, not as a person.
- Buttons are verbs: "Add customer", "Save price", "Reverse ₹110".
- Errors say what happened and what to do: "Couldn't upload. Your entries are safe on this laptop and will upload when the internet is back."
- Use shop words people use: **Udhaar**, **Received**, **Khata**, **MRP**.

## 12. Changing this file

New tokens, components or screens are documented here in the same change that adds them, with a screenshot in the PR.
