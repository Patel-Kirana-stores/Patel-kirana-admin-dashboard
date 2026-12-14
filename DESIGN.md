# DESIGN: Patel Kirana Stores, Store Manager

The visual and interaction system for the desktop app (and later the phone app).
Source of truth for tokens: `apps/desktop/frontend/src/styles/tokens.css` mirrors this file. If they differ, this file wins; fix the CSS.

- **What** → [PRD.md](PRD.md) · **How we build it** → [AGENTS.md](AGENTS.md)

---

## 1. Principles

1. **Clean and clear.** One job per screen, large readable text, generous white space. If an element doesn't help someone find a price or record a credit entry, it goes.
2. **Instant, so no loading screens.** Data is local, so screens appear fully drawn. Spinners exist only for network work, and even then only after 300 ms (§8).
3. **Keyboard first, mouse friendly.** The owner must be able to do everything without touching the mouse during rush hour.
4. **The brand is always visible.** "Patel Kirana Stores" (logo and wordmark) heads the sidebar on every screen, on the sign-in screen, on statements, printouts and WhatsApp messages.
5. **Light mode only (v1).** White, neutral greys and one deep brown. No dark theme until someone asks for it.
6. **Trust through honesty.** Sync state is always shown truthfully. Nothing looks saved unless it is saved.
7. **Looks like serious business software.** Restrained, in the style of Shopify admin or Linear: a quiet grey sidebar, plain figures, dense clean tables, borders instead of shadows, colour only where it means something. No decorative icon tiles, gradients or second accent colour. A shop owner should feel they bought a professional tool.

## 2. Brand

- **Name:** Patel Kirana Stores, always in full ("PKS" is never shown to users).
- **Logo mark:** a white "PK" monogram on a flat, rounded `--brand-700` tile. The letters are drawn from plain shapes (no font), so the mark is ours and reads at 16 px. One geometry in `scripts/appicon.py` produces both `apps/desktop/frontend/src/assets/logo-mark.svg` (the app) and `apps/desktop/build/appicon.png` (taskbar, window, installer; the `.ico` is generated from it). Never redraw, recolour, stretch or add effects to it.
- **Wordmark:** "Patel Kirana" in `--type-wordmark` (`--text-primary`), with "Stores" under it in `--type-label`, `--text-muted`. Sits right of the mark with 12 px between. In the app it heads the sidebar at a 30 px mark; on documents and statements the mark is at least 24 px.
- **Colours:** an espresso brown close to black (`--brand-700`, `#26140A`) is the only brand colour, used sparingly: primary buttons, the selected nav item, the logo, focus, toasts. Everything reads as near-black brown, never tan. Everything else is white and neutral greys; status colours (warning, success, info, danger) appear only where they carry meaning.
- **Voice:** plain, warm, exact (§11).

## 3. Colour tokens

| Token | Hex | Use |
|---|---|---|
| `--brand-900` | `#0D0703` | Reserved (deepest shade) |
| `--brand-800` | `#170C06` | Primary button pressed (`--primary-active`); toast surface (`--toast-bg`) |
| **`--brand-700`** | **`#26140A`** | **The brand colour** (`--primary`): primary buttons, the selected nav item (solid, white text), focus ring, logo tile, keyboard-highlight marker. White on it ≈ 17:1 |
| `--brand-600` / `--brand-500` | `#3D2416` / `#6B4A36` | `--primary-hover` (a dark brand lightens on hover) / charts |
| `--brand-300` … `--brand-50` | `#C4AD9D` … `#F8F4F0` | Charts; `--brand-50` tints the selected customer row and the "You" tag |
| `--toast-*` | see tokens.css | Light status colours on the dark toast surface (success `#6EE7A0`, error `#FCA5A5`, warning `#FCD34D`, info `#A5C8FD`) |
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
- Brown backgrounds only ever carry white text (≈ 17:1 on `--brand-700`). Brown is never a large background: no brown sidebar, header bar or tiles.

## 4. Typography

