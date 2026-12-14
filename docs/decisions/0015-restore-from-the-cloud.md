# 0015: Restore a shop from the cloud copy

Date: 2026-12-14 · Status: accepted · Builds on ADR 0010

## Context

The cloud copy (ADR 0010) only received uploads. If the laptop broke, the
owner had the data in Supabase but no way to bring it back.

## Decision

- **Where:** the first-run screen of a new laptop offers "Restore your shop
  from the cloud copy". Go allows it only while the laptop is empty: no
  login, customers, products, khata or pending uploads. Knowing the
  Supabase connection string (with the database password) is the proof
  of ownership; nobody is signed in yet.
- **Read:** a read-only, repeatable-read transaction reads one store's
  people, customers, categories (parents first), products, price history
  and ledger entries (by cloud `seq`). Nothing in the cloud changes.
- **Check before writing:** every row belongs to the store; an active
  owner exists; entries come in `seq` order, are valid, and each reversal
  mirrors one earlier entry of the same customer, once. A person named by a
  row but missing in the cloud becomes an inactive "Earlier user", so the
  laptop's references hold. Any failure restores nothing.
- **Write aside:** the copy goes into `data\restore\store.db`, in one
  transaction, with every entry marked as saved in the cloud (its `seq`)
  and nothing queued to upload. `PRAGMA integrity_check` must say ok and
  the counts and Σ direction × amount must equal the cloud's, or the file
  is thrown away. The connection string is saved in Credential Manager.
- **Swap at the next start:** the app restarts itself; before anything
  opens the database, the empty one moves to `before-restore-<time>\` (kept,
  never deleted) and the restored file takes its place. The swap can resume
  if it was stopped half-way. The owner then chooses a login (logins are
  local only and never in the cloud).
- **Proven by** a restore drill (AGENTS.md §12.2.5) against a real
  Postgres: a shop uploads, a new laptop restores it, and every synced row
  is identical (times to the cloud's microsecond).

## Consequences

- Restore is for moving to a new laptop. Two laptops writing one store is
  still not supported (ADR 0010); the screen says to stop using the old one.
- WhatsApp "last sent" marks, the security log and the login stay on the
  old laptop: they were never uploaded.
