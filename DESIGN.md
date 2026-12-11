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
5. **Light mode only (v1).** White, neutral greys and one deep brown. No dark theme until someone asks for it.
6. **Trust through honesty.** Sync state is always shown truthfully. Nothing looks saved unless it is saved.
7. **Looks like serious business software.** Restrained, in the style of Shopify admin or Linear: a quiet grey sidebar, plain figures, dense clean tables, borders instead of shadows, colour only where it means something. No decorative icon tiles, gradients or second accent colour. A shop owner should feel they bought a professional tool.

## 2. Brand

- **Name:** Patel Kirana Stores, always in full ("PKS" is never shown to users).
- **Logo mark:** a white "PK" monogram on a flat, rounded `--brand-700` tile. The letters are drawn from plain shapes (no font), so the mark is ours and reads at 16 px. One geometry in `scripts/appicon.py` produces both `apps/desktop/frontend/src/assets/logo-mark.svg` (the app) and `apps/desktop/build/appicon.png` (taskbar, window, installer; the `.ico` is generated from it). Never redraw, recolour, stretch or add effects to it.
- **Wordmark:** "Patel Kirana" in `--type-wordmark` (`--text-primary`), with "Stores" under it in `--type-label`, `--text-muted`. Sits right of the mark with 12 px between. In the app it heads the sidebar at a 32 px mark; on documents and statements the mark is at least 24 px.
- **Colours:** deep coffee brown (`--brand-700`, `#55331F`) is the only brand colour, used sparingly: primary buttons, the selected nav item's text, the logo, focus. Everything else is white and neutral greys; status colours (warning, success, info, danger) appear only where they carry meaning.
- **Voice:** plain, warm, exact (§11).

## 3. Colour tokens

| Token | Hex | Use |
|---|---|---|
| `--brand-900` | `#2A180E` | Primary button pressed |
| `--brand-800` | `#3F2617` | Primary button hover |
| **`--brand-700`** | **`#55331F`** | **The brand colour** (`--primary`): primary buttons, selected nav text, focus ring, logo tile, keyboard-highlight marker. White on it ≈ 11:1 |
| `--brand-600` / `--brand-500` | `#6B4631` / `#8A6650` | Reserved for charts and illustrations |
| `--brand-300` … `--brand-50` | `#CDB9AA` … `#F9F6F3` | Reserved for charts; not used for UI surfaces |
| `--surface` / `--page` | `#FFFFFF` | Page, cards, inputs, dialogs |
| `--surface-sunken` | `#F7F6F4` | Sidebar, table header row |
| `--surface-hover` | `#F3F2F0` | Row, nav and button hover |
| `--surface-selected` | `#EBE8E4` | Selected nav item, keyboard-highlighted row, chips, avatar |
| `--text-primary` | `#1C1917` | Body text, prices, amounts |
| `--text-secondary` | `#57534E` | Labels, metadata, column headers |
| `--text-muted` | `#78716C` | Placeholders, hints (still ≥ 4.5:1 on white) |
| `--text-on-brand` | `#FFFFFF` | Text on `--brand-700` and darker |
| `--border` | `#E7E4E0` | Card, strip and row dividers |
| `--border-strong` | `#D6D1CC` | Input borders, button outlines |
| `--success` / `--success-bg` | `#15803D` / `#E8F5EC` | Saved, payment received |
| `--warning` / `--warning-bg` | `#92400E` / `#FDF3E1` | Offline-waiting, stale price |
| `--danger` / `--danger-bg` | `#B42318` / `#FDECEA` | Errors, sync problem, reversal |
| `--info` / `--info-bg` | `#1D4F91` / `#E8F0FB` | Uploading, waiting to upload |

Rules:
- Text colour on a tinted background is that status's strong colour (`--warning` on `--warning-bg`), never black.
- **Udhaar amounts** are `--text-primary` with a `+`; **Received** amounts are `--success` with a `−`. Never rely on colour alone: the sign and the word are always shown.
- Brown backgrounds only ever carry white text (≈ 11:1 on `--brand-700`). Brown is never a large background: no brown sidebar, header bar or tiles.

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
| `--type-page-title` | 22 / 28 / 600, display face | Page header title ("Prices") |
| `--type-title` | 20 / 28 / 600, display face | Dialog and panel titles |
| `--type-metric` | 22 / 28 / 600, display face | Figures in the metric strip |
| `--type-wordmark` | 15 / 20 / 600 | "Patel Kirana" in the logo |
| `--type-heading` | 16 / 24 / 600 | Card titles |
| `--type-body` | 15 / 22 / 400 | Rows, inputs, buttons (default) |
| `--type-label` | 13 / 18 / 400 | Labels, metadata, badges, table column headers (at 500) |