One typeface, **Plus Jakarta Sans** (SIL OFL 1.1), bundled inside the app (`src/styles/fonts.css`, from `@fontsource-variable/plus-jakarta-sans`): never loaded from the network. Only the latin subset (text, tabular digits) and latin-ext (the `₹` sign) ship, about 49 KB of woff2 in all. See [ADR 0005](docs/decisions/0005-compact-scale-and-bundled-font.md).

```css
--font-ui: "Plus Jakarta Sans Variable", "Segoe UI", "Nirmala UI", system-ui, sans-serif;
--font-display: var(--font-ui);
--font-num: var(--font-ui); /* with tabular-nums */
```

`Nirmala UI` ships with Windows and renders Devanagari, Gujarati and other Indian scripts, so aliases and Hindi strings fall back to it, offline.

| Token | Size / line-height / weight | Use |
|---|---|---|
A compact admin scale: dense like the reference dashboards, nothing big or heavy.

| Token | Size / line-height / weight | Use |
|---|---|---|
| `--type-balance` | 24 / 30 / 600 | A customer's balance in the khata pane |
| `--type-amount` | 20 / 26 / 600 | Amount inputs |
| `--type-page-title` | 18 / 24 / 600 | Page header title ("Prices") |
| `--type-title` | 15 / 22 / 600 | Dialog and panel titles |
| `--type-wordmark` | 13 / 16 / 700 | "Patel Kirana" in the logo |
| `--type-heading` | 13 / 20 / 600 | Card titles |
| `--type-body` | 13 / 20 / 400 | Rows, inputs, buttons (default) |
| `--type-label` | 12 / 16 / 400 | Labels, metadata, badges, table column headers (at 500) |

- Minimum size 12 px. No uppercase labels. Weights: 400, 500 (product names, nav items, buttons, column headers) and 600 (titles, figures, selected nav item).
- All prices and amounts use `font-variant-numeric: tabular-nums` and right alignment in lists.
- Money format: `₹1,240` with Indian grouping (`en-IN`: `₹1,24,000`). Show paise only if non-zero (`₹12.50`).
- Dates: "Today 10:42", "Yesterday", "8 Dec", "8 Dec 2025" (year only when not the current year).
- Sentence case everywhere ("Add customer", not "Add Customer").

## 5. Layout and spacing

- Spacing scale (px): 4, 8, 12, 16, 20, 20, 24, 32. Tokens `--space-1` … `--space-8`.
- Radius: `--radius-sm` 6 px (chips, pills, nav items), `--radius` 8 px (inputs, buttons, cards, the metric strip), `--radius-lg` 10 px (dialogs), `--radius-full` (avatar, status dot).
- Borders: 1 px. **Flat:** cards and buttons have borders and no shadow. Only floating layers cast one: dialogs `--shadow-dialog`.
- Overlays: `--dialog-width` 640 px (dialogs), `--backdrop` behind dialogs. Pages that edit one thing (the product page) are centred columns, not side panels.
- Minimum window 1024×640; designed for 1366×768 (most common Indian laptop screen), scales to 1920×1080.
- Content max width 1280 px, centred, padded 24 px top / 32 px sides.
- Click targets ≥ 30 px tall (buttons/inputs 32 px, nav items 32 px, table rows 40 px).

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
  208 px, grey                         white
