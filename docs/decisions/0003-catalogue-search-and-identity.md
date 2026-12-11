# 0003: Catalogue search index and local identity

- Status: accepted
- Date: 2026-12-11 (M1)

## Context

PRD F1 asks for search across name, brand, size and aliases in any script,
case- and accent-insensitive, with one typo allowed for words of four or more
letters, in ≤ 30 ms per keystroke on 3,000 products (Go call ≤ 2 ms). M1 also
needs a store and device identity before M2 (PINs) and M3 (cloud) exist.

## Decision

**Search.** An immutable in-memory `catalog.Index`, rebuilt and swapped with
an atomic pointer after every committed change:

- Text is normalised with NFKD (`golang.org/x/text/unicode/norm`), lower-cased,
  combining marks dropped only after Latin letters (so "Jeerâ" = "jeera" but
  Devanagari vowel signs stay), and split into runs of letters or of digits
  ("100g" → "100", "g").
- A query word matches a vocabulary word exactly (score 4), as a prefix (3),
  or within one insert/delete/substitute/adjacent swap (1). Fuzzy matching only
  scans vocabulary words within ±1 length, bucketed by length.
- Every query word must match. Ties break on how often the product was looked
  up, then name.
- Trigrams were rejected: a swap in a four-letter word ("atta" → "taat")
  shares no trigram with the original.

Measured on the reference data set: search 0.11 ms/op (7 allocs), index build
15–18 ms for 3,000 products.

**Identity.** On first start `sqlite.Bootstrap` creates, in one transaction,
the store ("Patel Kirana Stores"), this device and an owner person, and stores
them in the single-row `local_identity` table. Until M2 adds PIN unlock the app
signs in as that owner. M3 replaces the generated store ID with the server's
on device registration.

**Dependency.** `golang.org/x/text` (BSD-3-Clause, maintained by the Go team,
already in the module graph through goose and Wails). The standard library has
no Unicode normalisation.

## Consequences

- Product changes cost an index rebuild (~15 ms), fine for a shop editing a
  few products a day and a 3,000-row import done once.
- Lookup counts (`product_lookups`) are local to each device and not synced.