- `--font-display` (`Segoe UI Variable Display`) for the large sizes above; `--font-ui` for everything else.
- Minimum size 13 px. No uppercase labels. Weights: 400, 500 (product names, nav items, buttons, column headers) and 600 (titles, figures, selected nav item).
- All prices and amounts use `font-variant-numeric: tabular-nums` and right alignment in lists.
- Money format: `₹1,240` with Indian grouping (`en-IN`: `₹1,24,000`). Show paise only if non-zero (`₹12.50`).
- Dates: "Today 10:42", "Yesterday", "8 Dec", "8 Dec 2025" (year only when not the current year).
- Sentence case everywhere ("Add customer", not "Add Customer").

## 5. Layout and spacing

- Spacing scale (px): 4, 8, 12, 16, 20, 24, 32, 40. Tokens `--space-1` … `--space-8`.
- Radius: `--radius-sm` 6 px (chips, pills, nav items), `--radius` 8 px (inputs, buttons, cards, the metric strip), `--radius-lg` 12 px (dialogs), `--radius-full` (avatar, status dot).
- Borders: 1 px. **Flat:** cards, the metric strip and buttons have borders and no shadow. Only floating layers cast one: the product panel `--shadow-panel`, dialogs `--shadow-dialog`.
- Overlays: `--panel-width` 440 px (product panel, full height, right edge), `--dialog-width` 720 px (dialogs), `--backdrop` behind dialogs.
- Minimum window 1024×640; designed for 1366×768 (most common Indian laptop screen), scales to 1920×1080.
- Content max width 1280 px, centred, padded 32 px top / 40 px sides.
- Click targets ≥ 36 px tall (buttons/inputs 40 px, nav items 36 px, table rows 48 px).

### App shell

```
┌──────────────┬─────────────────────────────────────────────────────────┐
│ [PK] Patel   │  Prices                           [Import CSV] [+ Add]  │ ← page header
│      Kirana  │  Find any product's price in a keystroke…               │
│      Stores  │  ┌─────────────┬─────────────┬─────────────┬─────────┐  │ ← metric strip
│              │  │ Products    │ To check  › │ Changes     │ Upload  │  │
│ [Prices    ] │  │ 40          │ 6           │ 40          │ 0       │  │
│  Khata       │  └─────────────┴─────────────┴─────────────┴─────────┘  │
│              │  ┌───────────────────────────────────────────────────┐  │
│              │  │ 🔍 Search: surf, namak, biscuit                    │  │ ← card: search
│              │  │ Product        Size   Last checked        Price   │  │   + table
│ ● All saved  │  │ Aashirvaad     5 kg   Checked today        ₹265   │  │
│ ──────────── │  └───────────────────────────────────────────────────┘  │
│ (O) Owner    │                                                         │
└──────────────┴─────────────────────────────────────────────────────────┘
  232 px, grey                         white
```

- **Sidebar** (`--sidebar-width` 232 px, `--surface-sunken`, 1 px right border, full height, sticky): logo + wordmark at the top; navigation (icon 20 px + label, 36 px items; hover `--surface-hover`; selected `--surface-selected` with `--primary` text at weight 600, no marker; the `Alt+N` shortcut appears on hover); at the bottom the sync status line and, above a divider, the signed-in person (grey initial avatar, name, role).
- **Sync status line:** an 8 px dot and two lines of text, no coloured box: `--success` dot "All changes saved · On this laptop"; `--info` dot "N changes to upload · Cloud sync is not set up yet" while anything waits. From M3 it becomes the `SyncBadge` (§7) with its four states.
- Navigation: Prices, Khata, then Invoices and Reports from P1. Settings sits in the person menu (M2).
- **Page header:** title (`--type-page-title`), one-line subtitle in `--text-secondary`, actions right-aligned (one primary).

## 6. Screens