```

- **Sidebar** (`--sidebar-width` 208 px, `--surface-sunken`, 1 px right border, full height, sticky): logo + wordmark at the top; navigation (icon 18 px + label, 32 px items; hover `--surface-hover`; selected = solid `--primary` with white text at weight 600; the `Alt+N` shortcut appears on hover); at the bottom the sync status line and, above a divider, the signed-in person (grey initial avatar, name, role).
- **Sync status line:** an 8 px dot and two lines of text, no coloured box: `--success` dot "All changes saved · On this laptop"; `--info` dot "N changes to upload · Cloud sync is not set up yet" while anything waits. From M3 it becomes the `SyncBadge` (§7) with its four states.
- Navigation: Prices, Khata, then Invoices and Reports from P1; **Settings** (owner only) after them. The selected item is a solid `--primary` pill with white text.
- Under the navigation, a **Quick entry** button (bolt icon, `F2` shown) opens the quick khata entry from any screen.
- Next to the signed-in person, a **Lock** icon button (`Ctrl+L`) locks the app at once.
- **Page header:** title (`--type-page-title`), one-line subtitle in `--text-secondary`, actions right-aligned (one primary).

## 6. Screens

### 6.1 Sign in and first run
- **Layout:** two columns. Left (`--signin-panel-width`, 44 %): the brand panel in `--brand-700`, the logo mark (`--signin-mark-size`) at the top, "Patel Kirana Stores" (`--type-hero`) and the tagline in `--brand-200` at the bottom. Right: white, a form `--unlock-width` wide, centred.
- **First run** (no owner login yet): "Set up the shop", your name, login ID (hint: short, not case-sensitive), email (optional, for password reset), password with a show/hide eye (`PasswordField`), password again, "Start using the app". Go's field errors show under each field. Success: toast "All set, Ramesh. Welcome to Patel Kirana Stores."
- **Sign in:** "Sign in", login ID (focused), password with eye, "Sign in" primary (enabled when both are filled; `Enter` works). Wrong: "Login ID or password is wrong. Check Caps Lock and try again.", the password clears and takes focus. After 5 wrong tries the password box is disabled with a live countdown, doubling up to 1 hour; the pause is stored in SQLite. A session that ended by age shows a calm brand-tinted note ("For safety, sign in again…"). "Forgot the password?" opens a short help line. Footer: "You stay signed in on this laptop for up to 15 days."
- On sign in: a "Welcome, Ramesh" toast. `Ctrl+L` or the sidebar's sign-out button: back here with "Signed out. Your work is saved.". Go refuses every call once the session ends; the UI follows with "Signed out for safety."

### 6.2 Products (home)
Built like the product lists of big retail back offices (Shopify, Square, GoFrugal): **search, category chips and a paged table in one card**, so the owner can look up a price in a keystroke or walk the shop one category at a time. Filters come before pages: a category cuts 3,000 products to a few dozen, and 25 rows a page fit one screen.

```
Products                                          [Import CSV] [+ Add product]
Look up any price, or browse the shop category by category.
⚠ 12 prices not checked in 30 days                               Review them
┌───────────────────────────────────────────────────────────────────────────┐
│ 🔍 Search in Staples: name, brand or local name                           │
│ (All 312) (Staples 64) (Packaged food 41) (Beverages 30) …  (Not sorted 3) │
│ (All of Staples 64) (Atta and flour 8) (Rice and poha 12) (Dal and pulses 9)│
├ Product ─────────────────────── Size ── Last checked ──────────── Price ──┤
│ India Gate Basmati Rice          1 kg    Checked today              ₹135  │
│ India Gate · Rice and poha                                          ₹150  │
│ …                                                                         │
├───────────────────────────────────────────────────────────────────────────┤
│ 1–25 of 64                       PgUp / PgDn  [‹ Previous] Page 1 of 3 [Next]│
└───────────────────────────────────────────────────────────────────────────┘
```

- **Page header:** "Products", subtitle; owner actions "Import CSV" (secondary) and "Add product" (primary). Helpers see no actions. The sidebar item is "Products" too.
- **Stale notice** (`StaleNotice`): one `--warning-bg` line, only when prices are stale: "12 prices not checked in 30 days" and, for the owner, "Review them", which opens stale mode. No grid of figures: the counts that matter are on the chips.
- **Search** (38 px): "Search by name, brand or local name", or "Search in Grocery › Rice: …" while a category is chosen. Typing searches inside the chosen category and goes back to page 1. The header has **Categories** (the manager, §6.3), Import CSV and Add product.
- **Category chips** (`ShelfChips`, 30 px pills): "All" and every category of the owner's that holds something found, with its count (counts follow the search, so they say where the matches are); "Not sorted" last when some product has none. No chips until a category exists. Choosing one adds a quieter second row with its subcategories ("All of Grocery", "Rice"…). The chosen chip is filled `--primary`; a chosen subcategory is `--surface-selected` with a brand border. A chosen category stays visible even when the search finds nothing in it, so the filter can always be seen and undone.
- **Product table:** a `--surface-sunken` header row (Product · Size · Last checked · Price), then rows on `--table-columns`: name (weight 500), the Marathi name under it in `--text-secondary`, then "Brand · Subcategory" in `--text-muted`; size; "Checked today" / "4d ago", or a `--warning` tag "Check price · 41d ago"; selling price right-aligned, MRP struck through under it only if higher; an edit pencil for the owner on hover/highlight. Hidden products (owner only) are dimmed with a "Hidden" tag, after the shown ones.
- Without a search the list is A–Z, so a page always holds the same products. A search keeps best match first (more looked-up products win ties).
- **Pager** (`Pager`): "1–25 of 64", then "PgUp / PgDn", "Previous", "Page 1 of 3", "Next"; buttons only when there is more than one page. `PageUp`/`PageDown` in the search box turn pages.
- Empty states: no products yet ("No products yet. Add one, or import a CSV file."), an empty shelf, no match ("No match. Try a brand or local name.") with "Add product" prefilled from the search, and no match in a shelf that has matches elsewhere ("Nothing in Staples matches. Search all shelves instead?" with that button).
- `↑ ↓` from the search box move the highlight; `Enter` picks (owner: opens the product page).
- **Stale mode** replaces the table with the products not checked in N days (N from a 7/14/30/60/90 select), each with a "Checked" button; "Back to products" or typing returns.
- **Import CSV** opens a `Dialog`: choose file → summary ("12 new · 40 price updates · 3 unchanged · 2 with problems"), ignored columns, a table of rows with problem rows on `--danger-bg` → "Import N products". Nothing is saved until that button. A row's category may name an existing category ("Grocery > Rice"), a category alone (similar products pick the subcategory) or nothing known (suggested, else not sorted); an empty cell keeps an existing product's category.

### 6.3 Product page (owner)
Adding or editing a product **replaces the list with one calm page** (`--product-page-width` 640 px, centred), not a side panel: there is room to read, and nothing else competes.

```
← Products
Edit product   Price checked 3 days ago
┌────────────────────────────────────────────────┐
│ Product name  [India Gate Basmati Rice       ] │
│ 🏷 Shelf  Staples › Rice and poha      Change  │
│ Brand [India Gate ]        Size [1 kg       ]  │
│ Selling price [₹ 135 ]     MRP  [₹ 150      ]  │
│ › More details  Cost price, local names, supplier│
└────────────────────────────────────────────────┘
[Save product] [Cancel] [Mark price checked]   Ctrl+S saves · Esc goes back
Price history (3)
```

- Fields in the order a shopkeeper thinks of a product: what it is (name, Marathi name), where it sits (**category**), what it is exactly (brand, size), what it costs (selling price, MRP "Printed on the pack"). Paired fields align at the top even when one has a hint.
- **Category line** (`ShelfLine`): while a new product's name is typed, Go suggests a category from similar products ("Grocery › Rice · Suggested from similar products"); "Change" opens the picker. Once the owner picks, suggestions stop. Adding from a chosen category starts there; suggestions then only refine it. A saved product without one shows "Not sorted yet · Suggested: …" with "Use it" and "Choose category" (`--warning-bg`), and is never changed unasked.
- **Category picker** (`CategoryPicker`, a `Dialog`): step 1 is a grid of tiles, one per category, with its Marathi name; step 2, "Where in Grocery?", lists the subcategories and "Just Grocery", with "← All categories" to go back. Focus starts on the current choice. "Leave it not sorted" clears it; "Manage categories" opens the manager (the primary button when there are none yet).
- **Category manager** (`CategoryManager`, a `Dialog`, also from the Products header): a form to add a category (name, Marathi name; `Enter` saves and the form is ready for the next), then each category with its subcategories indented, product counts, and Subcategory / rename / delete buttons. One inline form at a time; it takes the cursor, and `Esc` cancels it without closing the dialog. Delete asks first and says how many subcategories go and that the products stay, not sorted.
- **More details** (a disclosure with a chevron, closed by default): cost price ("What you pay for it"), supplier, local names (chips), "Show this product at the counter" (with "Turn off for products you no longer sell."). It opens by itself when one of its fields has an error.
- "Save product" (also `Ctrl+S`) saves, confirms with a toast and goes back to the list; on errors it stays with each message under its field. "Cancel", "← Products" and `Esc` go back, asking only if there are unsaved changes. "Mark price checked" for saved products. "Price history (N)" opens the history under the form.

### 6.4 Khata
The khata is used at the counter by people who may have little schooling, so it asks **one thing at a time in one centred column** (`--counter-width` 560 px). No two columns, no list of every customer beside the work, and no grid of figures. Page header "Khata", subtitle "Type a name to add udhaar or a payment.", and "Add customer" (secondary, also `Ctrl+N`).

```
 1 Name                 2 Amount                        3 Check (dialog)        4 Saved
