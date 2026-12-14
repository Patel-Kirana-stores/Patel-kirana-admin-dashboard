# 0014: Forgot password: a recovery key, not email

Date: 2026-12-14 · Status: accepted · Replaces "Not done yet" in ADR 0007

## Context

ADR 0007 planned a reset code by email. Email from the laptop needs an SMTP
account and its password stored on the laptop, needs the internet at the
moment of need, and gives a stranger with the owner's phone a way in. The
owner wants no paid services and the shop must work offline.

## Decision

- A **recovery key**: 20 random characters of Crockford base32 (100 bits),
  shown in groups of five (`7K2QD-M9XFA-B3C4E-HJ5NP`). Typing is forgiving:
  case, spaces and dashes are ignored, O reads as 0 and I or L as 1.
- It is made at first-run setup and shown **once**, with "I have written it
  down" before Done. Only its argon2id hash is kept (`owner_login`, local
  only, never synced), exactly like the password.
- **Forgot the password?** on the sign-in screen asks for the key and a new
  password. A right key sets the password, signs in, and shows the **next**
  key: a used key never works twice. Wrong keys count towards the same
  lockout as wrong passwords (5 tries, then 30 s doubling to 1 hour).
- Settings > Your login shows when the key was made and makes a new one
  after the password is typed; the old key stops working. A login without
  a key (made before this change) is asked once per sign-in to make one.
- Security log: `recovery_key_made`, and `password_reset` with detail
  "recovery key". Keys and passwords are never logged.

## Consequences

- Lose both the password and the key, and this laptop's login can't be
  reset. The data is still safe: a fresh setup restores it from the cloud
  copy (ADR 0015), which needs the Supabase connection string.
- The email field stays as an optional note; it no longer promises a reset.
