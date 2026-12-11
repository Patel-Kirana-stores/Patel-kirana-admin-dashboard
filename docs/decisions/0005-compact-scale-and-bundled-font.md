# 0005: A compact type scale and one bundled typeface

Date: 2026-12-11 · Status: accepted

## Context

On the shop's 1920×1080 laptop at Windows' 125 % scaling, the M2 screens read
as "zoomed in": 15 px body text, 26–36 px figures, 40–48 px controls. The owner
asked for a denser, more professional dashboard, a still darker brown, and a
typeface like Plus Jakarta Sans or Manrope. Until now AGENTS §6.3 and DESIGN §4
said "no web fonts" and used Segoe UI.

## Decision

- **Typeface: Plus Jakarta Sans** (variable, SIL OFL 1.1), from
  `@fontsource-variable/plus-jakarta-sans` (pinned, dev dependency, no runtime
  dependencies). We picked it over Manrope because it was the owner's first
  choice; both have tabular figures.
  - Bundled, never fetched: two subsets ship, latin (text and `tnum` tabular
    digits) and latin-ext (it holds `₹`, U+20B9), 27 KB + 22 KB woff2. Vite puts
    them in `dist/assets`, which is embedded in `StoreManager.exe`.
  - Devanagari and other Indian scripts fall back to Nirmala UI.
  - The "no web fonts" rule existed for load time and offline use. A local
    49 KB font keeps both, so the rule now forbids fonts *from the network*.
  - OFL is not MIT/BSD/Apache, but it explicitly allows bundling the font with
    software; AGENTS §1 now allows OFL for fonts only.
- **Compact scale:** body 13 px, labels 12 px, titles 15 px, page titles and
  figures 18 px, a balance 24 px; nothing heavier than 600 except the
  wordmark. Controls 32 px, rows 40 px, search 38 px, sidebar 208 px. The
  larger spacing steps shrink (24 → 20, 32 → 24, 40 → 32).
- **Brand brown** darkens again: `--brand-700` `#26140A` (white on it ≈ 17:1);
  the old brand colour `#3D2416` becomes the hover shade.

## Consequences

- Click targets drop from 36 to 30 px minimum. That is still comfortable with a
  mouse; the shop uses the keyboard for most work.
- Text is smaller than DESIGN's old 13 px floor (labels are 12 px). Contrast
  rules are unchanged, so it stays readable.
- The CSS budget is unaffected (the @font-face rules are tiny); the exe grows
  by about 50 KB.