┌──────────────────┐   ┌────────────────────────────┐  ┌────────────────────┐  ┌──────────────────┐
│ 🔍 gurp          │   │ ← Gurpreet Singh   ₹3,190  │  │ Save udhaar?     × │  │ 🔍 Whose khata?  │
│ Gurpreet  ₹3,190 │ → │   Dhaba             owes   │→ │ ₹150 · Gurpreet    │→ │ Recent …         │
│ + Add “gurp”     │   │ ┌ ₹ 150 ────────────────┐  │  │ ₹3,190 → ₹3,340    │  │ toast: Undo      │
└──────────────────┘   │ One hundred fifty rupees   │  │ [Back Esc][Save ⏎] │  └──────────────────┘
                       │ [Udhaar given U][Payment R]│  └────────────────────┘
                       │ Last entries · Full khata  │
                       └────────────────────────────┘
```

1. **Name.** One large `SearchBox` ("Type a name, phone or area"), focused. Empty, it lists the five most **recent** customers; typing shows the best five matches (prefix first), never everyone. Each row: name, note or phone, balance in its state colour. The last option is "Add new customer “gopal”" once something is typed. `↑ ↓` choose, `Enter` opens. Under the box, two plain links: "₹6,385 to collect from 7 customers" (all customers, Dues first) and "All customers (10)".
2. **Amount.** `CounterHeader`: a back arrow (`Esc` on an empty amount does the same), the name at `--type-page-title` with note and phone, and the balance at `--type-balance` in the state colour with "for N days" and the limit. Then one large amount box (`--counter-amount-height` 56 px, `--type-counter-amount` 30 px), the amount **in words** under it ("One hundred fifty rupees", Indian lakh/thousand names), "↑ ↓ change by ₹10 · Shift ↑ ↓ by ₹100", an optional note, and two large buttons (`--counter-button-height` 52 px): **Udhaar given** (`--primary`, key `U`) and **Payment received** (`--success` outline, key `R`). `Enter` alone never saves: it asks "Now press U for udhaar or R for payment." Under it, the last three entries and "Full khata (N entries)". A removed customer shows "Bring them back to add entries" instead of the amount. The check before saving a payment has a **Paid by** choice, two radio tiles (Cash `C`, UPI `U`), Cash chosen; entry lists then read "Received · UPI".
3. **Check.** `EntryReview` dialog: kind, amount and its words, the customer, balance before → after, the note, and any **warnings** from Go (the same entry within 10 minutes, five times the customer's usual amount, ₹10,000 or more, over the credit limit, more than they owe, paise). `Enter` saves; with warnings the button reads "Save anyway" and needs `Ctrl+Enter` (plain `Enter` only shakes the warning). A held key never saves twice: the check gives the entry its ID, and Go saves an ID once.
4. **Saved.** Toast "₹150 udhaar added for Gurpreet Singh · Now owes ₹3,340 · Ctrl+Z to undo" with **Undo** (8 s), and the screen is back at an empty name box. `Ctrl+Z` (outside a text field) asks, then undoes the person's own last entry within 2 minutes.

- **Full khata** (from "Full khata", `--khata-wide` 760 px): the same header, "Customer since", owner actions (Edit, Opening balance once, Remove customer / Bring back; a customer can't be removed while they owe or hold an advance), and the ledger: newest first, time · kind · note · by whom, signed amount (`+` red udhaar, `−` green payment), "Bal. ₹160", sync icon. Reversed entries are struck through with a "Reversed" tag. **Undo** (2 minutes) or **Reverse** (with a reason). "Show older entries (100 of 340)" pages by 100. Back or `Esc` returns to the amount.
- **All customers** (from the links, 760 px): "Back to search", then the list with tabs **All · Dues · Removed** and Sort (Name · Amount due · Oldest due · Recent). Choosing one opens its amount step.
- **Voice entry** ("PKS" or "Okay Khata", then a short tone, `F3`, or the **Speak** button, mic icon, in the Khata header; ADR 0011–0013): a dark bar at the bottom centre (toast colours). It shows "Listening…" with a pulsing red mic, the seconds so far, **Cancel** and **Done**. It ends by itself 1.4 s after you stop talking. Then "Understanding…" with where (Cloudflare or this laptop), the seconds, and a thin progress bar. One sure entry opens the customer at the check step. Anything else opens the **check list** dialog: "Heard: …", then one row per entry. Each row has the customer, or "Which Ramesh?" with numbered choices (keys 1–3, phone ending, balance), or "No customer called Mohan" with Add / Find. It also has amount, Udhaar/Payment and Cash/UPI buttons, and ×. **Save all n** (Ctrl+Enter) becomes **Save anyway** after warnings. Settings has a **Voice** card for the Cloudflare account ID and token.
- **Quick entry** (`F2` or the sidebar button, from any screen): a dialog with steps 1–3 (no "Add new customer"); saving closes it.
- **Customer dialog** (add/edit): name, mobile (10 digits, `+91`/0 accepted, unique), note, credit limit (owner only). A name like an existing customer's ("Ramesh Kumar" / "ramesh kumar", or one letter apart in names of 8+ letters) lists them with **Open**; adding anyway needs "Add as a different customer" and a note to tell them apart. **Opening balance dialog** (owner): owes / paid in advance, amount, note; once per customer.

**WhatsApp** (ADR 0009): the saved-entry toast puts **Undo** and **WhatsApp** on a row under the message; reversal and opening-balance toasts offer WhatsApp alone; every ledger line in the full khata has a message icon button (`--icon-button` 32 px), green once that entry was opened in WhatsApp. Only customers with a mobile number get them. `WhatsAppDialog` (small): "To Ramesh Kumar · 90000 00101 · Udhaar", an English | मराठी switch (the last one used is chosen), the message in a sunken box exactly as it will be sent, "WhatsApp opens with this message typed in. Check it and press Send there.", Cancel and **Open WhatsApp** (`Enter`). After opening, a toast "WhatsApp opened for Ramesh Kumar" and the cursor goes back where it was, or to the name box. **Reminders** (`DueDialog`, bell button in the Khata header): customers owing 30+ days, longest first: name, "41 days · Reminded 3 Dec", the amount in red, and **Remind** (or "No mobile number").

**Day summary** (`DayDialog`, from the Khata header): a small dialog titled "Today, 13 Dec 2026" with Udhaar given (red) and Payments received (green) with their entry counts, Cash and UPI indented under received ("Not recorded" only for old payments), New customers with their names, and Earlier / Later day.

### 6.5 Reverse entry dialog
A danger `ConfirmDialog` "Reverse entry": the entry (kind, amount, note), its date and the balance now; a required **Reason**. A refusal from Go shows in the dialog and keeps the reason. Confirm button "Reverse ₹110". Reversals are written to the security log.

### 6.6 Settings (owner)
**Cloud copy** card (right column, above Backups): a line on what it does; the state in bold (“Not connected. Everything is saved on this laptop only.”, green “Connected”, red “Can’t reach the cloud…”); when connected, “Last upload Today 16:05 · Nothing waiting”, refused rows in red, and a ghost **Disconnect** that asks first. Not connected: a password-type **Connection string** field with the Supabase hint and **Connect** (“Connecting…” while Go checks it). The sidebar sync line follows the same states.

Sidebar item. Page header, then cards:
- **Your login:** name, login ID, email ("Not set"), "Signed in until" (the 15-day limit). Buttons: Edit details (dialog: name, login ID, email, current password), Change password (dialog: current, new, new again; eye on each), Sign out.
- **Security:** "Lock after" select (1–120 minutes) with Save; the price-staleness days (changed on Prices).
- **Backups:** where they are, the newest five (name, time, size), "Back up now" (toast with the file name) and "Open folder". A copy is made every day and the newest 30 are kept.
- **Security log:** sign-ins, wrong passwords, pauses, login changes, reversals and undos, newest first; wrong passwords in `--danger`.
- Devices (M3) and WhatsApp (P1) join this page later.

## 7. Components

| Component | Notes |
|---|---|
| `Button` | Weight 500, no shadow. Variants: `primary` (`--primary` bg, white text, hover `--primary-hover`, pressed `--primary-active`), `secondary` (white bg, `--border-strong`, hover `--surface-hover`), `ghost` (no border), `danger`. Optional leading icon. One primary per area. 32 px tall. |
| `Input` / `Select` | 32 px, white, 1 px `--border-strong`, 8 px radius; focus = `--primary` border with a soft 3 px brown halo (`--focus-ring-field`); other controls get the 2 px `--focus-ring`. Errors under the field in `--danger`, linked with `aria-describedby`. |
| `SearchBox` | 38 px, search icon, clear button, `/` and `Ctrl+K` focus. Debounce 0 ms (local search is fast enough). |
| `LedgerRow`, `CustomerRow` | 40 px min height, 1 px divider, hover `--surface-hover`, selected `--surface-selected`, keyboard focus ring. |
| `SyncBadge` | 4 states (§3 colours): All saved (cloud-check icon) · Offline, N waiting (wifi-off) · Uploading N (refresh, rotating only while active) · Problem (alert; click opens details). |
| `Toaster` / toasts | Bottom-right stack (max 3, oldest leaves first), `--toast-width` 380 px, dark `--toast-bg` surface with a coloured status icon, main line, optional muted detail, optional action (e.g. **Undo**) and ×. Success and info 4 s, warning 6 s, error 8 s (`role="alert"`; the rest `role="status"`). Every save, delete and failure confirms itself here (`feedback/toasts.svelte.ts`). |
| `ConfirmDialog` | The one confirm/alert dialog, driven by a queue (`feedback/dialogs.svelte.ts`, `await dialogs.ask(...)`): title, body, optional facts box, an optional required Reason field, Cancel + confirm (`danger` tone for removals, discards and reversals). An async `check` runs while it stays open, so a refusal is shown in place. Used for every delete, discard and irreversible action. |
| `Dialog` | Native `<dialog>` opened with `showModal()` (focus trap and `Esc` for free), centred, `--dialog-width` max, 12 px radius, `--shadow-dialog`, `--backdrop` behind it. Always a × close button ("Close (Esc)") top-right, because not everyone knows `Esc`. |
| `TextField` | `Input` with label, optional "(optional)" tag, `₹` prefix for prices, hint or error underneath. |
| `ChipsInput` | Aliases: `Enter` or `,` adds a chip, `Backspace` on empty input removes the last, × removes one; duplicates ignored. |
| `ResultList` / `ProductHeader` / `ProductLine` | The product table (§6.2): `role="listbox"` driven from the search box with `aria-activedescendant`; column header row; one product's cells (brand · part of the shelf under the name). Shared with the stale list. |
| `ShelfChips` / `Pager` / `StaleNotice` | §6.2: a row of toggle chips (`aria-pressed`) with counts, in a `group` with a label; the list footer (`nav`, live range text); the one-line stale warning. |
| `ProductPage` / `ProductFields` / `ShelfLine` / `CategoryPicker` / `CategoryManager` / `CategoryForm` | §6.3. Saves and "Price marked as checked" confirm with a toast. Unsaved changes + `Esc`/Cancel/back → `ConfirmDialog` "Discard unsaved changes?" with Discard (danger) / Keep editing. |
| `PriceHistory` | Newest first: "₹28 → ₹30 · MRP ₹30 → ₹32", then "8 Dec · CSV import by Owner". |
| `StaleView` | §6.2 stale mode. |
| `EmptyState` | One line of text and at most one button. |
| `Card` | White surface, 1 px `--border`, `--radius`, no shadow, 24 px padding, optional `--type-heading` title. `flush`: no side padding, for tables. |
| `Logo` | Mark (30 px) + wordmark, §2. The mark's alt text is "Patel Kirana Stores". |
| `Sidebar` | §5 app shell. |
| `PageHeader` | §5: title, subtitle, actions. |
| `Icon` | One Tabler outline icon by name (`src/lib/icons.ts`), 18 px (`row`) or 20 px (`nav`), stroke 1.75, `currentColor`. |
| `ErrorBanner` | Full-width strip at the top of the page area, `--danger` on `--danger-bg`, `role="alert"`. Only for "the app can't work" errors (local data unreadable); everything else is inline. |
| `PinPad` | 3×4 grid of `--pin-key` 56 px keys (Clear, 0, ⌫ on the last row), digits as `--pin-dot` dots; a hidden password input keeps keyboard entry and screen readers working. |
| `CustomerFinder` | §6.4 step 1: `SearchBox` plus at most five matches (recent when empty) as a listbox, optional "Add new customer" option. Used by the Khata screen and quick entry. |
| `CounterEntry` / `CounterHeader` / `RecentLines` | §6.4 step 2: amount, words, note, the two action buttons; the customer header with back arrow and balance; the last three entries. |
| `EntryReview` / `EntryWarnings` | §6.4 step 3. |
| `CustomerList` / `CustomerRowView` / `CustomerPane` / `LedgerList` | §6.4 all customers and full khata. |
| `CustomerDialog` / `OpeningDialog` / `QuickEntryDialog` | §6.4. Field errors from Go under each field; other failures as a toast. |
| `PeopleCard` / `PersonDialog` / `PinDialog` / `SecurityCard` / `BackupsCard` / `AuditCard` | §6.6. |

Icons: Tabler outline icons (MIT), inlined as SVG paths in `src/lib/icons.ts` (no icon font), 16 px in rows and buttons, 18 px in navigation, `currentColor`, in `--text-secondary` unless the control is selected.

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
| `/` or `Ctrl+K` | Focus search (on Khata: back to the name box) |
| `↑ ↓` / `Enter` | Move through results / open |
| `Esc` | Clear search, close panel or dialog |
| `F2` | Quick khata entry from anywhere |
| `F3` | Voice entry: start listening; `F3` or `Enter` again to finish, `Esc` to cancel |
| `↑ ↓` / `Shift ↑ ↓` (in an amount) | ±₹10 / ±₹100 |
| `U` / `R` (in an amount) | Udhaar given / Payment received → the check |
| `Enter` / `Ctrl+Enter` (in the check) | Save / save despite warnings |
| `Esc` (in an amount) | Clear it; when empty, back to the name box |
| `Ctrl+N` | Add customer |
| `Ctrl+Z` (outside a text field) | Undo your last entry (2 minutes) |
| `Ctrl+S` | Save on the product page |
| `PgUp` / `PgDn` (Products search box) | Previous / next page |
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
