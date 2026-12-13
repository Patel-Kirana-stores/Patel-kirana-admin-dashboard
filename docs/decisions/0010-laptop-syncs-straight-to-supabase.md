# 0010: The laptop uploads straight to Supabase

Date: 2026-12-13 · Status: accepted · Changes the sync path in AGENTS.md §4 and §8 for now

## Context

The owner chose free hosting: Supabase's free plan, and no paid server. The
plan in AGENTS.md has a Go API server between the laptop and Postgres; with no
place to run it, the shop would have no cloud copy at all.

## Decision

- **The sync worker connects to Supabase's Postgres directly** (pgx, session
  pooler) and pushes the outbox in batches of 200, oldest first, every 5 s,
  backing off from 1 s to 5 min with jitter when it can't reach the cloud.
- **Same safety rules as a push to the server:** one transaction per batch, a
  savepoint per operation; ledger entries insert once (`ON CONFLICT DO
  NOTHING`) and are append-only by trigger in the cloud too; every row must
  carry this laptop's `store_id`, and a row of another store is never
  overwritten; data errors refuse just that operation, which stays in the
  outbox with its reason and shows in the sidebar ("refused by the cloud").
  An accepted ledger entry gets its cloud `seq` in `ledger_entry_sync`.
- **Schema `pks`** (8 tables and a balances view), outside the `public` schema
  that Supabase's REST API serves; Row Level Security is on with no policies
  and the `anon`/`authenticated` roles have no grants, so the project's public
  API keys can read nothing.
- **The connection string** is pasted by the owner in Settings > Cloud copy,
  checked by connecting, and kept in Windows Credential Manager, never in
  SQLite, logs or the frontend. `PKS_DATABASE_URL` overrides it in development.

## Consequences

- The laptop holds a database password that can write every table. A stolen,
  unlocked laptop could change the cloud copy (not the append-only khata). A
  restricted database role for the laptop is the next hardening step.
- One laptop per store for now: the cloud `seq` comes from a sequence, which
  is safe to pull from only while one writer pushes.
- Not built yet: pulling (restore to a new laptop from the cloud, and a second
  device). Until then the cloud is a copy to restore by hand.
- When a server is affordable, the same outbox and payloads push to it
  instead; only the `sync.Cloud` implementation changes.
