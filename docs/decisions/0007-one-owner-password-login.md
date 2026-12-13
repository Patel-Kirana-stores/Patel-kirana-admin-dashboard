# 0007: One owner, login ID and password, no PINs

Date: 2026-12-13 · Status: accepted (owner decision)

## Context

M2 shipped people with roles (owner, helper), 4–6 digit PINs, an owner PIN
on every reversal, and auto-lock after idle minutes (ADR 0004). The owner
decided on 2026-12-13 that the shop has one user, the owner, and that the
PIN screen and idle lock got in the way at the counter.

## Decision

- One owner signs in with a **login ID and password** (argon2id, the same
  hash code as the PINs had, now `HashSecret`/`VerifySecret`). Login IDs are
  3–40 ASCII letters, digits or `. _ - @ +`, stored lower case. Passwords are
  8–128 characters; common ones, one repeated character, straight runs and
  the login ID itself are refused.
- 5 wrong passwords → 30 s wait, doubling up to 1 hour, kept in SQLite
  (the old `pin_failures` table, keyed by the owner).
- **Sessions survive restarts** (`owner_session`, one row) and end at 15 days
  after sign-in, after 7 days without use, or on Sign out (`Ctrl+L`). A clock
  set back more than an hour before the start also ends it. Go checks this
  on every call; the "last used" time is written every 10 minutes and on
  exit, not on every call.
- The session row holds no secret. Anyone with the database file already
  has the shop's data, so a token there would protect nothing; the rule only
  decides when the app asks for the password again.
- **Reversals** need a reason and no PIN; the original entry stays, marked
  reversed, and the reversal is in the security log.
- Helpers, people management, PIN dialogs and auto-lock are removed from the
  UI. `people.role = 'helper'` rows and `people.pin_hash` stay readable for
  data written before; Go still refuses owner-only actions to a helper role.
  `people.pin_hash` and `local_settings.auto_lock_minutes` will be dropped in
  a later release (AGENTS.md §7.3).

## Not done yet

- **Forgot password.** The owner wants a reset code by email (SMTP settings
  they add later). Until it lands, the sign-in screen says reset is coming;
  the owner must keep the password safe.

## Consequences

A stolen, unlocked laptop stays usable until the session ends (up to 7 idle
days). The owner accepted this for speed at the counter; Sign out is one key.