### 6.1 Unlock
White page, centred card: wordmark "Patel Kirana Stores" at `--type-title`, person picker (owner and helpers), 4–6 digit PIN pad (keyboard digits work), "Unlock" primary button. Wrong PIN: shake-free inline error "Wrong PIN. Try again." After 5 wrong tries, 30 s wait shown as a countdown.

### 6.2 Prices (home)
- **Page header:** "Prices", subtitle; owner actions "Import CSV" (secondary, file icon) and "Add product" (primary, plus icon). Helpers see no actions.
- **Metric strip** (`MetricStrip`): one bordered box split into 4 cells by hairlines, each a label, a figure in `--type-metric` and a muted hint: Products (active count; "N inactive" or "All active") · Prices to check (stale count, "Older than N days"; the figure turns `--warning` when > 0; for the owner the cell is a button with a chevron that opens stale mode) · Price changes ("Last 7 days") · Waiting to upload (outbox count, "Saved on this laptop"). Figures come from Go (`Catalog.Summary`, `App.Info`).
- **Products card** (flush): a 48 px search input (placeholder "Search: surf, namak, biscuit"), a one-line label ("All 40 products · most looked up first", "120 of 3,000 products · most looked up first · type to search", or "N products"), then the product table edge to edge.
- **Product table:** a `--surface-sunken` header row in `--type-label` at weight 500, `--text-secondary` (Product · Size · Last checked · Price), then 48 px rows on `--table-columns`: name (weight 500) with brand under it in `--text-muted`; size; "Checked today" / "4d ago" in `--text-muted`, or a `--warning` tag "Check price · 41d ago" when stale; selling price right-aligned at weight 500 with the MRP struck through under it only if higher; an edit pencil for the owner on hover/highlight. Hover `--surface-hover`; keyboard highlight `--surface-selected` with a 2 px `--primary` inset marker. Inactive products (owner only) are dimmed with an "Inactive" tag.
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
| `Button` | Weight 500, no shadow. Variants: `primary` (`--primary` bg, white text, hover `--primary-hover`, pressed `--primary-active`), `secondary` (white bg, `--border-strong`, hover `--surface-hover`), `ghost` (no border), `danger`. Optional leading icon. One primary per area. 40 px tall. |
| `Input` / `Select` | 40 px, white, 1 px `--border-strong`, 8 px radius; focus = `--primary` border with a soft 3 px brown halo (`--focus-ring-field`); other controls get the 2 px `--focus-ring`. Errors under the field in `--danger`, linked with `aria-describedby`. |
| `AmountInput` | `₹` prefix, digits only, max ₹10,00,000 per entry; `Enter` submits. |
| `QuickChips` | ₹10 ₹20 ₹50 ₹100; sets the amount, doesn't save. |
| `SearchBox` | 48 px, search icon, clear button, `/` and `Ctrl+K` focus. Debounce 0 ms (local search is fast enough). |
| `LedgerRow`, `CustomerRow` | 48 px min height, 1 px divider, hover `--surface-hover`, selected `--surface-selected`, keyboard focus ring. |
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
| `Card` | White surface, 1 px `--border`, `--radius`, no shadow, 24 px padding, optional `--type-heading` title. `flush`: no side padding, for tables. |
| `Logo` | Mark (32 px) + wordmark, §2. The mark's alt text is "Patel Kirana Stores". |
| `Sidebar` | §5 app shell. |
| `PageHeader` | §5: title, subtitle, actions. |
| `MetricStrip` / `Metric` | §6.2: one bordered strip of figures. A `Metric` is label, value in `--type-metric` with tabular numbers (`--warning` when it needs attention), muted hint; given `onclick` it becomes a button with a chevron after the label. No icons. |
| `Icon` | One Tabler outline icon by name (`src/lib/icons.ts`), 18 px (`row`) or 20 px (`nav`), stroke 1.75, `currentColor`. |
| `ErrorBanner` | Full-width strip at the top of the page area, `--danger` on `--danger-bg`, `role="alert"`. Only for "the app can't work" errors (local data unreadable); everything else is inline. |
| `PinPad` | 3×4 grid of 56 px keys, digits shown as dots. |

Icons: Tabler outline icons (MIT), inlined as SVG paths in `src/lib/icons.ts` (no icon font), 18 px in rows and buttons, 20 px in navigation, `currentColor`, in `--text-secondary` unless the control is selected.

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
