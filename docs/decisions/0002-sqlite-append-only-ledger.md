# 0002: How the local SQLite ledger stays append-only

Date: 2026-12-11 · Status: accepted

## Context

AGENTS.md §7.1 requires `ledger_entries` to be append-only, enforced by triggers. The desktop still has to record when the server acknowledges an entry (`seq`, `received_at`) so the ledger can show "on laptop" vs "in cloud". And SQLite's `INSERT OR REPLACE` deletes the conflicting row *without* firing delete triggers unless `recursive_triggers` is on.

## Decision

- `ledger_entries` rows never change after insert. Triggers reject every UPDATE and DELETE.
- The server-assigned `seq` and `received_at` go into a separate, also insert-only, table `ledger_entry_sync(entry_id, seq, received_at)`. A row there means "saved in the cloud".
- Every connection sets `PRAGMA recursive_triggers=ON`, so `INSERT OR REPLACE` / `REPLACE` hit the no-delete trigger and fail. A test proves it.
- A `BEFORE INSERT` trigger checks that a reversal mirrors an earlier, non-reversal entry of the same store and customer (same amount, opposite direction), and `reverses_entry_id` is `UNIQUE`. The database enforces this on its own, as well as `ledger.Book` in Go.
- Writes use one connection with `_txlock=immediate` and `synchronous=FULL`. Reads use a separate `query_only` pool.

## Consequences

- The Postgres schema (M3) keeps `seq`/`received_at` on the entry row itself, because the server assigns them at insert time. Only the desktop needs the side table.
- A crash test (`TestCrash_AcknowledgedEntriesSurviveKill`) kills a writer process at random moments. Every entry acknowledged before the kill must be present, and `integrity_check` must return `ok`.
